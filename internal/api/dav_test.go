package api_test

import (
	"bytes"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// statsFile writes a small KOReader statistics.sqlite3: Dune opened just
// now at page 172 of 400, and Mort read to the end long ago.
func statsFile(t *testing.T) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "statistics.sqlite3")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE book (id integer PRIMARY KEY autoincrement, title text, authors text, notes integer, last_open integer,
			highlights integer, pages integer, series text, language text, md5 text, total_read_time integer, total_read_pages integer)`,
		`CREATE TABLE page_stat_data (id_book integer, page integer NOT NULL DEFAULT 0, start_time integer NOT NULL DEFAULT 0,
			duration integer NOT NULL DEFAULT 0, total_pages integer NOT NULL DEFAULT 0, UNIQUE (id_book, page, start_time))`,
		fmt.Sprintf(`INSERT INTO book (title, authors, last_open, pages, md5, total_read_time) VALUES
			('Dune', 'Frank Herbert', %d, 400, 'aaa', 7200), ('Mort', 'Terry Pratchett', 1500000000, 300, 'bbb', 600),
			('Somebody Else''s Book', 'Nobody', 1500000000, 100, 'ccc', 60)`, time.Now().Unix()+60),
		`INSERT INTO page_stat_data VALUES (1, 172, 300, 30, 400), (2, 300, 50, 20, 300)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestKOReaderStatisticsFolder(t *testing.T) {
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.DataDir = t.TempDir() })
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, code := admin.do("GET", "/api/me/kosync", nil, false)
	if code["dav"] != "/dav/" {
		t.Fatalf("setup reply: %v", code)
	}
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	for i, b := range [][2]string{{"Dune", "Frank Herbert"}, {"Mort", "Terry Pratchett"}} {
		id, _ := st.UpsertBook(b[0], b[1], "", "")
		_ = st.AddCopy(cal, id, fmt.Sprintf("/c/%d.epub", i), "epub", fmt.Sprint(i+1))
		if b[0] == "Dune" {
			admin.do("POST", "/api/queue", map[string]int64{"book_id": id}, true)
		}
	}

	dav := func(method, path, pass string, body []byte) *http.Response {
		req, _ := http.NewRequest(method, srv.URL+path, bytes.NewReader(body))
		req.SetBasicAuth("admin", pass)
		if method == "PROPFIND" {
			req.Header.Set("Depth", "1")
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res
	}
	if res := dav("PROPFIND", "/dav/", "wrong", nil); res.StatusCode != 401 || res.Header.Get("WWW-Authenticate") == "" {
		t.Fatalf("wrong code: %d", res.StatusCode)
	}
	unsigned, _ := http.NewRequest("PROPFIND", srv.URL+"/dav/", nil) // KOReader without its login
	unsigned.Header.Set("User-Agent", "LuaSocket 3.0-rc1")
	if res, err := http.DefaultClient.Do(unsigned); err != nil || res.StatusCode != 401 {
		t.Fatalf("unsigned: %v", err)
	}
	if res := dav("PROPFIND", "/dav/", code["code"].(string), nil); res.StatusCode != 207 {
		t.Fatalf("browse the folder: %d", res.StatusCode)
	}
	// Profile says why a sign-in failed, and that the good one worked.
	_, rs := admin.do("GET", "/api/me/reading-sync", nil, false)
	log, _ := rs["webdav"].([]any)
	if len(log) != 3 {
		t.Fatalf("webdav log: %v", rs["webdav"])
	}
	notes := ""
	for _, l := range log {
		m := l.(map[string]any)
		notes += fmt.Sprintf("%v %s|", m["status"], m["note"])
	}
	for _, want := range []string{"207 worked", "sync code", "without a username"} {
		if !strings.Contains(notes, want) {
			t.Fatalf("webdav log lacks %q: %s", want, notes)
		}
	}
	// Whatever "start folder" KOReader is given exists once it asks (and can't climb out).
	for _, folder := range []string{"/dav/NovelCheck/", "/dav/a/b/", "/dav/../../etc/"} {
		if res := dav("PROPFIND", folder, code["code"].(string), nil); res.StatusCode != 207 {
			t.Fatalf("start folder %s: %d", folder, res.StatusCode)
		}
	}
	if res := dav("GET", "/dav/statistics.sqlite3", code["code"].(string), nil); res.StatusCode != 404 {
		t.Fatalf("first sync finds nothing: %d", res.StatusCode)
	}
	if res := dav("PUT", "/dav/statistics.sqlite3", code["code"].(string), statsFile(t)); res.StatusCode != 201 {
		t.Fatalf("upload: %d", res.StatusCode)
	}

	var books []any
	for i := 0; i < 100 && len(books) == 0; i++ {
		time.Sleep(20 * time.Millisecond)
		_, out := admin.do("GET", "/api/me/koreader-books", nil, false)
		books, _ = out["books"].([]any)
	}
	if len(books) != 3 || books[0].(map[string]any)["title"] != "Dune" || books[0].(map[string]any)["book_id"] == nil ||
		books[2].(map[string]any)["book_id"] != nil {
		t.Fatalf("koreader books: %v", books)
	}

	// The page turns become sittings for the reading log, linked to the library book.
	var sittings, linked int
	for i := 0; i < 250 && sittings == 0; i++ { // kept a moment after the books
		time.Sleep(20 * time.Millisecond)
		_ = st.DB.Get(&sittings, `SELECT COUNT(*) FROM reading_sessions WHERE source = 'koreader'`)
	}
	_ = st.DB.Get(&linked, `SELECT COUNT(*) FROM reading_sessions WHERE source = 'koreader' AND title = 'Dune' AND book_id IS NOT NULL`)
	if sittings != 2 || linked != 1 {
		t.Fatalf("reading log sittings: %d, Dune linked: %d", sittings, linked)
	}

	// The page turns arrive by the hour for the Reading stats page.
	_, statsOut := admin.do("GET", "/api/me/reading-stats", nil, false)
	statHours, _ := statsOut["hours"].([]any)
	if sb, _ := statsOut["books"].([]any); len(sb) != 3 || len(statHours) != 2 {
		t.Fatalf("reading stats: %v", statsOut)
	}
	if _, err := st.DB.Exec(`DELETE FROM reading_hours`); err != nil { // as if the file was uploaded before hours were kept
		t.Fatal(err)
	}
	_, statsOut = admin.do("GET", "/api/me/reading-stats", nil, false)
	statHours, _ = statsOut["hours"].([]any)
	if len(statHours) != 2 {
		t.Fatalf("hours should be read from the stored file: %v", statsOut["hours"])
	}
	total := 0.0
	for _, h := range statHours {
		total += h.([]any)[2].(float64)
	}
	if total != 50 {
		t.Fatalf("seconds read: %v", statHours)
	}

	// Dune was queued and opened since: Reading, 43%. Mort (finished long
	// ago, not queued) isn't added to your Nightstand.
	_, items := admin.doList("GET", "/api/queue")
	if len(items) != 1 || items[0]["status"] != "reading" {
		t.Fatalf("up next: %v", items)
	}
	if p, _ := items[0]["progress"].(map[string]any); p == nil || p["percent"].(float64) != 0.43 || p["device"] != "KOReader" {
		t.Fatalf("progress: %v", items[0])
	}
	_, reading := admin.do("GET", "/api/admin/users/1/reading", nil, false)
	if r, _ := reading["reading"].([]any); len(r) != 1 || reading["synced_at"].(float64) == 0 {
		t.Fatalf("a reader's reading, for parents: %v", reading)
	}
}

