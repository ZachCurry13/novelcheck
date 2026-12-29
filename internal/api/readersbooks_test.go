package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// asReader sends what the plugin and the apps on admin's readers do; part is the piece of a file they want ("" for all of it).
func asReader(t *testing.T, srv *httptest.Server, st *store.Store) func(method, path string, body any, part string) map[string]any {
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	_, me := login(t, srv, "admin", "adminpass1").do("GET", "/api/me/kosync", nil, false)
	return func(method, path string, body any, part string) map[string]any {
		t.Helper()
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, srv.URL+"/kosync"+path, strings.NewReader(string(raw)))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", me["code"].(string))
		if part != "" {
			req.Header.Set("Range", part)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		if res.StatusCode != 200 && res.StatusCode != 202 && res.StatusCode != 206 && !strings.Contains(path, "/plugin/book/") {
			t.Fatalf("%s %s: %d %v", method, path, res.StatusCode, out)
		}
		return out
	}
}

// One Kindle with KOReader's plugin and the Kindle app, and an Xteink beside it: each is told the newest place in a book and
// whether that is its own, and which books it has.
func TestWhatAReaderIsTold(t *testing.T) {
	lib := t.TempDir()
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.CalibreDir = lib })
	ask := asReader(t, srv, st)
	send := func(method, path string, body any) map[string]any {
		t.Helper()
		return ask(method, path, body, "")
	}
	u, _ := st.UserByName("admin")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	ids := map[string]int64{}
	for _, title := range []string{"The Iron Quay", "Winter at Fallow House", "Low Water", "The Quiet Harbor", "Night Ferry"} {
		file := filepath.Join(lib, title+".epub")
		_ = os.WriteFile(file, []byte(title), 0o644)
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_ = st.AddCopy(cal, id, file, "epub", title)
		_ = st.Enqueue(u.ID, id)
		ids[title] = id
	}
	const plugin, app, xteink = "Sam Paperwhite", "Sam Paperwhite (Amazon reader)", "Sam's Xteink"
	today, now := time.Now().Format("2006-01-02"), time.Now().Unix()
	quay, winter, water, quiet, ferry := "The Iron Quay", "Winter at Fallow House", "Low Water", "The Quiet Harbor", "Night Ferry"
	book := func(title, format string, more map[string]any) map[string]any {
		b := map[string]any{"filename": title + "." + format, "title": title, "author": "Mara Ellison", "format": format, "size": 1}
		for k, v := range more {
			b[k] = v
		}
		return b
	}
	for _, sign := range []string{"KindlePaperWhite5", "", strings.Repeat("x", 61)} { // an older plugin doesn't say it, and no name is that long
		send("POST", "/plugin/device", map[string]any{"device": plugin, "plugin_version": "1.83.0", "signs_as": sign,
			"books": []any{book(quay, "epub", map[string]any{"md5": "aa11", "percent": 0.4}), book(quay, "epub", map[string]any{"filename": "an older copy.epub"})}})
	}
	send("POST", "/plugin/device", map[string]any{"device": app, "plugin_version": "app 1.36.0", "books": []any{
		book(water, "azw3", map[string]any{"percent": 0.3, "opened_at": now - 7200, "md5": "bb22"}), book(quiet, "cloud", nil)}})
	send("POST", "/plugin/device", map[string]any{"device": xteink, "plugin_version": "xteink 1.3.0", "books": []any{
		book(winter, "epub", map[string]any{"percent": 0.12, "opened_on": today, "md5": "cc33"})}})
	send("PUT", "/syncs/progress", map[string]any{"document": "aa11", "progress": "/body/DocFragment[3]/body/p[1]/text().0", "percentage": 0.46,
		"device": "KindlePaperWhite5", "device_id": "K1"})
	if own := send("GET", "/syncs/progress/aa11", nil); own["device"] != "KindlePaperWhite5" { // KOReader knows its own places by that name
		t.Errorf("KOReader's own sync: %v", own)
	}
	_, _ = st.DB.Exec(`INSERT INTO hardcover_books (user_id, title, book_id, status, percent, updated_at) VALUES (?, 'x', ?, 2, 0.9, ?)`, u.ID, ids[ferry], now+60)

	told := func(device string) map[string]string {
		t.Helper()
		out := map[string]string{}
		for _, b := range send("GET", "/plugin/up-next?after=1&device="+url.QueryEscape(device), nil)["books"].([]any) {
			b := b.(map[string]any)
			line := ""
			if p, ok := b["there"].(map[string]any); ok {
				line = fmt.Sprintf("%v%% on %v, here: %v", p["percent"], p["device"], p["here"] == true)
			}
			if b["on_device"] == true {
				line += " [has it]"
			}
			out[b["title"].(string)] = line
		}
		return out
	}
	onXteink := "12% on Sam's Xteink, here: false"
	for device, want := range map[string]map[string]string{
		plugin:       {quay: "46% on Sam Paperwhite, here: true [has it]", winter: onXteink, water: "30% on Kindle, here: true"},
		app:          {quay: "46% on Sam Paperwhite, here: true [has it]", winter: onXteink, water: "30% on Kindle, here: true [has it]"},
		xteink:       {quay: "46% on Sam Paperwhite, here: false", winter: " [has it]", water: "30% on Kindle, here: false"},
		"A new one":  {quay: "46% on Sam Paperwhite, here: false", winter: "", water: "30% on Kindle, here: false"},
		"Kindle app": {quiet: "", ferry: ""},
	} {
		got := told(device)
		for title, line := range want {
			if got[title] != line {
				t.Errorf("%s about %s: got %q, want %q", device, title, got[title], line)
			}
		}
		if got[quiet] != "" || got[ferry] != "" { // one is only in the Amazon account
			t.Errorf("%s: %q and %q are on no reader", device, got[quiet], got[ferry])
		}
	}
	info := send("GET", "/plugin/info/"+itoa(ids[quay])+"?device="+url.QueryEscape(app), nil)
	if there, _ := info["there"].(map[string]any); info["on_device"] != true || info["filename"] != quay+".epub" || there["here"] != true || there["at"].(float64) < float64(now) {
		t.Errorf("a book's page: %v", info)
	}
	// Its series, with a book between that the library doesn't have: that comes next, and can be asked for once.
	_, _ = st.DB.Exec(`UPDATE books SET series = 'Tidewater', series_index = 2 WHERE id = ?`, ids[quay])
	_, _ = st.DB.Exec(`UPDATE books SET series = 'Tidewater', series_index = 3 WHERE id = ?`, ids[water])
	_, _ = st.DB.Exec(`UPDATE queue_items SET status = 'reading' WHERE book_id = ?`, ids[quay])
	looked, _ := st.EnsureCatalog(store.LookedUpCatalog, "custom")
	between, _ := st.UpsertBook("The Breakwater", "Mara Ellison", "", "")
	_ = st.AddCopy(looked, between, "", "", "")
	_, _ = st.DB.Exec(`UPDATE books SET series = 'Tidewater', series_index = 2.5 WHERE id = ?`, between)
	// None of these is this person's open request for it: somebody else's, one for the audiobook, and one that was declined.
	res, err := st.DB.Exec(`INSERT INTO users (username, password_hash, role) VALUES ('sam', 'x', 'editor')`)
	if err != nil {
		t.Fatal(err)
	}
	sam, _ := res.LastInsertId()
	_, err = st.DB.Exec(`INSERT INTO wishlist (book_id, user_id, format, status) VALUES (?, ?, 'ebook', 'wanted'), (?, ?, 'audio', 'wanted'), (?, ?, 'ebook', 'declined')`,
		between, sam, between, u.ID, between, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	series := func() (out []string) {
		t.Helper()
		answer := send("GET", "/plugin/series/"+itoa(ids[quay])+"?device="+url.QueryEscape(app), nil)
		for _, b := range answer["books"].([]any) {
			b := b.(map[string]any)
			there, _ := b["there"].(map[string]any)
			out = append(out, fmt.Sprint(b["title"], " ", there["percent"], " missing: ", b["missing"] != nil, " asked: ", b["asked"] == true, " next: ", b["id"] == answer["next"]))
		}
		for _, b := range send("GET", "/plugin/up-next?after=1&device="+url.QueryEscape(app), nil)["books"].([]any) {
			if after, ok := b.(map[string]any)["after"].(map[string]any); ok {
				out = append(out, fmt.Sprint("then ", after["title"], " asked: ", after["asked"] == true))
			}
		}
		return out
	}
	for _, asked := range []bool{false, true} {
		want := []string{"The Iron Quay 46 missing: false asked: false next: false", fmt.Sprint("The Breakwater <nil> missing: true asked: ", asked, " next: true"),
			"Low Water <nil> missing: false asked: false next: false", fmt.Sprint("then The Breakwater asked: ", asked)}
		if got := series(); !slices.Equal(got, want) {
			t.Errorf("the series:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
		if !asked {
			send("POST", "/plugin/wish", map[string]any{"book_id": between, "format": "ebook"})
		}
	}

	// A second Kindle of that model: whose place it is can't be told from the name alone.
	send("POST", "/plugin/device", map[string]any{"device": "Second Kindle", "plugin_version": "1.83.0", "signs_as": "KindlePaperWhite5", "books": []any{}})
	if got := told(plugin)[quay]; got != "46% on KindlePaperWhite5, here: false [has it]" {
		t.Errorf("two of the same model: %q", got)
	}
}

// A book that someone downloads to a reader goes on their Nightstand, unless they have read it.
func TestDownloadGoesOnTheNightstand(t *testing.T) {
	lib := t.TempDir()
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.CalibreDir = lib })
	ask := asReader(t, srv, st)
	u, _ := st.UserByName("admin")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	const plugin, app = "/plugin/book/%d/x.epub", "/plugin/kindle/%d"
	for i, c := range []struct {
		about, before string
		read          float64
		get, part     string
		want          string
	}{
		{"a new one", "", 0, plugin, "", "queued"},
		{"to the Kindle's library", "", 0, app, "", "queued"},
		{"the Kindle app asks first", "", 0, app + "?check=1", "", ""},
		{"begun elsewhere", "", 0.12, plugin, "", "reading"},
		{"read to the end elsewhere", "", 1, plugin, "", ""},
		{"taken off the Nightstand before", "hidden queued", 0, plugin, "", "queued"},
		{"finished, then taken off", "hidden finished", 0, plugin, "", "hidden"},
		{"finished", "finished", 0, plugin, "", "finished"},
		{"being read", "reading", 0.5, plugin, "", "reading"},
		{"brought back by a restore", "", 0, plugin + "?restore=1", "", ""},
		{"the first part of the file", "", 0, plugin, "bytes=0-3", "queued"},
		{"a later part", "", 0, plugin, "bytes=4-7", ""},
		{"the file is gone", "", 0, plugin, "", ""},
		{"no Nightstand here", "off", 0, plugin, "", ""},
	} {
		title := fmt.Sprintf("Book %d", i)
		for _, format := range []string{"epub", "azw3"} {
			if c.about != "the file is gone" {
				_ = os.WriteFile(filepath.Join(lib, title+"."+format), []byte("some words"), 0o644)
			}
		}
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_ = st.AddCopy(cal, id, filepath.Join(lib, title+".epub"), "epub", title)
		if c.read > 0 {
			_, _ = st.DB.Exec(`INSERT INTO hardcover_books (user_id, title, book_id, status, percent, updated_at) VALUES (?, ?, ?, 2, ?, 1)`, u.ID, title, id, c.read)
		}
		if c.before == "off" {
			_ = st.SetSetting(store.KeyModuleQueue, "false")
		} else if c.before != "" {
			status, hidden := strings.CutPrefix(c.before, "hidden ")
			_, _ = st.DB.Exec(`INSERT INTO queue_items (user_id, book_id, position, status, hidden) VALUES (?, ?, 0, ?, ?)`, u.ID, id, status, hidden)
		}
		ask("GET", fmt.Sprintf(c.get, id), nil, c.part)
		var got string
		_ = st.DB.Get(&got, `SELECT IIF(hidden, 'hidden', status) FROM queue_items WHERE user_id = ? AND book_id = ?`, u.ID, id)
		if got != c.want {
			t.Errorf("%s: %q on the Nightstand, want %q", c.about, got, c.want)
		}
	}
}
