package api_test

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/config"
	"github.com/zachcurry13/novelcheck/internal/covers"
	"github.com/zachcurry13/novelcheck/internal/enrich"
	"github.com/zachcurry13/novelcheck/internal/kosync"
	"github.com/zachcurry13/novelcheck/internal/store"
	xteinkapp "github.com/zachcurry13/novelcheck/xteink-app"
)

// xteink is a NovelCheck with a small library and an e-reader that runs the app (a stand-in: xteink-app/testdata).
type xteink struct {
	t             *testing.T
	srv           *httptest.Server
	st            *store.Store
	admin         *client
	lua, dir      string
	data, library string
	ids           map[string]int64
}

func newXteink(t *testing.T) *xteink {
	x := &xteink{t: t, dir: t.TempDir(), data: t.TempDir(), library: t.TempDir(), ids: map[string]int64{}}
	for _, name := range []string{"lua5.5", "lua5.4", "lua"} {
		if p, err := exec.LookPath(name); err == nil && x.lua == "" {
			x.lua = p
		}
	}
	if x.lua == "" || runtime.GOOS != "linux" {
		t.Skip("the app on a stand-in reader needs Linux with lua5.5 or lua5.4")
	}
	fake := fakeBooks(t)
	x.srv, x.st = setupWith(t, func(s *api.Server) {
		s.Cfg = config.Config{CalibreDir: x.library, DataDir: x.data, SessionDays: 1}
		s.Covers = covers.Cache{Dir: t.TempDir(), OpenLibraryURL: fake.URL, SearchURL: fake.URL, GoogleURL: fake.URL, AmazonURL: fake.URL}
		s.Worker.NewEnricher = func() *enrich.Client {
			c := enrich.New("")
			c.OpenLibraryURL, c.GoogleBooksURL = fake.URL, fake.URL
			return c
		}
	})
	_ = x.st.SetSetting(store.KeyModuleKOReader, "true")
	_ = x.st.SetSetting(store.KeyLLMBaseURL, fake.URL)
	_ = x.st.SetSetting(store.KeyLLMModel, "test-model")
	x.admin = login(t, x.srv, "admin", "adminpass1")

	x.book("The Quiet Harbor", "Mara Ellison", "Harbor Lights", 1, "epub", 63<<10, 1)
	x.book("The Lantern Keeper", "Theo Marsh", "Lanterns", 1, "epub", 200<<10, 2)
	x.book("The Lantern Keeper's Oath", "Theo Marsh", "Lanterns", 2, "epub", 5<<10, 2)
	x.book("Salt & Starlight: A Novel of the Outer Islands and the People Who Stayed There", "Inés Calder", "", 0, "epub", 9<<20, 4)
	x.book("Winter at Fallow House", "Priya Anand", "", 0, "pdf", 30<<10, -1)
	x.book("A Paper Moon", "Oskar Lind", "", 0, "epub", 4<<10, 0)
	for _, n := range []string{"Ash", "Birch", "Cedar", "Elm", "Fir", "Hazel", "Juniper", "Larch"} {
		x.book("The "+n+" Tree", "June Whitlock", "Woodland", 0, "epub", 3<<10, 0)
	}
	u, _ := x.st.UserByName("admin")
	_ = x.st.Enqueue(u.ID, x.ids["The Quiet Harbor"])
	_ = x.st.Enqueue(u.ID, x.ids["The Lantern Keeper"])
	_ = x.st.Enqueue(u.ID, x.ids["Winter at Fallow House"])
	col, _ := x.st.CreateCollection(store.NewCollection{Name: "Trees and houses", Description: "Quiet books about places", By: "admin"})
	_, _ = x.st.AddToCollection(col, []int64{x.ids["The Ash Tree"], x.ids["The Elm Tree"], x.ids["Winter at Fallow House"]}, nil)
	x.source(xteinkapp.SignIn{})
	return x
}