func TestSyncCodeGuessesAreLimited(t *testing.T) {
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.DataDir = t.TempDir() })
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, code := admin.do("GET", "/api/me/kosync", nil, false)
	good, _ := code["code"].(string)
	if !regexp.MustCompile(`^[a-z]{9,24}$`).MatchString(good) {
		t.Fatalf("a new code is plain words, got %q", good)
	}
	try := func(pass string) int {
		req, _ := http.NewRequest("PROPFIND", srv.URL+"/dav/", nil)
		req.SetBasicAuth("admin", pass)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	for i := 0; i < 20; i++ {
		if got := try("wrongcode"); got != 401 {
			t.Fatalf("wrong guess %d: %d", i, got)
		}
	}
	if got := try(good); got != 429 {
		t.Fatalf("after 20 wrong guesses even the right code waits: %d", got)
	}
}

func TestDAVStartFoldersStayTidy(t *testing.T) {
	dataDir := t.TempDir()
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.DataDir = dataDir })
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, code := admin.do("GET", "/api/me/kosync", nil, false)
	list := func(path string) int {
		req, _ := http.NewRequest("PROPFIND", srv.URL+path, nil)
		req.SetBasicAuth("admin", code["code"].(string))
		req.Header.Set("Depth", "1")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	folders := func() int {
		n := 0
		_ = filepath.WalkDir(filepath.Join(dataDir, "koreader"), func(_ string, d os.DirEntry, _ error) error {
			if d != nil && d.IsDir() {
				n++
			}
			return nil
		})
		return n
	}
	list("/dav/") // makes the person's own folder
	base := folders()
	for _, p := range []string{"/dav/dav/", "/dav/dav/dav/"} { // "dav" typed as the start folder
		if got := list(p); got != 207 {
			t.Fatalf("%s: %d", p, got)
		}
	}
	if got := folders(); got != base {
		t.Fatalf("typing dav as the start folder made folders: %d -> %d", base, got)
	}
	list("/dav/Leftover/") // a real, other name still works, and leaves an empty folder
	if got := folders(); got != base+1 {
		t.Fatalf("start folder not made: %d", got)
	}
	if _, out := admin.do("POST", "/api/me/dav/tidy", map[string]int{}, true); out["removed"] != float64(1) {
		t.Fatalf("tidy: %v", out)
	}
	if got := folders(); got != base {
		t.Fatalf("empty folder left: %d", got)
	}
}
