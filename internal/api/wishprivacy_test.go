package api_test

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A parent (editor) sees only their own wishes and cannot approve; only an admin sees everyone's and decides.
func TestEditorSeesOnlyOwnWishes(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("POST", "/api/admin/users", map[string]any{"username": "mom", "password": "mompass1234", "role": "editor"}, true)
	mom := login(t, srv, "mom", "mompass1234")
	id, _ := st.UpsertBook("Wished", "Someone", "", "")
	if res, _ := admin.do("POST", "/api/books/"+strconv.FormatInt(id, 10)+"/wish", map[string]any{}, true); res.StatusCode != 200 {
		t.Fatalf("wish: %d", res.StatusCode)
	}
	_, l := mom.do("GET", "/api/wishlist", nil, false)
	if l["manager"] == true || len(l["items"].([]any)) != 0 {
		t.Fatalf("an editor sees someone else's wish: %v", l)
	}
	if res, _ := mom.do("POST", "/api/wishlist/1/approve", nil, true); res.StatusCode != 403 {
		t.Fatalf("an editor decided a wish: %d", res.StatusCode)
	}
	_, l = admin.do("GET", "/api/wishlist", nil, false)
	if l["manager"] != true || len(l["items"].([]any)) != 1 {
		t.Fatalf("the admin sees everyone's: %v", l)
	}
}

// The Free books page lists books for anyone signed in, says whether they may add, and passes covers on.
func TestFreeBrowse(t *testing.T) {
	gut := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/cache/") {
			_, _ = w.Write([]byte("jpegbytes"))
			return
		}
		_, _ = w.Write([]byte(`{"results":[{"id":84,"title":"Frankenstein","authors":[{"name":"Shelley, Mary"}],"formats":{"application/epub+zip":"u"}}]}`))
	}))
	defer gut.Close()
	srv, _ := setupWith(t, func(s *api.Server) { s.Free.Base = gut.URL; s.Free.CoverBase = gut.URL })
	admin := login(t, srv, "admin", "adminpass1")
	_, d := admin.do("GET", "/api/free/browse?topic=Classics", nil, false)
	items, _ := d["items"].([]any)
	if len(items) != 1 || d["can_add"] != true || items[0].(map[string]any)["author"] != "Mary Shelley" {
		t.Fatalf("browse: %v", d)
	}
	if res, err := admin.http.Get(srv.URL + "/api/free/cover/84"); err != nil || res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("cover: %v %v", err, res)
	}
}

// An admin adds an OPDS catalog; everyone can search it, only the admin sees its address, and nobody gets the password back.
func TestFreeCatalogs(t *testing.T) {
	var srv2 *httptest.Server
	srv2 = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, _ := r.BasicAuth(); u != "me" || p != "secret" {
			http.Error(w, "no", 401)
			return
		}
		switch r.URL.Path {
		case "/opds":
			_, _ = w.Write([]byte(`<feed><link rel="search" href="/s?q={searchTerms}"/></feed>`))
		default:
			_, _ = w.Write([]byte(`<feed><entry><title>Emma</title><author><name>Jane Austen</name></author><link rel="http://opds-spec.org/acquisition" type="application/epub+zip" href="/e.epub"/></entry></feed>`))
		}
	}))
	defer srv2.Close()
	srv, _ := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	_, d := admin.do("PUT", "/api/admin/free-catalogs", map[string]any{"catalogs": []map[string]string{{"name": "Mine", "url": srv2.URL + "/opds", "user": "me", "pass": "secret"}}}, true)
	cats, _ := d["catalogs"].([]any)
	if len(cats) != 1 || cats[0].(map[string]any)["has_pass"] != true || strings.Contains(fmt.Sprint(d), "secret") {
		t.Fatalf("saved: %v", d)
	}
	id := cats[0].(map[string]any)["id"].(string)
	// saving again without the password keeps it
	admin.do("PUT", "/api/admin/free-catalogs", map[string]any{"catalogs": []map[string]string{{"id": id, "name": "Mine", "url": srv2.URL + "/opds", "user": "me"}}}, true)
	_, s := admin.do("GET", "/api/free/catalog?id="+id+"&q=emma", nil, false)
	items, _ := s["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["title"] != "Emma" {
		t.Fatalf("search: %v", s)
	}
	_, pub := admin.do("GET", "/api/free/catalogs", nil, false)
	if strings.Contains(fmt.Sprint(pub), "http://") {
		t.Fatalf("the public list shows addresses: %v", pub)
	}
	if res, _ := admin.do("PUT", "/api/admin/free-catalogs", map[string]any{"catalogs": []map[string]string{{"name": "Bad", "url": "ftp://x"}}}, true); res.StatusCode != 400 {
		t.Fatalf("a bad address was accepted: %d", res.StatusCode)
	}
}

