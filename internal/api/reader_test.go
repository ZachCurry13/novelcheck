package api_test

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// The reader saves your place in a book and gets it back, with where KOReader's progress sync last put you;
// a bad place is refused, and the reader page gets its own security rules (book styles yes, scripts no).
func TestReaderPosition(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	id, err := st.UpsertBook("Reader Book", "A. Writer", "", "")
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/books/" + itoa(id) + "/position"
	if res, _ := admin.do("PUT", path, map[string]any{"cfi": "not a cfi", "fraction": 0.2}, true); res.StatusCode != 400 {
		t.Fatalf("a bad place is refused: %d", res.StatusCode)
	}
	if res, _ := admin.do("PUT", path, map[string]any{"cfi": "epubcfi(/6/4!/4/2/1:0)", "fraction": 0.25}, true); res.StatusCode != 200 {
		t.Fatalf("save: %d", res.StatusCode)
	}
	for at, stays := range map[string]bool{time.Now().Add(-time.Hour).Format(time.RFC3339): true, time.Now().Add(48 * time.Hour).Format(time.RFC3339): false} {
		admin.do("PUT", path, map[string]any{"cfi": "epubcfi(/6/2!/4/2/1:0)", "fraction": 0.1, "at": at}, true)
		p, _ := st.ReaderPositionOf(1, id)
		if (p.Fraction == 0.25) != stays || p.UpdatedAt > time.Now().Unix() {
			t.Errorf("read offline at %s: %+v", at, p)
		}
		admin.do("PUT", path, map[string]any{"cfi": "epubcfi(/6/4!/4/2/1:0)", "fraction": 0.25}, true)
	}
	st.SetDocBook("doc-1", id)
	if err := st.SaveKosync(1, store.KosyncProgress{Document: "doc-1", Progress: "/body", Percentage: 0.6, Device: "Kindle", Timestamp: time.Now().Unix()}); err != nil {
		t.Fatal(err)
	}
	_, out := admin.do("GET", path, nil, false)
	here, _ := out["here"].(map[string]any)
	ko, _ := out["koreader"].(map[string]any)
	if here == nil || here["cfi"] != "epubcfi(/6/4!/4/2/1:0)" || here["fraction"] != 0.25 || ko == nil || ko["fraction"] != 0.6 || ko["device"] != "Kindle" {
		t.Fatalf("your place and KOReader's: %v", out)
	}
	res, _ := admin.do("GET", "/reader.html", nil, false)
	if csp := res.Header.Get("Content-Security-Policy"); res.StatusCode != 200 || !contains(csp, "frame-src 'self' blob:") || !contains(csp, "script-src 'self';") {
		t.Fatalf("reader page rules: %d %q", res.StatusCode, csp)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// When progress sync knows no file like this one (the Kindle has another copy), the place from KOReader's
// reading statistics is given instead, so the reader opens there and not at the start.
func TestReaderPlaceFromReadingStatistics(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	id, _ := st.UpsertBook("Stats Book", "A. Writer", "", "")
	st.DB.MustExec(`INSERT INTO koreader_books (user_id, title, authors, md5, book_id, percent, last_open) VALUES (1, 'Stats Book', 'A. Writer', 'abc', ?, 0.43, ?)`, id, time.Now().Unix())
	_, out := admin.do("GET", "/api/books/"+itoa(id)+"/position", nil, false)
	ko, _ := out["koreader"].(map[string]any)
	if ko == nil || ko["fraction"] != 0.43 {
		t.Fatalf("the e-reader's place from its statistics: %v", out)
	}
}

// Bookmarks: added, listed from the start of the book, taken away; a bad place is refused.
func TestReaderBookmarks(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	id, _ := st.UpsertBook("Marked Book", "A. Writer", "", "")
	path := "/api/books/" + itoa(id) + "/bookmarks"
	if res, _ := admin.do("POST", path, map[string]any{"cfi": "nope", "fraction": 0.1}, true); res.StatusCode != 400 {
		t.Fatalf("bad place: %d", res.StatusCode)
	}
	admin.do("POST", path, map[string]any{"cfi": "epubcfi(/6/8!/4/2)", "fraction": 0.6, "label": "Chapter 9"}, true)
	admin.do("POST", path, map[string]any{"cfi": "epubcfi(/6/4!/4/2)", "fraction": 0.2, "label": "Chapter 2"}, true)
	_, out := admin.do("GET", path, nil, false)
	list := out["bookmarks"].([]any)
	if len(list) != 2 || list[0].(map[string]any)["label"] != "Chapter 2" {
		t.Fatalf("listed in book order: %v", list)
	}
	_, out = admin.do("DELETE", path, map[string]any{"cfi": "epubcfi(/6/4!/4/2)"}, true)
	if len(out["bookmarks"].([]any)) != 1 {
		t.Fatalf("taken away: %v", out)
	}
}
