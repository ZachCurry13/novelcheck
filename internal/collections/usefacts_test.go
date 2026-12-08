package collections

import (
	"fmt"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A read book whose Christmas is a passing page is left out of a Christmas shelf, one that is really about it joins
// even if its description never says so, and an unread book stays for the AI to judge.
func TestWithFacts(t *testing.T) {
	conn, err := db.OpenDSN(fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=foreign_keys(1)", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	st := store.New(conn)
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	add := func(title string) int64 {
		id, _ := st.UpsertBook(title, "A", "", "")
		_ = st.AddCopy(cal, id, "/c/"+title, "epub", title)
		return id
	}
	passing, quiet, unread := add("One Christmas Page"), add("Snowed In"), add("Christmas in the Title")
	_ = st.FinishFacts(passing, 30, "m", map[string]float64{"christmas": 0.03})
	_ = st.FinishFacts(quiet, 30, "m", map[string]float64{"christmas": 0.7})
	first, _ := st.BookByID(passing, nil)
	third, _ := st.BookByID(unread, nil)
	got := withFacts(st, "cozy Christmas books", []store.Book{*first, *third}, nil, 10)
	if len(got) != 2 || got[0].ID != quiet || got[1].ID != unread {
		t.Fatalf("got %d: %+v", len(got), got)
	}
	for _, c := range []struct {
		theme  string
		shares map[string]float64
		want   bool
	}{
		{"Christmas books", map[string]float64{"christmas": 0.2}, false}, // some of it is not enough
		{"Christmas in a small town", map[string]float64{"small_town": 0.9}, false},
		{"Christmas in a small town", map[string]float64{"small_town": 0.9, "christmas": 0.4}, true},
		{"winter or Christmas reads", map[string]float64{"winter": 0.5}, true},
		{"winter or Christmas reads", map[string]float64{"winter": 0.1}, false},
	} {
		if got := fits(c.shares, c.theme, facts.Match(c.theme)); got != c.want {
			t.Fatalf("%s %v: %v", c.theme, c.shares, got)
		}
	}
	if note := factsNote(st, quiet); note != " | share of the book, from reading it: Christmas 70%" {
		t.Fatalf("note %q", note)
	}
}