// The e-reader's Free books menu searches Gutenberg through the sync-key endpoint.
func TestPluginFreeSearch(t *testing.T) {
	gut := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"results":[{"id":84,"title":"Frankenstein","authors":[{"name":"Shelley, Mary"}],"formats":{"application/epub+zip":"u"}}]}`))
	}))
	defer gut.Close()
	srv, st := setupWith(t, func(s *api.Server) { s.Free.Base = gut.URL })
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	req, _ := http.NewRequest("GET", srv.URL+"/kosync/plugin/free-search?q=frank", nil)
	req.Header.Set("x-auth-user", "admin")
	req.Header.Set("x-auth-key", hex.EncodeToString(sum[:]))
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("free-search: %v %v", err, res)
	}
	var out struct {
		Books  []struct{ Title, Author string }
		CanAdd bool `json:"can_add"`
	}
	_ = json.NewDecoder(res.Body).Decode(&out)
	if len(out.Books) != 1 || out.Books[0].Author != "Mary Shelley" || !out.CanAdd {
		t.Fatalf("answer: %+v", out)
	}
}

// A catalog set to search by itself is asked when a book is checked, and a different book is not mistaken for it.
func TestAutoCatalogFindsTheFreeCopy(t *testing.T) {
	cat := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/opds" {
			_, _ = w.Write([]byte(`<feed><link rel="search" href="/s?q={searchTerms}"/></feed>`))
			return
		}
		_, _ = w.Write([]byte(`<feed><entry><title>Emma</title><author><name>Jane Austen</name></author><link rel="http://opds-spec.org/acquisition" type="application/epub+zip" href="/e.epub"/></entry></feed>`))
	}))
	defer cat.Close()
	srv, _ := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("PUT", "/api/admin/free-catalogs", map[string]any{"catalogs": []map[string]any{{"name": "Mine", "url": cat.URL + "/opds", "auto": true}, {"name": "Manual", "url": cat.URL + "/opds"}}}, true)
	_, d := admin.do("GET", "/api/free?title=Emma&author=Jane+Austen", nil, false)
	if d["free"] != true || d["from"] != "from Mine" {
		t.Fatalf("found: %v", d)
	}
	if _, d := admin.do("GET", "/api/free?title=Persuasion&author=Jane+Austen", nil, false); d["free"] == true {
		t.Fatalf("a different book was taken for it: %v", d)
	}
}

// A catalog can be switched off, ordered by priority and tested; the daily limit stops added books.
func TestCatalogOptions(t *testing.T) {
	cat := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/opds" {
			_, _ = w.Write([]byte(`<feed><link rel="search" href="/s?q={searchTerms}"/></feed>`))
			return
		}
		_, _ = w.Write([]byte(`<feed/>`))
	}))
	defer cat.Close()
	srv, _ := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	_, d := admin.do("PUT", "/api/admin/free-catalogs", map[string]any{"catalogs": []map[string]any{
		{"name": "Second", "url": cat.URL + "/opds", "prio": 2, "daily": 3},
		{"name": "First", "url": cat.URL + "/opds", "prio": 1},
		{"name": "Hidden", "url": cat.URL + "/opds", "off": true},
	}}, true)
	rows := d["catalogs"].([]any)
	if len(rows) != 3 || rows[0].(map[string]any)["daily"].(float64) != 3 || rows[2].(map[string]any)["off"] != true {
		t.Fatalf("admin list: %v", d)
	}
	_, pub := admin.do("GET", "/api/free/catalogs", nil, false)
	names := pub["catalogs"].([]any)
	if len(names) != 2 || names[0].(map[string]any)["name"] != "First" {
		t.Fatalf("public list should be the two that are on, First first: %v", pub)
	}
	id := rows[1].(map[string]any)["id"].(string)
	if _, r := admin.do("POST", "/api/admin/free-catalogs/test", map[string]string{"id": id}, true); r["ok"] != true {
		t.Fatalf("test: %v", r)
	}
}

// The home address an admin saves reaches every Kindle with its next task poll.
func TestHomeAddressRidesWithTasks(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	if res, _ := admin.do("PUT", "/api/admin/home-address", map[string]string{"address": "http://192.168.1.20:8080"}, true); res.StatusCode != 200 {
		t.Fatalf("save: %d", res.StatusCode)
	}
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	req, _ := http.NewRequest("GET", srv.URL+"/kosync/plugin/tasks?device=Test", nil)
	req.Header.Set("x-auth-user", "admin")
	req.Header.Set("x-auth-key", hex.EncodeToString(sum[:]))
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("tasks: %v %v", err, res)
	}
	var out struct{ Home string }
	_ = json.NewDecoder(res.Body).Decode(&out)
	if out.Home != "http://192.168.1.20:8080" {
		t.Fatalf("home: %q", out.Home)
	}
}

// The e-reader's free-copy lookup says whether the person may add, so a button is only shown to someone who can.
func TestPluginFreeLookupSaysCanAdd(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	req, _ := http.NewRequest("GET", srv.URL+"/kosync/plugin/free?title=Emma&author=Jane+Austen", nil)
	req.Header.Set("x-auth-user", "admin")
	req.Header.Set("x-auth-key", hex.EncodeToString(sum[:]))
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("free: %v %v", err, res)
	}
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	if out["can_add"] != true || out["free"] != false {
		t.Fatalf("answer: %v", out)
	}
}

// LibriVox's list is passed on with only LibriVox's own pages as links.
func TestLibriVoxNeedsAQuery(t *testing.T) {
	srv, _ := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	if res, _ := admin.do("GET", "/api/free/librivox?q=", nil, false); res.StatusCode != 400 {
		t.Fatalf("an empty search: %d", res.StatusCode)
	}
}

// An admin can switch the automatic free copies off and set limits; the day's counts are kept in a setting.
func TestFreeOptions(t *testing.T) {
	srv, _ := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	_, o := admin.do("GET", "/api/admin/free-options", nil, false)
	if o["auto_wishes"] != true || o["per_pass"].(float64) != 5 || o["gutenberg_daily"].(float64) != 0 {
		t.Fatalf("defaults: %v", o)
	}
	_, o = admin.do("PUT", "/api/admin/free-options", map[string]any{"auto_wishes": false, "per_pass": 2, "gutenberg_daily": 10}, true)
	if o["auto_wishes"] != false || o["per_pass"].(float64) != 2 || o["gutenberg_daily"].(float64) != 10 {
		t.Fatalf("saved: %v", o)
	}
	if res, _ := admin.do("PUT", "/api/admin/free-options", map[string]any{"auto_wishes": true, "per_pass": 0, "gutenberg_daily": 0}, true); res.StatusCode != 400 {
		t.Fatalf("books per half hour 0 was accepted: %d", res.StatusCode)
	}
}

// A free book the Calibre library already has isn't offered (adding it would only say it's already there); one the
// family has only as an audiobook still is.
func TestFreeBrowseLeavesOutOwnedBooks(t *testing.T) {
	gut := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"results":[{"id":84,"title":"Frankenstein","authors":[{"name":"Shelley, Mary"}],"formats":{"application/epub+zip":"u"}},
			{"id":345,"title":"Dracula","authors":[{"name":"Stoker, Bram"}],"formats":{"application/epub+zip":"u"}},
			{"id":1342,"title":"Pride and Prejudice","authors":[{"name":"Austen, Jane"}],"formats":{"application/epub+zip":"u"}}]}`))
	}))
	defer gut.Close()
	srv, st := setupWith(t, func(s *api.Server) { s.Free.Base = gut.URL; s.Free.CoverBase = gut.URL })
	admin := login(t, srv, "admin", "adminpass1")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	frank, _ := st.UpsertBook("Frankenstein", "Mary Shelley", "", "")
	_ = st.AddCopy(cal, frank, "/c/frankenstein.epub", "epub", "1")
	abs, _ := st.EnsureCatalog("Audiobookshelf", "custom")
	drac, _ := st.UpsertBook("Dracula", "Bram Stoker", "", "")
	_ = st.AddCopy(abs, drac, "abs:li_1", "audio", "li_1")
	_, d := admin.do("GET", "/api/free/browse?topic=Classics", nil, false)
	var titles []string
	for _, it := range d["items"].([]any) {
		titles = append(titles, it.(map[string]any)["title"].(string))
	}
	if strings.Join(titles, ",") != "Dracula,Pride and Prejudice" {
		t.Fatalf("Frankenstein is in Calibre already: %v", titles)
	}
}