// book puts a book of this size into the library, with a cover and (level 0 or more) a rating.
func (x *xteink) book(title, author, series string, index float64, format string, size, level int) {
	dir := filepath.Join(x.library, author, strings.ReplaceAll(title, ":", "_"))
	_ = os.MkdirAll(dir, 0o755)
	file := filepath.Join(dir, "book."+format)
	body := bytes.Repeat([]byte(title+" by "+author+". "), size/len(title)+1)[:size]
	copy(body, "PK\x03\x04")
	_ = os.WriteFile(file, body, 0o644)
	pic := image.NewGray(image.Rect(0, 0, 200, 300))
	for i := range pic.Pix {
		pic.Set(i%200, i/200, color.Gray{uint8(60 + (i%200+i/200+int(title[len(title)/2])*3)%150)})
	}
	var jpg bytes.Buffer
	_ = jpeg.Encode(&jpg, pic, nil)
	_ = os.WriteFile(filepath.Join(dir, "cover.jpg"), jpg.Bytes(), 0o644)
	cat, _ := x.st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	id, err := x.st.UpsertBook(title, author, "", "")
	if err != nil {
		x.t.Fatal(err)
	}
	_ = x.st.SetBlurb(id, "A keeper of an old light finds letters that were never sent, and the people they were meant for.")
	_ = x.st.AddCopy(cat, id, file, format, itoa(id))
	_, _ = x.st.DB.Exec(`UPDATE books SET series = ?, series_index = ? WHERE id = ?`, series, index, id)
	if level >= 0 {
		_ = x.st.SaveAnalysis(id, store.Analysis{SpiceLevel: &level, SpiceReason: "Kissing, and one scene that ends at the bedroom door.", Confidence: "high", Model: "test-model",
			SummaryVerdict: "A warm story about a town and its secrets."})
	}
	x.ids[title] = id
}

// source writes the app the reader runs, its sleep screen, and the cover inside a book.
func (x *xteink) source(in xteinkapp.SignIn) {
	src, err := xteinkapp.Source(in)
	sleep, err2 := xteinkapp.SleepSource(in)
	cover, err3 := os.ReadFile(filepath.Join(x.library, "Mara Ellison", "The Quiet Harbor", "cover.jpg"))
	if err := errors.Join(err, err2, err3); err != nil {
		x.t.Fatal(err)
	}
	for name, b := range map[string][]byte{"index.lua": src, "lockscreen.lua": sleep, "cover.jpg": cover} {
		if err := os.WriteFile(filepath.Join(x.dir, name), b, 0o644); err != nil {
			x.t.Fatal(err)
		}
	}
}

// run uses the app the way a script in xteink-app/testdata says. XTEINK_PICS=<folder> keeps the pictures of its screens.
func (x *xteink) run(script string) {
	x.t.Helper()
	at := filepath.Join("..", "..", "xteink-app", "testdata")
	out, err := exec.Command(x.lua, filepath.Join(at, "run.lua"), x.dir, x.srv.URL, filepath.Join(at, script)).CombinedOutput()
	if to := os.Getenv("XTEINK_PICS"); to != "" {
		_ = os.CopyFS(to, os.DirFS(filepath.Join(x.dir, "pics")))
		_ = os.RemoveAll(filepath.Join(x.dir, "pics"))
	}
	if err != nil {
		x.t.Fatalf("%s: %v\n%s", script, err, out)
	}
	if len(out) > 0 {
		x.t.Logf("%s: %s", script, out)
	}
}

// key is what the app signs its requests with.
func (x *xteink) key() string {
	_, ks := x.admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	return hex.EncodeToString(sum[:])
}

