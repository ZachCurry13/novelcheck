package api

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A Christmas collection lists the book that is all Christmas first, then the one only set then; unread books get no number.
func TestCollectionMatchOrder(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	book := func(title string, match float64, set []string) int64 {
		id, _ := st.UpsertBook(title, "A. Writer", "", "")
		_ = st.AddCopy(cal, id, title, "epub", title)
		if match >= 0 {
			st.SaveMeasure(id, 1000, 5)
			_ = st.FinishFacts(id, 10, "m", map[string]float64{"christmas": 0.5})
			st.SaveMatch(id, map[string]float64{"christmas": match}, set)
		}
		return id
	}
	a, hard, rudolph := book("A Unread", -1, nil), book("Die Hard", 0.2, []string{"christmas"}), book("Rudolph", 1, []string{"christmas"})
	books, _, err := st.ListBooks(store.BookFilter{MatchThemes: []string{"christmas"}}, nil)
	if err != nil || len(books) != 3 || books[0].ID != rudolph || books[1].ID != hard || books[2].ID != a {
		t.Fatalf("order: %v %+v", err, books)
	}
	(&Server{Store: st}).addMatches(books, []string{"christmas"}, false)
	if books[0].Match == nil || *books[0].Match != 100 || books[0].SetNote != "" || *books[1].Match != 20 || books[1].SetNote != "Set at Christmas" || books[2].Match != nil {
		t.Fatalf("matches: %+v", books)
	}
}
