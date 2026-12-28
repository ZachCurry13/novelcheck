package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A novella that ends with chapters of the next book is finished where its story is, on the day it was last read, on every page.
func TestFinishedWhereTheStoryEnds(t *testing.T) {
	lib := t.TempDir()
	var server *api.Server
	srv, st := setupWith(t, func(s *api.Server) {
		s.Cfg.CalibreDir = lib
		s.Deep = deepread.New(s.Store, lib)
		server = s
	})
	admin := login(t, srv, "admin", "adminpass1")
	_, me := admin.do("GET", "/api/me/kosync", nil, false)
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	add := func(title string) (int64, string) {
		file := filepath.Join(lib, title+".epub")
		doc := chaptersWith(t, file, title, "p", func(i int) string {
			if i == 8 { // the last fifth of the file
				return "<h2>An Excerpt from The Next Harbor</h2>"
			}
			return ""
		})
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_ = st.AddCopy(cal, id, file, "epub", title)
		st.MarkFingerprint(store.SyncFile{BookID: id, Path: file}, doc)
		_ = st.Enqueue(1, id)
		_, _ = st.DB.Exec(`UPDATE queue_items SET updated_at = datetime('now', '-9 days') WHERE book_id = ?`, id)
		return id, doc
	}
	send := func(method, path string, body any) map[string]any {
		t.Helper()
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, srv.URL+"/kosync"+path, strings.NewReader(string(raw)))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", me["code"].(string))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		if res.StatusCode != 200 {
			t.Fatalf("%s %s: %d %v", method, path, res.StatusCode, out)
		}
		return out
	}
	place := func(doc string, pct float64) {
		send("PUT", "/syncs/progress", map[string]any{"document": doc, "progress": "/body/DocFragment[8]/body/p[1]/text().0", "percentage": pct, "device": "Kindle", "device_id": "k"})
	}
	status := func(id int64) string {
		queue, _ := st.ListQueue(1, true)
		for _, q := range queue {
			if q.BookID == id {
				return q.Status
			}
		}
		return ""
	}

	glass, doc := add("The Glass Harbor")
	place(doc, 0.77)
	if s := status(glass); s != "reading" {
		t.Fatalf("nobody looked into the file yet: %q", s)
	}
	server.FindStoryEnds(context.Background())
	if s := status(glass); s != "finished" {
		t.Fatalf("the story ends at 80 percent: %q", s)
	}
	quiet, doc := add("The Quiet Harbor")
	place(doc, 0.6)
	server.FindStoryEnds(context.Background())
	if s := status(quiet); s != "reading" {
		t.Fatalf("at 60 percent: %q", s)
	}
	place(doc, 0.78)
	if s := status(quiet); s != "finished" {
		t.Fatalf("the end is known by now: %q", s)
	}

	// read on a Kindle weeks ago, noticed today: the day it was read counts, in Reading stats too
	old, _ := add("The Sand Clock")
	then := time.Now().AddDate(0, 0, -40).Truncate(time.Hour).Unix()
	_, _ = st.SaveKOReaderBooks(1, []store.KOReaderBook{{Title: "The Sand Clock", Authors: "Mara Ellison", MD5: "m", Pages: 200, Percent: 0.77, ReadSeconds: 1500, LastOpen: then}})
	_ = st.SaveReadingHours(1, []store.ReadingHour{{Title: "The Sand Clock", Authors: "Mara Ellison", MD5: "m", Hour: then, Seconds: 1500, Pages: 20}})
	_ = st.ReplaceKOReaderSessions(1, []store.ReadingSession{{SID: "a", BookID: &old, StartedAt: then, EndedAt: then + 1500, Seconds: 1500, ToPct: 0.77}, {SID: "b", Title: "Another", StartedAt: time.Now().Unix(), EndedAt: time.Now().Unix() + 60, Seconds: 60}})
	send("POST", "/plugin/finish", map[string]any{"title": "The Sand Clock", "author": "Mara Ellison", "stars": 5, "device": "Xteink", "day": time.Now().Format("2006-01-02")})
	day := time.Unix(then+1500, 0).Format("2006-01-02")
	if _, b := admin.do("GET", "/api/books/"+itoa(old), nil, false); b["finished_on"] != day || b["read"] != true || b["last_read"] != day {
		t.Fatalf("finished on the last day it was read, %s: %v %v %v", day, b["finished_on"], b["read"], b["last_read"])
	}
	_, stats := admin.do("GET", "/api/me/reading-stats", nil, false)
	if b := stats["books"].([]any)[0].(map[string]any); b["title"] != "The Sand Clock" || b["percent"] != 1.0 || b["done_on"] != day {
		t.Fatalf("Reading stats: %v", b)
	}
	if res, _ := admin.do("PUT", "/api/books/"+itoa(old)+"/finished", map[string]string{"day": ""}, true); res.StatusCode != 200 {
		t.Fatalf("not read: %d", res.StatusCode)
	}
	_, stats = admin.do("GET", "/api/me/reading-stats", nil, false)
	if b := stats["books"].([]any)[0].(map[string]any); b["percent"] != 0.77 || b["done_on"] != nil || st.HasRead(1, old) {
		t.Fatalf("they say they haven't: %v", b)
	}
}