func TestXteinkApp(t *testing.T) {
	x := newXteink(t)
	const device = "Sam's Xteink"
	x.run("first.lua")

	// what the first evening left in NovelCheck
	u, _ := x.st.UserByName("admin")
	_, sync := x.admin.do("GET", "/api/me/reading-sync", nil, false)
	devices := sync["devices"].([]any)
	if one := devices[0].(map[string]any); len(devices) != 1 || one["name"] != device || one["plugin_version"] != "xteink "+xteinkapp.Version {
		t.Fatalf("the reader's report: %v", devices)
	}
	if doc, _ := kosync.PartialMD5(filepath.Join(x.library, "Theo Marsh", "The Lantern Keeper", "book.epub")); !x.reported(u.ID, device, doc) {
		t.Fatal("the fingerprint the app made is not the one KOReader makes")
	}

	// jobs for it, one it can't do and one for any Kindle
	for _, task := range []map[string]any{{"kind": "selftest"}, {"kind": "download_books", "book_ids": []int64{x.ids["The Ash Tree"]}}, {"kind": "backup"}, {"kind": "tidy"}} {
		task["device"] = device
		if res, out := x.admin.do("POST", "/api/me/kindle-tasks", task, true); res.StatusCode != 200 {
			t.Fatalf("%v: %d %v", task, res.StatusCode, out)
		}
	}
	x.admin.do("POST", "/api/me/kindle-tasks", map[string]any{"kind": "report"}, true)
	// deleting: only what the app downloaded, not a file someone put on the reader
	_, list := x.admin.do("GET", "/api/me/kindle-tasks?device="+url.QueryEscape(device), nil, false)
	var gone []string
	for _, f := range list["files"].([]any) {
		if f := f.(map[string]any); f["removable"] == true && strings.HasPrefix(f["filename"].(string), "Salt") {
			gone = append(gone, f["filename"].(string))
		}
	}
	for _, c := range []struct {
		files []string
		want  int
	}{{[]string{"Field Notes.txt"}, 400}, {append(gone, "Field Notes.txt"), 200}} {
		if res, out := x.admin.do("POST", "/api/me/kindle-tasks", map[string]any{"device": device, "kind": "delete_books", "filenames": c.files}, true); res.StatusCode != c.want {
			t.Fatalf("deleting %v: %d %v", c.files, res.StatusCode, out)
		}
	}
	_ = x.st.SetSetting("home_address", strings.Replace(x.srv.URL, "127.0.0.1", "localhost", 1))
	x.run("again.lua")

	status := map[string]string{}
	for _, task := range x.st.KindleTasksOf(u.ID, 30) {
		status[task.Kind] = task.Status
	}
	for kind, want := range map[string]string{"selftest": "done", "download_books": "done", "backup": "done", "delete_books": "done", "tidy": "waiting", "report": "waiting"} {
		if status[kind] != want {
			t.Errorf("the job %s is %q, not %q", kind, status[kind], want)
		}
	}
	if a, b := x.st.RatingOf(u.ID, x.ids["The Quiet Harbor"]), x.st.RatingOf(u.ID, x.ids["The Lantern Keeper"]); a != 4 || b != 5 {
		t.Errorf("stars: %v and %v", a, b)
	}
	if all := x.st.RecentFeedback(9); len(all) != 1 || all[0].BookID != x.ids["The Quiet Harbor"] || all[0].Level != 1 || x.st.LevelToAsk(u, x.ids["The Lantern Keeper"]) != nil {
		t.Errorf("the AI's level: one was right, one was skipped: %+v", all)
	}
	var day string
	_ = x.st.DB.Get(&day, `SELECT finished FROM imported_reads WHERE user_id = ? AND book_id = ?`, u.ID, x.ids["The Quiet Harbor"])
	if want := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02"); day != want {
		t.Errorf("finished on %q, not on the last day it was read, %s", day, want)
	}
	var secs int64
	for _, n := range x.st.ReadingByDay(u.ID, time.Now().AddDate(0, 0, -3), time.UTC) {
		secs += n
	}
	if secs != 5400 {
		t.Errorf("reading time: %d seconds", secs)
	}
	if left := x.st.LeftBooks(u.ID); len(left) != 0 {
		t.Errorf("still to decide: %v", left)
	}

	// the backup: the person's files and the app's own, without the library's books and without the sign-in
	root := filepath.Join(x.data, "kindle-backup", itoa(u.ID), device)
	if got, _ := os.ReadFile(filepath.Join(root, "Documents", "Recipes.txt")); !bytes.Equal(got, bytes.Repeat([]byte("flour, sugar, butter\n"), 9000)) {
		t.Errorf("the backup of a document: %d bytes", len(got))
	}
	key := x.key()
	_ = filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		if b, _ := os.ReadFile(p); bytes.Contains(b, []byte(key)) || strings.HasSuffix(p, ".epub") || strings.HasSuffix(p, ".xtapp") {
			t.Errorf("%s does not belong in the backup", p)
		}
		return nil
	})
	var bodies string
	_ = x.st.DB.Get(&bodies, `SELECT group_concat(body, '') FROM device_logs`)
	for _, want := range []string{"XTEINK APP LOG (a check", "folder Documents: files 2, write true", "library limit 100: nothing (invalid_argument)", "library limit 20: 3 of 3 × "} {
		if !strings.Contains(bodies, want) {
			t.Errorf("the logs lack %q", want)
		}
	}
	if strings.Contains(bodies, key) {
		t.Error("the logs hold the sign-in")
	}
}

