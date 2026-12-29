package api_test

import (
	"archive/zip"
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/enrich"
	"github.com/zachcurry13/novelcheck/internal/kosync"
	"github.com/zachcurry13/novelcheck/internal/store"
	kindleplugin "github.com/zachcurry13/novelcheck/kindle-plugin"
)

// NovelCheck hands out the KOReader plugin already connected to the person's
// account, and notes which plugin version each device runs.
func TestKOReaderPluginDownload(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	code := ks["code"].(string)

	if res, err := http.Get(srv.URL + "/api/me/koplugin.zip"); err != nil || res.StatusCode != 401 {
		t.Fatalf("anonymous download: %v", err)
	}
	res, err := admin.http.Get(srv.URL + "/api/me/koplugin.zip")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/zip" || res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("download: %d %v", res.StatusCode, res.Header)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range zr.File {
		r, _ := f.Open()
		b, _ := io.ReadAll(r)
		r.Close()
		files[f.Name] = string(b)
	}
	cfg := files["novelcheck.koplugin/config.lua"]
	if !strings.Contains(cfg, `user = "admin"`) || !strings.Contains(cfg, `code = "`+code+`"`) || !strings.Contains(cfg, "server = ") {
		t.Fatalf("config.lua: %q", cfg)
	}
	parts, _ := filepath.Glob("../../kindle-plugin/novelcheck.koplugin/*.lua")
	if len(parts) < 10 {
		t.Fatalf("the plugin's files: %v", parts)
	}
	for _, p := range parts {
		if name := filepath.Base(p); files["novelcheck.koplugin/"+name] == "" {
			t.Fatalf("%s missing from the zip", name)
		}
	}
	// The version in the Lua code and in _meta.lua are the one NovelCheck reports.
	v := kindleplugin.Version()
	if v == "" || !strings.Contains(files["novelcheck.koplugin/main.lua"], `local VERSION = "`+v+`"`) {
		t.Fatalf("main.lua version does not match _meta.lua (%q)", v)
	}

	// A device reports its plugin version; Profile shows it and the latest.
	sum := md5.Sum([]byte(code))
	body := `{"device":"Test Kindle","plugin_version":"1.0.0","books":[{"filename":"a.epub","title":"A","format":"epub","size":1}]}`
	req, _ := http.NewRequest("POST", srv.URL+"/kosync/plugin/device", strings.NewReader(body))
	req.Header.Set("x-auth-user", "admin")
	req.Header.Set("x-auth-key", hex.EncodeToString(sum[:]))
	if res, err := http.DefaultClient.Do(req); err != nil || res.StatusCode != 200 {
		t.Fatalf("report: %v", err)
	}
	_, rs := admin.do("GET", "/api/me/reading-sync", nil, false)
	devs, _ := rs["devices"].([]any)
	if len(devs) != 1 || devs[0].(map[string]any)["plugin_version"] != "1.0.0" || rs["plugin_latest"] != v {
		t.Fatalf("devices: %v latest %v", rs["devices"], rs["plugin_latest"])
	}
}

