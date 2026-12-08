package api

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The tag is the best-matching theme the book is about: not a bigger background one, and nothing for unread books.
func TestTopTheme(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	read, _ := st.UpsertBook("A Christmas Carol", "C. D.", "", "")
	unread, _ := st.UpsertBook("Unread", "C. D.", "", "")
	st.SaveMeasure(read, 1000, 5)
	_ = st.FinishFacts(read, 10, "m", map[string]float64{"winter": 0.7, "christmas": 0.9, "family": 0.2})
	st.SaveMatch(read, map[string]float64{"winter": 0.8, "christmas": 0.8, "family": 0.95}, nil)
	books := []store.Book{{ID: read}, {ID: unread}}
	(&Server{Store: st}).addTopThemes(books)
	if got := books[0].Theme; got == nil || got.Key != "christmas" || got.Percent != 80 || got.Label != "Christmas" || books[1].Theme != nil {
		t.Fatalf("tags: %+v %+v", books[0].Theme, books[1].Theme)
	}
}