// What goes wrong on the reader is told by itself, once, with the file and the line it happened in.
func TestXteinkAppTellsItsProblems(t *testing.T) {
	x := newXteink(t)
	u, _ := x.st.UserByName("admin")
	code, _ := x.st.KosyncCode(u.ID, false)
	x.source(xteinkapp.NewSignIn(x.srv.URL, "admin", code, "Sam's Xteink"))
	x.run("problems.lua")

	logs, _ := x.st.RecentLogs(20)
	var all string
	for _, l := range logs {
		all += l.Body + "\n"
	}
	at := regexp.MustCompile(`Problem: ui\.lua:(\d+): attempt to call`).FindStringSubmatch(all)
	if at == nil {
		t.Fatalf("no problem with its place in the logs:\n%s", all)
	}
	src, _ := os.ReadFile("../../xteink-app/app/ui.lua")
	n, _ := strconv.Atoi(at[1])
	if line := strings.Split(string(src), "\n")[n-1]; !strings.Contains(line, "polygon") {
		t.Errorf("line %d of ui.lua is not where it broke: %s", n, line)
	}
	for _, want := range []string{"no new books, offline", "the report broke", "stack traceback", "GET /kosync/plugin/hidden: the reader never answered", "the app was closed in the middle of: "} {
		if strings.Count(all, "Problem: ") == 0 || !regexp.MustCompile(`Problem: .*`+regexp.QuoteMeta(want)+`|`+regexp.QuoteMeta(want)).MatchString(all) {
			t.Errorf("the logs lack %q", want)
		}
	}
	if n := strings.Count(all, "Problem: ui.lua"); n != 1 {
		t.Errorf("the same problem was told in full %d times", n)
	}
	if strings.Contains(all, x.key()) {
		t.Error("the logs hold the sign-in")
	}
}

// The backup holds what an app can reach, and brings it back to a reader that was reset, with the books from NovelCheck.
func TestXteinkBackupAndRestore(t *testing.T) {
	x := newXteink(t)
	u, _ := x.st.UserByName("admin")
	code, _ := x.st.KosyncCode(u.ID, false)
	x.source(xteinkapp.NewSignIn(x.srv.URL, "admin", code, "Sam's Xteink"))
	x.run("reset.lua")
	root := filepath.Join(x.data, "kindle-backup", itoa(u.ID), "Sam's Xteink")
	for name, want := range map[string]bool{"Documents/a/b/c/d/e/deep.txt": true, "Downloads/Chess-1.0.xtapp": true, "Pushed Fonts/Serif.ttf": true,
		"Downloads/NovelCheck-9.9.9 (1).xtapp": false, "Downloads/The Elm Tree - June Whitlock.epub": false} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(name))); (err == nil) != want {
			t.Errorf("in the backup, %s: %v", name, err == nil)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(root, "Documents", "list.txt")); string(b) != "[x] milk" {
		t.Errorf("the edited file in the backup: %q", b)
	}
}