// Books on the e-reader go onto your Nightstand by themselves, and a hidden one stays hidden.
func TestKindleBooksJoinUpNext(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	key := hex.EncodeToString(sum[:])
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	mk := func(title string) int64 {
		id, _ := st.UpsertBook(title, "Author", "", "")
		_ = st.AddCopy(cal, id, "/c/"+title+".epub", "epub", "1")
		return id
	}
	mk("Fresh Book")
	started, done := mk("Started Book"), mk("Done Book")
	mk("Hide Me")
	_ = st.SaveKosync(1, store.KosyncProgress{Document: "doc-started", Percentage: 0.4, Device: "Kindle", Timestamp: 100})
	st.SetDocBook("doc-started", started)
	_ = st.SaveKosync(1, store.KosyncProgress{Document: "doc-done", Percentage: 1, Device: "Kindle", Timestamp: 100})
	st.SetDocBook("doc-done", done)

	report := func(titles ...string) map[string]any {
		var books []string
		for _, ti := range titles {
			books = append(books, `{"filename":"`+ti+`.epub","title":"`+ti+`","format":"epub","size":1}`)
		}
		req, _ := http.NewRequest("POST", srv.URL+"/kosync/plugin/device",
			strings.NewReader(`{"device":"Kindle","plugin_version":"1.39.0","books":[`+strings.Join(books, ",")+`]}`))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", key)
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != 200 {
			t.Fatalf("report: %v", err)
		}
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		res.Body.Close()
		return out
	}
	statusOf := func() map[string]string {
		_, items := admin.doList("GET", "/api/queue")
		m := map[string]string{}
		for _, it := range items {
			m[it["title"].(string)] = it["status"].(string)
		}
		return m
	}
	if out := report("Fresh Book", "Started Book", "Done Book", "Hide Me", "Unknown Book"); out["added"] != float64(3) {
		t.Fatalf("report: %v", out)
	}
	got := statusOf()
	if len(got) != 3 || got["Fresh Book"] != "queued" || got["Started Book"] != "reading" || got["Hide Me"] != "queued" {
		t.Fatalf("up next after the report (finished and unknown books stay out): %v", got)
	}

	// Hiding takes a book off the list, and the next report leaves it hidden.
	_, items := admin.doList("GET", "/api/queue")
	var hideItem float64
	for _, it := range items {
		if it["title"] == "Hide Me" {
			hideItem = it["id"].(float64)
		}
	}
	if res, _ := admin.do("POST", "/api/queue/"+itoa(int64(hideItem))+"/hide", map[string]bool{}, true); res.StatusCode != 200 {
		t.Fatalf("hide: %d", res.StatusCode)
	}
	if out := report("Fresh Book", "Started Book", "Done Book", "Hide Me"); out["added"] != float64(0) {
		t.Fatalf("second report: %v", out)
	}
	if got := statusOf(); len(got) != 2 || got["Hide Me"] != "" {
		t.Fatalf("hidden book came back: %v", got)
	}
	if _, hid := admin.doList("GET", "/api/queue?hidden=1"); len(hid) != 1 || hid[0]["title"] != "Hide Me" {
		t.Fatalf("hidden list: %v", hid)
	}
	admin.do("POST", "/api/queue/"+itoa(int64(hideItem))+"/hide", map[string]bool{"hidden": false}, true)
	if got := statusOf(); got["Hide Me"] != "queued" {
		t.Fatalf("unhide: %v", got)
	}

	// With the switch off, a report adds nothing.
	admin.do("DELETE", "/api/queue/"+itoa(int64(hideItem)), nil, true)
	admin.do("PUT", "/api/me/kindle-autoadd", map[string]bool{"enabled": false}, true)
	if out := report("Hide Me"); out["added"] != float64(0) {
		t.Fatalf("switched off: %v", out)
	}
}

// The plugin can ask for the latest version and fetch its own files to update.
func TestKOReaderPluginUpdate(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	get := func(path, key string) (int, string) {
		req, _ := http.NewRequest("GET", srv.URL+path, nil)
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res.StatusCode, string(b)
	}
	key := hex.EncodeToString(sum[:])
	if code, _ := get("/kosync/plugin/version", "wrong"); code != 401 {
		t.Fatalf("signed out: %d", code)
	}
	code, body := get("/kosync/plugin/version", key)
	v := kindleplugin.Version()
	if code != 200 || !strings.Contains(body, `"version":"`+v+`"`) || !strings.Contains(body, "main.lua") || !strings.Contains(body, "devicebooks.lua") || strings.Contains(body, "config.lua") {
		t.Fatalf("version: %d %s", code, body)
	}
	code, lua := get("/kosync/plugin/file/main.lua", key)
	if code != 200 || !strings.Contains(lua, `local VERSION = "`+v+`"`) {
		t.Fatalf("main.lua: %d", code)
	}
	if want := fmt.Sprintf(`"main.lua":"%x"`, sha256.Sum256([]byte(lua))); !strings.Contains(body, want) {
		t.Fatalf("the sum of main.lua: no %s in %s", want, body)
	}
	for _, bad := range []string{"config.lua", "..%2Fmain.lua", "nothing.lua"} {
		if code, _ := get("/kosync/plugin/file/"+bad, key); code != 404 {
			t.Fatalf("%s: %d", bad, code)
		}
	}
}

