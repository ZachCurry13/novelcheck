package store_test

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func setStore(t *testing.T) (st *store.Store, cal int64, add func(ext, title, author string) int64) {
	t.Helper()
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	st = store.New(d)
	cal, _ = st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	return st, cal, func(ext, title, author string) int64 {
		id, err := st.UpsertCalibreBook(cal, store.CalibreEntry{ExtID: ext, Title: title, Authors: author})
		if err != nil {
			t.Fatal(err)
		}
		_ = st.AddCalibreCopy(cal, id, "/c/"+ext+".epub", "epub", ext, "2026-01-01 10:00:00")
		return id
	}
}

func members(t *testing.T, st *store.Store, box int64) (out []string) {
	t.Helper()
	list, err := st.BoxSets()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range list {
		for _, m := range b.Members {
			if b.BookID == box {
				out = append(out, m.Title)
			}
		}
	}
	return out
}

func split(t *testing.T, st *store.Store, box int64, books ...store.BoxEntry) {
	t.Helper()
	if _, err := st.FindBoxSets(); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SplitBox(box, books, "test"); err != nil {
		t.Fatal(err)
	}
}

// The books that a split made are in no library of their own. Every clean-up of the library used to delete them for that, and
// with the set itself hidden they were gone from sight.
func TestSplitBooksOutliveEveryCleanUp(t *testing.T) {
	st, cal, add := setStore(t)
	box := add("1", "Tidewater: Books 1-3", "Mara Ellison")
	other := add("2", "The Paper Moon", "Someone Else")
	split(t, st, box, store.BoxEntry{Title: "The Iron Quay", Number: 1}, store.BoxEntry{Title: "The Far Shore", Number: 2}, store.BoxEntry{Title: "Low Water", Number: 3})
	seen := map[store.CopyKey]bool{{Book: box, Path: "/c/1.epub"}: true, {Book: other, Path: "/c/2.epub"}: true}
	list, _ := st.EnsureCatalog("A list", "custom")
	for name, clean := range map[string]func() error{
		"a sync that drops old files":   func() error { return st.PruneStaleCopies(cal, seen) },
		"a sync that drops old entries": func() error { _, err := st.PruneCatalog(cal, map[string]bool{"1": true, "2": true}); return err },
		"a library that is deleted":     func() error { return st.DeleteCatalog(list) },
	} {
		if err := clean(); err != nil {
			t.Fatal(name, err)
		}
		if got := members(t, st, box); len(got) != 3 {
			t.Fatalf("after %s: %q", name, got)
		}
	}
	first := st.MatchBook("The Iron Quay", "Mara Ellison")
	if _, err := st.RemoveFromCatalog(list, first); err != nil || st.MatchBook("The Iron Quay", "Mara Ellison") != first {
		t.Fatal("a book of a set that is taken off a list stays in the set", err)
	}
	if !st.Owned(first) {
		t.Fatal("a book of a set in the library counts as there")
	}
	// The set leaves Calibre, and the books it brought go with it.
	if err := st.PruneStaleCopies(cal, map[store.CopyKey]bool{{Book: other, Path: "/c/2.epub"}: true}); err != nil {
		t.Fatal(err)
	}
	if id := st.MatchBook("The Iron Quay", "Mara Ellison"); id != 0 {
		t.Fatal("a book of a set that is gone is gone too", id)
	}
}

// A book the library has on its own is the one that counts, before the copy inside a set.
func TestTheOriginalGoesBeforeTheSet(t *testing.T) {
	st, _, add := setStore(t)
	box := add("1", "Tidewater: Books 1-3", "Mara Ellison")
	own := add("2", "Tidewater, Book 2: The Far Shore", "Mara Ellison")
	king := add("3", "The King", "Someone Else")
	split(t, st, box, store.BoxEntry{Title: "The Iron Quay", Number: 1}, store.BoxEntry{Title: "Far Shore", Number: 2}, store.BoxEntry{Title: "The King", Number: 3})
	copies, err := st.BookCopies(own)
	if err != nil || len(copies) != 2 || copies[0].FromBox != "" || copies[1].FromBox == "" {
		t.Fatalf("the book's own file first, then the set's: %+v %v", copies, err)
	}
	if got := store.Originals(copies); len(got) != 1 || got[0].ExternalID != "2" {
		t.Fatalf("only its own file is offered: %+v", got)
	}
	if got, _ := st.BookCopies(king); len(got) != 1 {
		t.Fatalf("another writer's book with the same title is not in the set: %+v", got)
	}
	made := st.MatchBook("The King", "Mara Ellison")
	copies, _ = st.BookCopies(made)
	if made == king || len(store.Originals(copies)) != 1 || copies[0].FromBox == "" {
		t.Fatalf("a book that is only in the set opens the set's file: %d %+v", made, copies)
	}
}

// The first book of a set often has the set's own name. It used to be left out.
func TestABookNamedLikeItsSet(t *testing.T) {
	st, _, add := setStore(t)
	box := add("1", "Tidewater (Mara Ellison Box Set Book 1)", "Mara Ellison")
	split(t, st, box, store.BoxEntry{Title: "Low Water", Number: 0.5, Series: "Tidewater"}, store.BoxEntry{Title: "Tidewater", Number: 1, Series: "Tidewater"},
		store.BoxEntry{Title: "The Far Shore", Number: 2, Series: "Tidewater"})
	if got := members(t, st, box); len(got) != 3 || got[1] != "Tidewater #1" {
		t.Fatalf("all three books: %q", got)
	}
	b, err := st.BookByID(st.MatchBook("The Far Shore", "Mara Ellison"), nil)
	if err != nil || b.Series != "Tidewater" || b.SeriesIndex != 2 {
		t.Fatalf("the series is the books', not the set's: %+v %v", b, err)
	}
}