// Many books, a slow reader, and a folder that takes no files.
func TestXteinkAppWithManyBooks(t *testing.T) {
	x := newXteink(t)
	u, _ := x.st.UserByName("admin")
	code, _ := x.st.KosyncCode(u.ID, false)
	x.source(xteinkapp.NewSignIn(x.srv.URL, "admin", code, "Sam's Xteink"))
	x.run("shelf.lua")
	var bodies string
	_ = x.st.DB.Get(&bodies, `SELECT group_concat(body, '') FROM device_logs`)
	if strings.Contains(bodies, "slow: ") || !strings.Contains(bodies, "47 in the library; ") {
		t.Errorf("the logs: %s", bodies)
	}
}

// The whole Nightstand is fetched at once over a slow connection, and books are taken off it on the reader.
func TestXteinkWholeNightstand(t *testing.T) {
	x := newXteink(t)
	u, _ := x.st.UserByName("admin")
	for i := 1; i <= 60; i++ {
		title := "Letter " + strconv.Itoa(i)
		x.book(title, "Rosa Quill", "", 0, "epub", 3<<10, 0)
		_ = x.st.Enqueue(u.ID, x.ids[title])
	}
	_ = x.st.Enqueue(u.ID, x.ids["Salt & Starlight: A Novel of the Outer Islands and the People Who Stayed There"])
	x.st.HideQueuedBook(u.ID, x.ids["Winter at Fallow House"])
	x.st.HideQueuedBook(u.ID, x.ids["The Quiet Harbor"])
	code, _ := x.st.KosyncCode(u.ID, false)
	x.source(xteinkapp.NewSignIn(x.srv.URL, "admin", code, "Sam's Xteink"))
	x.run("nightstand.lua")

	on := map[string]bool{}
	items, _ := x.st.ListQueue(u.ID, false)
	for _, it := range items {
		on[it.Title] = true
	}
	if len(items) != 59 || on["The Lantern Keeper"] || on["Letter 1"] || on["Letter 2"] || !on["Letter 3"] {
		t.Errorf("on the Nightstand: %d, %v", len(items), on)
	}
	var n int
	_ = x.st.DB.Get(&n, `SELECT COUNT(*) FROM device_books WHERE book_id = ?`, x.ids["Letter 6"])
	if p := x.st.ReadingProgress(u.ID)[x.ids["Letter 6"]]; p.Percent != 0.4 || n != 1 {
		t.Errorf("a book the reader names by its file: %+v, on the reader %d times", p, n)
	}
}

// A kid's reader, set up with the file a parent downloads: signed in at once, and a book above the limit is only asked for.
func TestXteinkAppForAKid(t *testing.T) {
	x := newXteink(t)
	x.admin.do("POST", "/api/admin/users", map[string]any{"username": "kid", "password": "kidpass12", "role": "restricted"}, true)
	_, _ = x.st.DB.Exec(`UPDATE users SET max_spice = 1, ai_features = 1 WHERE username = 'kid'`)
	kid, _ := x.st.UserByName("kid")
	code, _ := x.st.KosyncCode(kid.ID, false)
	x.source(xteinkapp.NewSignIn(x.srv.URL, "kid", code, "Kid's reader"))
	x.run("kid.lua")
	if _, q := x.admin.do("GET", "/api/requests", nil, false); len(q["open"].([]any)) != 1 {
		t.Fatalf("what the kid asked for: %v", q)
	}
}