// NovelCheck tells Hardcover the day a book was finished, puts right a later day it sent itself, and takes back a "read" the
// person says is wrong. A day given at Hardcover stays.
func TestHardcoverGetsTheRealDay(t *testing.T) {
	var sent []string
	shelf := ""
	hc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Query string }
		_ = json.NewDecoder(r.Body).Decode(&q)
		answer := `{"data": {"me": [{"id": 7, "username": "reader7"}]}}`
		switch {
		case strings.HasPrefix(q.Query, "mutation"):
			sent = append(sent, q.Query)
			answer = `{"data": {"x": {"__typename": "ok"}}}`
		case strings.Contains(q.Query, "editions("):
			answer = `{"data": {"editions": [{"id": 5, "book_id": 9, "pages": 200}]}}`
		case strings.Contains(q.Query, "user_books("):
			answer = `{"data": {"me": [{"user_books": [` + shelf + `]}]}}`
		}
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(hc.Close)
	api.SetHardcoverURL(hc.URL)
	t.Cleanup(func() { api.SetHardcoverURL("") })
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	id, _ := st.UpsertBook("The Sand Clock", "Mara Ellison", "9780000000019", "")
	_ = st.AddCopy(cal, id, "/c/s.epub", "epub", "1")
	_ = st.Enqueue(1, id)
	then, now := time.Now().AddDate(0, 0, -40), time.Now()
	day, today := then.Format("2006-01-02"), now.Format("2006-01-02")
	_ = st.ReplaceKOReaderSessions(1, []store.ReadingSession{
		{SID: "a", BookID: &id, StartedAt: then.Unix() - 1500, EndedAt: then.Unix(), Seconds: 1500, ToPct: 0.77},
		{SID: "b", Title: "Another", StartedAt: now.Unix() - 60, EndedAt: now.Unix(), Seconds: 60}})
	there := func(status int, finished string) {
		if finished != "null" {
			finished = `"` + finished + `"`
		}
		shelf = fmt.Sprintf(`{"id": 3, "status_id": %d, "updated_at": %q, "book": {"title": "The Sand Clock", "contributions": [{"author": {"name": "Mara Ellison"}}]},
			"edition": {"pages": 200, "isbn_13": "9780000000019"}, "user_book_reads": [{"id": 44, "progress_pages": 100, "finished_at": %s}]}`,
			status, now.Add(-2*time.Hour).UTC().Format(time.RFC3339), finished)
	}
	sync := func(what string, want ...string) {
		t.Helper()
		sent = nil
		if res, out := admin.do("POST", "/api/me/hardcover/sync", nil, true); res.StatusCode != 200 || out["push_error"] != nil {
			t.Fatalf("%s: %d %v", what, res.StatusCode, out)
		}
		if len(sent) != len(want) {
			t.Fatalf("%s: sent %q", what, sent)
		}
		for i, w := range want {
			if !strings.Contains(sent[i], w) {
				t.Errorf("%s: sent %q, not %q", what, sent[i], w)
			}
		}
	}
	there(2, "null")
	admin.do("PUT", "/api/me/hardcover", map[string]string{"token": "good-token"}, true)
	admin.do("PUT", "/api/me/hardcover/push", map[string]bool{"on": true}, true)

	st.FinishOnDevice(1, id, today)
	sync("noticed today, read 40 days ago", "update_user_book(id: 3, object: {status_id: 3})", `update_user_book_read(id: 44, object: {progress_pages: 200, finished_at: "`+day+`"})`)
	there(3, day)
	sync("nothing changed")

	_, _ = st.DB.Exec(`UPDATE hardcover_pushed SET day = ''`)
	there(3, today)
	sync("an older version sent the day of its sync", `finished_at: "`+day+`"`)
	sync("Hardcover keeps its day")

	there(3, day)
	admin.do("PUT", "/api/books/"+itoa(id)+"/finished", map[string]string{"day": ""}, true)
	sync("not read after all", "update_user_book(id: 3, object: {status_id: 1})", "update_user_book_read(id: 44, object: {progress_pages: 0, finished_at: null})")
	there(1, "null")
	sync("taken back")

	_, _ = st.DB.Exec(`DELETE FROM hardcover_pushed`)
	_ = st.SetFinishedOn(1, id, day)
	_, _ = st.DB.Exec(`UPDATE queue_items SET status = 'finished'`)
	there(3, today)
	sync("a day given at Hardcover")
}
