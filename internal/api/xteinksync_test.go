package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/kosync"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// An Xteink's own sync with every extra switched on: its place, reading time, highlights and bookmarks go both ways, at
// <address>/kosync and at the plain address, with the sync code typed as it is.
func TestReaderSyncExtras(t *testing.T) {
	lib := t.TempDir()
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.CalibreDir = lib })
	admin := login(t, srv, "admin", "adminpass1")
	_, me := admin.do("GET", "/api/me/kosync", nil, false)
	code := me["code"].(string)
	file := filepath.Join(lib, "The Quiet Harbor.epub")
	_ = os.WriteFile(file, bytes.Repeat([]byte("a chapter of a book. "), 3000), 0o644)
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	id, _ := st.UpsertBook("The Quiet Harbor", "Mara Ellison", "", "")
	_ = st.AddCopy(cal, id, file, "epub", "1")
	u, _ := st.UserByName("admin")
	_ = st.Enqueue(u.ID, id)
	doc, _ := kosync.PartialMD5(file)

	call := func(method, path string, body any) (int, map[string]any) {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req, _ := http.NewRequest(method, srv.URL+path, &buf)
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", code)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	type m = map[string]any
	for _, base := range []string{"/kosync", ""} { // both ways of typing the address
		if c, _ := call("GET", base+"/users/auth", nil); c != 200 {
			t.Fatalf("sign-in at %q: %d", base, c)
		}
		if c, out := call("GET", base+"/api/v1/something/new", nil); c != 404 || out["code"] == nil {
			t.Fatalf("a request NovelCheck doesn't know, at %q: %d %v", base, c, out)
		}
	}

	// the place, read an hour ago and synced now
	at := time.Now().Add(-time.Hour).Unix()
	if c, out := call("PUT", "/kosync/api/v1/progress", m{"document": doc, "progress": "/body/DocFragment[3]", "percentage": 0.4, "device": "X4 Pro", "timestamp": at,
		"position": m{"pctQ": 400000, "spine": 2}}); c != 200 || out["timestamp"] != float64(at) {
		t.Fatalf("place: %d %v", c, out)
	}
	if _, out := call("GET", "/syncs/progress/"+doc, nil); out["percentage"] != 0.4 || out["progress"] != "/body/DocFragment[3]" {
		t.Fatalf("the place, at the plain address: %v", out)
	}
	if c, out := call("PUT", "/api/v1/progress/batch", m{"items": []m{{"document": doc, "progress": "/body/DocFragment[4]", "percentage": 0.5}}}); c != 200 || out["accepted"] != 1.0 {
		t.Fatalf("several places: %d %v", c, out)
	}

	// reading time: the day's total, sent twice, and a timed sitting that is part of it
	today := time.Now().Format("2006-01-02")
	days := m{"device_id": "r1", "items": []m{{"document": doc, "seconds": 1200, "daily": []m{{"date": today, "seconds": 1200}}}}}
	for range 2 {
		if c, out := call("PUT", "/kosync/api/v1/stats/counters/books", days); c != 200 || out["accepted_daily"] != 1.0 || out["counter_ids"] != 1.0 {
			t.Fatalf("days: %d %v", c, out)
		}
	}
	_, offset := time.Now().Zone()
	start := time.Now().Add(-10 * time.Minute)
	if start.Format("2006-01-02") != today {
		start = time.Now().Add(-time.Minute)
	}
	sit := m{"session_id": "s1", "document": doc, "started_at": start.Unix(), "ended_at": start.Unix() + 50, "seconds": 50, "utc_offset_minutes": offset / 60}
	broken := m{"session_id": "s2", "document": doc, "started_at": 0, "ended_at": 5, "seconds": 9}
	if c, out := call("PUT", "/kosync/api/v1/stats/sessions", m{"device_id": "r1", "items": []m{sit, broken}}); c != 200 || len(out["accepted_session_ids"].([]any)) != 2 || len(out["refused"].([]any)) != 1 {
		t.Fatalf("sittings: %d %v", c, out)
	}
	if c, out := call("POST", "/kosync/plugin/reading-days", m{"device": "Xteink", "days": []m{ // the same day again, from the app
		{"title": "The Quiet Harbor", "author": "Mara Ellison", "date": today, "seconds": 1200},
		{"title": "A Book From Elsewhere", "author": "Someone", "date": today, "seconds": 300}}}); c != 200 || out["saved"] != 2.0 {
		t.Fatalf("days from the app: %d %v", c, out)
	}
	var secs int64
	for _, n := range st.ReadingByDay(u.ID, time.Now().AddDate(0, 0, -3), time.Local) {
		secs += n
	}
	if secs != 1500 {
		t.Fatalf("minutes counted once: %d", secs)
	}

	// highlights go to the book's page and come back whole; one deleted on the reader stays in NovelCheck
	clip := m{"id": "c0ffee0011223344", "spine": 7, "start_page": 12, "end_page": 13, "pages": 40, "chapter": "Chapter 8", "text": "The harbor was quiet.", "created_at": at, "start_offset": 5, "end_offset": 26}
	if c, out := call("PUT", "/kosync/api/v1/clippings/"+doc, m{"items": []m{clip}}); c != 200 || out["accepted"] != 1.0 {
		t.Fatalf("highlight: %d %v", c, out)
	}
	if h := st.Highlights(u.ID, id); len(h) != 1 || h[0].Text != "The harbor was quiet." || h[0].Chapter != "Chapter 8" {
		t.Fatalf("on the book's page: %+v", h)
	}
	_, out := call("GET", "/kosync/api/v1/clippings/"+doc+"?cursor=0&limit=1&format=reader", nil)
	items := out["items"].([]any)
	one := items[0].(m)
	if _, note := one["note"]; note || out["sync_version"] != 2.0 || out["more"] != false || one["spine"] != 7.0 || one["words"] != 0.0 || one["deleted"] != 0.0 || one["id"] != "c0ffee0011223344" {
		t.Fatalf("highlight back: %v", out)
	}
	call("PUT", "/kosync/api/v1/clippings/"+doc, m{"items": []m{{"id": "c0ffee0011223344", "deleted": 1}}})
	if _, out = call("GET", "/kosync/api/v1/clippings/"+doc+"?cursor=1", nil); out["items"].([]any)[0].(m)["deleted"] != 1.0 || len(st.Highlights(u.ID, id)) != 1 {
		t.Fatalf("deleted on the reader: %v", out)
	}
	if c, _ := call("PUT", "/kosync/api/v1/clippings/"+doc, m{"items": []m{{"id": "x"}}}); c != 403 {
		t.Fatalf("a highlight without words: %d", c)
	}
	mark := m{"id": "9f86d081884c7d65", "xpath": "/body/DocFragment[3]/body/p[12]/text().0", "percentage": 0.35, "summary": "It was", "si": 3}
	call("PUT", "/kosync/api/v1/bookmarks/"+doc, m{"items": []m{mark}})
	if _, out = call("GET", "/kosync/api/v1/bookmarks/"+doc+"?since=0", nil); out["items"].([]any)[0].(m)["name"] != "" || out["items"].([]any)[0].(m)["si"] != 3.0 {
		t.Fatalf("bookmark: %v", out)
	}

	// a title teaches NovelCheck a file it never sent
	call("PUT", "/kosync/api/v1/documents", m{"items": []m{{"document": "aaaabbbbccccddddeeeeffff00001111", "title": "The Quiet Harbor", "authors": "Mara Ellison"}}})
	if st.DocBook("aaaabbbbccccddddeeeeffff00001111") != id {
		t.Fatal("the file's title was not used")
	}
	code = "wrong"
	if c, out := call("GET", "/api/v1/progress/"+doc, nil); c != 401 || out["code"] != 2001.0 {
		t.Fatalf("a wrong code: %d %v", c, out)
	}
}