// The sleep screen tells NovelCheck the place, the reading time and the passages by itself, each once, and what goes wrong.
func TestXteinkSleepScreen(t *testing.T) {
	x := newXteink(t)
	u, _ := x.st.UserByName("admin")
	code, _ := x.st.KosyncCode(u.ID, false)
	x.source(xteinkapp.NewSignIn(x.srv.URL, "admin", code, "Sam's Xteink"))
	x.run("sleep.lua")
	stills, _ := filepath.Glob(filepath.Join(x.dir, "reader", "files", "still-*.jpg"))
	if len(stills) != 1 {
		t.Fatalf("the covers kept for the sleep screen: %v", stills)
	}
	f, _ := os.Open(stills[0])
	defer f.Close()
	if c, _, err := image.DecodeConfig(f); err != nil || c.Width != 180 || c.Height != 300 {
		t.Errorf("a cover of 200 by 300 for the sleep screen: %d by %d, %v", c.Width, c.Height, err)
	}

	harbor := x.ids["The Quiet Harbor"]
	list := x.st.Highlights(u.ID, harbor)
	if len(list) != 3 || list[0].Text != "The light had been out for years." || list[0].Device != "Sam's Xteink" || len(list[0].TakenAt) != 19 {
		t.Errorf("the passages: %+v", list)
	}
	var secs int64
	for _, n := range x.st.ReadingByDay(u.ID, time.Now().AddDate(0, 0, -3), time.UTC) {
		secs += n
	}
	if secs != 3600+3000 {
		t.Errorf("reading time: %d seconds", secs)
	}
	var status, day string
	_ = x.st.DB.Get(&status, `SELECT status FROM queue_items WHERE user_id = ? AND book_id = ?`, u.ID, harbor)
	_ = x.st.DB.Get(&day, `SELECT finished FROM imported_reads WHERE user_id = ? AND book_id = ?`, u.ID, harbor)
	if status != "finished" || day == "" {
		t.Errorf("the finished book is %q on the Nightstand, finished on %q", status, day)
	}
	var bodies string
	_ = x.st.DB.Get(&bodies, `SELECT group_concat(body, '') FROM device_logs`)
	if strings.Contains(bodies, x.key()) || strings.Count(bodies, "(the sleep screen)\nProblem: ") != 1 || !strings.Contains(bodies, "SLEEP SCREEN\n") {
		t.Errorf("the logs: %s", bodies)
	}
}

// The downloads: signed in for the right person, never kept by a browser, and closed to everyone else.
func TestXteinkAppDownload(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	for name, role := range map[string]string{"kid": "restricted", "parent": "editor"} {
		admin.do("POST", "/api/admin/users", map[string]any{"username": name, "password": name + "pass12", "role": role}, true)
	}
	kid, _ := st.UserByName("kid")
	mom, _ := st.UserByName("parent")
	get := func(c *client, path string) int {
		t.Helper()
		res, err := c.http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode == 200 && (string(b[:4]) != "XTAP" || res.Header.Get("Cache-Control") != "no-store" || !strings.Contains(res.Header.Get("Content-Disposition"), xteinkapp.FileName())) {
			t.Fatalf("%s: % x %v", path, b[:4], res.Header)
		}
		return res.StatusCode
	}
	parent, child := login(t, srv, "parent", "parentpass12"), login(t, srv, "kid", "kidpass12")
	for _, c := range []struct {
		who  *client
		path string
		want int
	}{
		{admin, "/api/me/xteink-app.xtapp?name=Bedside", 200}, {child, "/api/me/xteink-app.xtapp", 200},
		{parent, "/api/admin/users/" + itoa(kid.ID) + "/xteink-app.xtapp", 200}, {admin, "/api/admin/users/" + itoa(mom.ID) + "/xteink-app.xtapp", 200},
		{child, "/api/admin/users/" + itoa(mom.ID) + "/xteink-app.xtapp", 403}, {&client{t: t, base: srv.URL, http: http.DefaultClient}, "/api/me/xteink-app.xtapp", 401},
		{&client{t: t, base: srv.URL, http: http.DefaultClient}, "/kosync/plugin/xteink-app.xtapp", 401},
	} {
		if got := get(c.who, c.path); got != c.want {
			t.Errorf("%s: %d, not %d", c.path, got, c.want)
		}
	}
	_ = st.SetSetting(store.KeyModuleKOReader, "false")
	if got := get(admin, "/api/me/xteink-app.xtapp"); got != 403 {
		t.Errorf("with e-readers off: %d", got)
	}
}

// reported says whether the reader told NovelCheck about a file with this fingerprint.
func (x *xteink) reported(userID int64, device, md5 string) bool {
	for _, f := range x.st.DeviceFiles(userID, device) {
		if f.MD5 == md5 {
			return true
		}
	}
	return false
}
