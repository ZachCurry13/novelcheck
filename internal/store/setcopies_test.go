package store_test

import (
	"slices"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// The books of a split set are shown where the set is: also in a Library that opens on one library or one format. One with a file
// of its own is only where that file is.
func TestSplitBooksAreWhereTheirSetIs(t *testing.T) {
	st, cal, add := setStore(t)
	box := add("1", "Tidewater: Books 1-2", "Mara Ellison")
	split(t, st, box, store.BoxEntry{Title: "The Iron Quay", Number: 1}, store.BoxEntry{Title: "The Far Shore", Number: 2})
	kindle, _ := st.EnsureCatalog("A Kindle", "drive")
	far := st.MatchBook("The Far Shore", "Mara Ellison")
	if err := st.AddCopy(kindle, far, "drive:far", "mobi", "9"); err != nil {
		t.Fatal(err)
	}
	list := func(f store.BookFilter) (out []string) {
		f.Sort = "title"
		books, _, err := st.ListBooks(f, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range books {
			out = append(out, b.Title+": "+b.Formats+" in "+b.Catalogs)
		}
		return out
	}
	quay, shore := "The Iron Quay: EPUB in "+store.CalibreCatalogName, "The Far Shore: MOBI in A Kindle"
	for _, c := range []struct {
		name string
		f    store.BookFilter
		want []string
	}{
		{"all", store.BookFilter{}, []string{shore, quay}},
		{"Calibre", store.BookFilter{CatalogID: cal}, []string{quay}},
		{"Calibre and the Kindle", store.BookFilter{Catalogs: []int64{cal, kindle}}, []string{shore, quay}},
		{"EPUB", store.BookFilter{Format: "epub"}, []string{quay}},
		{"e-books", store.BookFilter{Medium: "digital"}, []string{shore, quay}},
		{"no file", store.BookFilter{Format: "none"}, nil},
	} {
		if got := list(c.f); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// a set that only stands on a list has no file: its books say so too
	wish, _ := st.EnsureCatalog("A list", "custom")
	low, err := st.UpsertBook("Low Water: Books 1-2", "Mara Ellison", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddCopy(wish, low, "list:low", "list", ""); err != nil {
		t.Fatal(err)
	}
	split(t, st, low, store.BoxEntry{Title: "The Tide Gate", Number: 1}, store.BoxEntry{Title: "Slack Water", Number: 2})
	if got := list(store.BookFilter{Query: "Slack Water"}); !slices.Equal(got, []string{"Slack Water:  in "}) {
		t.Errorf("a set without a file: %q", got)
	}
	// what is offered for removal from Calibre is only what has an entry there
	if got, err := st.CalibreMatches(store.BookFilter{CatalogID: cal}); err != nil || len(got) != 0 {
		t.Errorf("a split book has no entry of its own to remove: %+v %v", got, err)
	}
}
