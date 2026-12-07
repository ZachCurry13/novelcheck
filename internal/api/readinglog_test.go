package api_test

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// The reading log: a sitting in NovelCheck's reader is measured; reading on a device that only syncs its place is
// estimated from the pace measured in that book; nonsense sessions are refused.
func TestReadingLog(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	u, _ := st.UserByName("admin")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	book, _ := st.UpsertBook("Golden Son", "Pierce Brown", "", "")
	_ = st.AddCopy(cal, book, "/c/golden.epub", "epub", "8")
	day := time.Now().Add(-3 * time.Hour).Unix()

	// 30 minutes in the reader for 10% of the book: 180 s a percent.
	res0, _ := admin.do("POST", "/api/me/reading-sessions", map[string]any{"sid": "s1", "book_id": book, "started_at": day,
		"ended_at": day + 1800, "seconds": 1800, "pages": 40, "from_pct": 0.30, "to_pct": 0.40}, true)
	if res0.StatusCode != http.StatusNoContent {
		t.Fatalf("save a reader session: %d", res0.StatusCode)
	}
	if res1, _ := admin.do("POST", "/api/me/reading-sessions", map[string]any{"sid": "s2", "book_id": book, "started_at": day,
		"ended_at": day + 60, "seconds": 9000, "pages": 1, "from_pct": 0.3, "to_pct": 0.31}, true); res1.StatusCode != http.StatusBadRequest {
		t.Fatalf("more reading time than time passed is refused: %d", res1.StatusCode)
	}
	// Later the Xteink syncs 0.40, then 0.46 seventeen minutes after.
	st.AddReadingMark(u.ID, store.ReadingMark{BookID: book, Device: "Xteink", Pct: 0.40, At: day + 5000})
	st.AddReadingMark(u.ID, store.ReadingMark{BookID: book, Device: "Xteink", Pct: 0.46, At: day + 6020})

	_, log := admin.do("GET", "/api/me/reading-log?from="+itoa(day-60)+"&to="+itoa(day+86400), nil, false)
	list, _ := log["sessions"].([]any)
	if len(list) != 2 {
		t.Fatalf("one measured and one estimated sitting: %+v", log)
	}
	app, est := list[0].(map[string]any), list[1].(map[string]any)
	if app["source"] != "app" || app["estimated"] != false || app["title"] != "Golden Son" || app["seconds"].(float64) != 1800 {
		t.Fatalf("measured: %+v", app)
	}
	if est["source"] != "sync" || est["estimated"] != true || est["device"] != "Xteink" || est["seconds"].(float64) != 1020 {
		t.Fatalf("estimated: 6%% at 180 s a percent is 18 min, but only 17 passed, so 17: %+v", est)
	}

	// A progress sync is remembered as a place.
	_, c := admin.do("GET", "/api/me/kosync", nil, false)
	st.SetDocBook("doc1", book)
	req, _ := http.NewRequest("PUT", srv.URL+"/kosync/syncs/progress", bytes.NewBufferString(`{"document":"doc1","progress":"x","percentage":0.5,"device":"Xteink","device_id":"x"}`))
	req.Header.Set("x-auth-user", "admin")
	req.Header.Set("x-auth-key", md5hex(c["code"].(string)))
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	var n int
	_ = st.DB.Get(&n, `SELECT COUNT(*) FROM reading_marks WHERE user_id = ? AND pct = 0.5`, u.ID)
	if n != 1 {
		t.Fatalf("the synced place is kept: %d", n)
	}
}
