package store_test

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestHardcoverGenresFirst(t *testing.T) {
	st := newStore(t)
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	bare, _ := st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: "1", Title: "Mort"})
	tagged, _ := st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: "2", Title: "Dune", Tags: []string{"Science Fiction"}})
	st.SetHCGenres(bare, []string{"Fantasy"})
	st.SetHCGenres(tagged, []string{"Fantasy"})
	if b, _ := st.BookByID(bare, nil); b.GenreSource != "hardcover" || b.Genres != ",fantasy," {
		t.Fatalf("untagged book: %q %q", b.GenreSource, b.Genres)
	}
	if b, _ := st.BookByID(tagged, nil); b.GenreSource != "calibre" || b.Genres != ",scifi,fantasy," {
		t.Fatalf("Hardcover's genres count beside Calibre's: %q %q", b.GenreSource, b.Genres)
	}
	// a later Calibre sync without tags keeps Hardcover's genres
	_, _ = st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: "1", Title: "Mort"})
	if b, _ := st.BookByID(bare, nil); b.GenreSource != "hardcover" {
		t.Fatalf("sync dropped Hardcover genres: %q", b.GenreSource)
	}
	// and one with other tags takes Calibre's new ones, without losing Hardcover's
	_, _ = st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: "2", Title: "Dune", Tags: []string{"Classics"}})
	if b, _ := st.BookByID(tagged, nil); b.Genres != ",classics,fantasy," || b.Kind != "fiction" {
		t.Fatalf("after a sync: %q %q", b.Genres, b.Kind)
	}
	_, _ = st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: "2", Title: "Dune"})
	if b, _ := st.BookByID(tagged, nil); b.Genres != ",fantasy," || b.GenreSource != "hardcover" {
		t.Fatalf("its tags are gone in Calibre: %q %q", b.Genres, b.GenreSource)
	}
}

// The AI's guess gives way to Hardcover's readers, and stays where they have nothing NovelCheck uses. It never takes their place.
func TestTheAIsGuessGivesWay(t *testing.T) {
	st := newStore(t)
	id, _ := st.UpsertBook("Low Water", "Mara Ellison", "", "")
	_ = st.SetAIGenres(id, []string{"selfhelp", "fantasy", "ya"}, "nonfiction")
	if st.SetHCGenres(id, []string{"Audiobook", "Adult"}) {
		t.Fatal("none of these is a genre")
	}
	if b, _ := st.BookByID(id, nil); b.Genres != ",selfhelp,fantasy,ya," || b.GenreSource != "ai" {
		t.Fatalf("the guess stands: %q %q", b.Genres, b.GenreSource)
	}
	if !st.SetHCGenres(id, []string{"Fiction", "Contemporary Romance", "Womens Fiction", "Rom-Com"}) {
		t.Fatal("two genres")
	}
	_ = st.SetAIGenres(id, []string{"horror"}, "fiction")
	if b, _ := st.BookByID(id, nil); b.Genres != ",romance,literary," || b.Kind != "fiction" || b.GenreSource != "hardcover" {
		t.Fatalf("the readers' own: %q %q %q", b.Genres, b.Kind, b.GenreSource)
	}
}