// A book on the Kindle is recognized by its file even when the file name
// says nothing about the title.
func TestDeviceBooksMatchByFingerprint(t *testing.T) {
	lib := t.TempDir()
	var app *api.Server
	srv, st := setupWith(t, func(s *api.Server) {
		app = s
		s.Cfg.CalibreDir = lib
	})
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))

	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	path := filepath.Join(lib, "Author", "Odd Title (1)", "odd.epub")
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.WriteFile(path, []byte(strings.Repeat("a book that is a bit long ", 300)), 0o644)
	book, _ := st.UpsertBook("The Odd Title", "Some Author", "", "")
	_ = st.AddCopy(cal, book, path, "epub", "1")
	if n := app.IndexFingerprintsOnce(10); n != 1 {
		t.Fatalf("indexed %d", n)
	}
	if n := app.IndexFingerprintsOnce(10); n != 0 {
		t.Fatalf("a file is fingerprinted once, got %d", n)
	}
	fp, _ := kosync.PartialMD5(path)

	body := `{"device":"Kindle","books":[{"filename":"x7f3-download-final.epub","title":"x7f3 download final","format":"epub","size":1,"md5":"` + fp + `"}]}`
	req, _ := http.NewRequest("POST", srv.URL+"/kosync/plugin/device", strings.NewReader(body))
	req.Header.Set("x-auth-user", "admin")
	req.Header.Set("x-auth-key", hex.EncodeToString(sum[:]))
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("report: %v", err)
	}
	out := map[string]any{}
	_ = json.NewDecoder(res.Body).Decode(&out)
	res.Body.Close()
	if out["matched"] != float64(1) {
		t.Fatalf("a book is matched by its file: %v", out)
	}
}

// A person can match a Kindle book by hand, mark junk "not a book", and the
// choice sticks through later reports.
func TestMatchKindleBooksByHand(t *testing.T) {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"docs": []any{}}) // Open Library knows nothing
	}))
	t.Cleanup(fake.Close)
	srv, st := setupWith(t, func(s *api.Server) {
		s.Worker.NewEnricher = func() *enrich.Client {
			c := enrich.New("")
			c.OpenLibraryURL, c.GoogleBooksURL = fake.URL, fake.URL
			return c
		}
	})
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	book, _ := st.UpsertBook("The Reptile Room", "Lemony Snicket", "", "")
	_ = st.AddCopy(cal, book, "/c/reptile.epub", "epub", "1")

	report := func() map[string]any {
		body := `{"device":"Kindle","plugin_version":"1.41.0","books":[` +
			`{"filename":"x9-file.epub","title":"x9 file","format":"epub","size":1,"md5":"aaa"},` +
			`{"filename":"thumbnail_1.epub","title":"thumbnail 1","format":"epub","size":1,"md5":"bbb"}]}`
		req, _ := http.NewRequest("POST", srv.URL+"/kosync/plugin/device", strings.NewReader(body))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", hex.EncodeToString(sum[:]))
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != 200 {
			t.Fatalf("report: %v", err)
		}
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		res.Body.Close()
		return out
	}
	attention := func() []any {
		_, out := admin.do("GET", "/api/me/kindle-books", nil, false)
		items, _ := out["items"].([]any)
		return items
	}
	if out := report(); out["matched"] != float64(0) || len(attention()) != 2 {
		t.Fatalf("nothing should match yet: %v / %v", out, attention())
	}

	ref := func(extra map[string]any) map[string]any {
		m := map[string]any{"kind": "device", "device": "Kindle", "filename": "x9-file.epub", "md5": "aaa"}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	if res, _ := admin.do("POST", "/api/me/kindle-match", ref(map[string]any{"book_id": book}), true); res.StatusCode != 200 {
		t.Fatalf("match: %d", res.StatusCode)
	}
	if res, _ := admin.do("POST", "/api/me/kindle-match", ref(map[string]any{"book_id": 99999}), true); res.StatusCode != 404 {
		t.Fatalf("no such book: %d", res.StatusCode)
	}
	if items := attention(); len(items) != 1 || items[0].(map[string]any)["filename"] != "thumbnail_1.epub" {
		t.Fatalf("after matching: %v", items)
	}
	// The choice survives the next report (the file is matched again by the choice).
	if out := report(); out["matched"] != float64(1) {
		t.Fatalf("a later report keeps the match: %v", out)
	}

	// The proper names for the plugin to tidy.
	req, _ := http.NewRequest("GET", srv.URL+"/kosync/plugin/names?device=Kindle", nil)
	req.Header.Set("x-auth-user", "admin")
	req.Header.Set("x-auth-key", hex.EncodeToString(sum[:]))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var names struct {
		Names []map[string]string `json:"names"`
	}
	_ = json.NewDecoder(res.Body).Decode(&names)
	res.Body.Close()
	if len(names.Names) != 1 || names.Names[0]["md5"] != "aaa" || names.Names[0]["title"] != "The Reptile Room" || names.Names[0]["author"] != "Lemony Snicket" {
		t.Fatalf("names: %+v", names)
	}

	// Junk is marked "not a book": it leaves the list and the counts, and stays gone.
	admin.do("POST", "/api/me/kindle-match", map[string]any{"kind": "device", "device": "Kindle", "filename": "thumbnail_1.epub", "md5": "bbb", "ignored": true}, true)
	if items := attention(); len(items) != 0 {
		t.Fatalf("junk should be gone: %v", items)
	}
	report()
	if items := attention(); len(items) != 0 {
		t.Fatalf("junk came back after a report: %v", items)
	}
	_, rs := admin.do("GET", "/api/me/reading-sync", nil, false)
	if devs, _ := rs["devices"].([]any); len(devs) != 1 || devs[0].(map[string]any)["books"] != float64(1) {
		t.Fatalf("junk is not counted: %v", rs["devices"])
	}

	// Forgetting the choice brings the book back to be matched.
	admin.do("POST", "/api/me/kindle-match", map[string]any{"kind": "device", "device": "Kindle", "filename": "thumbnail_1.epub", "md5": "bbb"}, true)
	if items := attention(); len(items) != 1 {
		t.Fatalf("after forgetting: %v", items)
	}

	// "Add to NovelCheck" makes a book of an entry that is in no library, with an
	// "N/A" author dropped, and the entry leaves the list for good.
	add := map[string]any{"kind": "device", "device": "Kindle", "filename": "thumbnail_1.epub", "md5": "bbb", "title": "Allegiant", "authors": "N/A", "add": true}
	if res, _ := admin.do("POST", "/api/me/kindle-match", add, true); res.StatusCode != 200 {
		t.Fatalf("add: %d", res.StatusCode)
	}
	if items := attention(); len(items) != 0 {
		t.Fatalf("an added book is settled: %v", items)
	}
	report()
	if items := attention(); len(items) != 0 {
		t.Fatalf("an added book stays settled after a report: %v", items)
	}
	if _, found := admin.do("GET", "/api/books?q=Allegiant", nil, false); found["books"] == nil || len(found["books"].([]any)) == 0 {
		t.Fatalf("the added book should be findable: %v", found)
	}
}

// The plugin can search the library by any words, see a book's details, and
// put a book on the Nightstand.
func TestPluginSearchAndNightstand(t *testing.T) {
	lib := t.TempDir()
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.CalibreDir = lib })
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	key := hex.EncodeToString(sum[:])
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	mk := func(title, author string, withFile bool) int64 {
		id, _ := st.UpsertBook(title, author, "", "")
		if withFile {
			p := filepath.Join(lib, title+".epub")
			_ = os.WriteFile(p, []byte("epub bytes"), 0o644)
			_ = st.AddCopy(cal, id, p, "epub", "1")
		} else {
			_ = st.AddCopy(cal, id, "/nowhere/"+title+".azw3", "azw3", "1")
		}
		return id
	}
	reptile := mk("The Reptile Room", "Lemony Snicket", true)
	mk("Nine's Legacy", "Pittacus Lore", true)
	mk("Paper Only", "Some Author", false)

	get := func(path string) (int, map[string]any) {
		req, _ := http.NewRequest("GET", srv.URL+path, nil)
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	post := func(path, body string) int {
		req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader(body))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if code, _ := get("/kosync/plugin/search?q=reptile"); code != 200 {
		t.Fatalf("signed in: %d", code)
	}
	// any words, any order, and only books with a file to download
	code, out := get("/kosync/plugin/search?q=snicket+reptile&device=Kindle")
	books, _ := out["books"].([]any)
	if code != 200 || len(books) != 1 {
		t.Fatalf("search: %d %v", code, out)
	}
	hit := books[0].(map[string]any)
	if hit["title"] != "The Reptile Room" || hit["format"] != "epub" || hit["on_device"] != false ||
		!strings.HasPrefix(hit["url"].(string), "/kosync/plugin/book/"+itoa(reptile)+"/") {
		t.Fatalf("hit: %v", hit)
	}
	if _, out := get("/kosync/plugin/search?q=paper+only"); len(out["books"].([]any)) != 1 || out["books"].([]any)[0].(map[string]any)["no_file"] != true {
		t.Fatalf("a library book with nothing to download is listed, marked no_file: %v", out)
	}
	if _, out := get("/kosync/plugin/new?"); len(out["books"].([]any)) != 2 {
		t.Fatalf("New still lists only books with a file: %v", out)
	}
	if _, out := get("/kosync/plugin/search?q=x"); len(out["books"].([]any)) != 0 {
		t.Fatalf("a one-letter search: %v", out)
	}

	// the "new in library" list, and what is already on the device
	if _, out := get("/kosync/plugin/new"); len(out["books"].([]any)) != 2 {
		t.Fatalf("new: %v", out)
	}
	_, _ = st.SaveDeviceBooks(1, "Kindle", []store.DeviceBook{{Filename: "r.epub", Title: "The Reptile Room", Author: "Lemony Snicket", Format: "epub", MD5: "abc"}})
	if _, out := get("/kosync/plugin/search?q=reptile&device=Kindle"); out["books"].([]any)[0].(map[string]any)["on_device"] != true {
		t.Fatalf("on device: %v", out)
	}

	// details, then onto the Nightstand
	if code, info := get("/kosync/plugin/info/" + itoa(reptile)); code != 200 || info["title"] != "The Reptile Room" || info["url"] == nil {
		t.Fatalf("info: %d %v", code, info)
	}
	if code := post("/kosync/plugin/nightstand", `{"book_id":`+itoa(reptile)+`}`); code != 200 {
		t.Fatalf("add: %d", code)
	}
	if code := post("/kosync/plugin/nightstand", `{"book_id":99999}`); code != 404 {
		t.Fatalf("no such book: %d", code)
	}
	if _, out := get("/kosync/plugin/search?q=reptile"); out["books"].([]any)[0].(map[string]any)["queue"] != "queued" {
		t.Fatalf("on the nightstand: %v", out)
	}
	if _, out := get("/kosync/plugin/up-next"); len(out["books"].([]any)) != 1 {
		t.Fatalf("up next: %v", out)
	}

	// ask for the format the family lacks, and look up a book it does not have
	_, info := get("/kosync/plugin/info/" + itoa(reptile))
	if r, _ := info["request"].([]any); len(r) != 1 || r[0] != "audio" || info["in_library"] != true {
		t.Fatalf("what can be asked: %v", info)
	}
	if code := post("/kosync/plugin/wish", `{"book_id":`+itoa(reptile)+`,"format":"audio"}`); code != 200 {
		t.Fatalf("wish: %d", code)
	}
	if code := post("/kosync/plugin/wish", `{"book_id":`+itoa(reptile)+`,"format":"audio"}`); code != 409 {
		t.Fatalf("asked twice: %d", code)
	}
	if code := post("/kosync/plugin/wish", `{"book_id":`+itoa(reptile)+`,"format":"paper"}`); code != 400 {
		t.Fatalf("bad format: %d", code)
	}
	if _, info := get("/kosync/plugin/info/" + itoa(reptile)); len(info["wished"].([]any)) != 1 {
		t.Fatalf("wished: %v", info)
	}
	if code := post("/kosync/plugin/check", `{"title":"A Book Nobody Has","author":"Nobody"}`); code != 200 {
		t.Fatalf("check: %d", code)
	}
	if code := post("/kosync/plugin/check", `{"title":""}`); code != 400 {
		t.Fatalf("empty check: %d", code)
	}
	if !(&store.User{Role: store.RoleAdmin}).MayUseAI() || (&store.User{Role: store.RoleRestricted}).MayUseAI() || !(&store.User{Role: store.RoleRestricted, AIFeatures: true}).MayUseAI() {
		t.Fatal("kids look up only when a parent allows it")
	}
}

// An e-reader report with a raw tab or line break inside a file name is still read (it was refused as "bad request").
func TestDeviceReportWithControlCharacters(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	body := "{\"device\":\"Kindle\",\"books\":[{\"filename\":\"A\tTab\nBook.epub\",\"format\":\"epub\",\"title\":\"A \\\"quoted\\\" title\",\"size\":10}]}"
	req, _ := http.NewRequest("POST", srv.URL+"/kosync/plugin/device", strings.NewReader(body))
	req.Header.Set("x-auth-user", "admin")
	req.Header.Set("x-auth-key", hex.EncodeToString(sum[:]))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("report with a tab and a line break: %d", res.StatusCode)
	}
}

// KOReader writes an empty Lua table as {}: the report is accepted and the stored list is left alone.
func TestDeviceReportWithEmptyObjectBooks(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	req, _ := http.NewRequest("POST", srv.URL+"/kosync/plugin/device", strings.NewReader(`{"device":"Empty Kindle","plugin_version":"1.0.0","books":{}}`))
	req.Header.Set("x-auth-user", "admin")
	req.Header.Set("x-auth-key", hex.EncodeToString(sum[:]))
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("report with books {}: %v %v", err, res)
	}
}
