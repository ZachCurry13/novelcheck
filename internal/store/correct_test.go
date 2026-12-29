package store_test

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// A Deep Scan read the file, so its rating is right whatever the book was called: it stays when the book turns out to be one the
// library has, and only goes when what it read isn't the book that keeps the old name.
func TestCorrectBookKeepsTheScan(t *testing.T) {
	s := newStore(t)
	cat, _ := s.EnsureCatalog(store.CalibreCatalogName, "calibre")
	have := func(ext, title, author, model string) *store.Book {
		id, err := s.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: ext, Title: title, Authors: author, ISBN: "isbn of " + title})
		if err != nil || s.AddCopy(cat, id, "/c/"+ext, "epub", ext) != nil {
			t.Fatal(err)
		}
		if _, err := s.DB.Exec(`UPDATE books SET status = 'analyzed', analysis_model = ?, spice_level = 2, blurb = 'found', hc_id = 5, genres = ',crime,', genre_source = 'ai' WHERE id = ?`, model, id); err != nil {
			t.Fatal(err)
		}
		b, _ := s.BookByID(id, nil)
		return b
	}
	there, wrong := have("1", "Low Water", "Mara Ellison", "m"), have("2", "The Far Shore", "Tomas Reed", store.DeepModelPrefix+"m")
	now := *wrong
	now.Title, now.Author = "Low Water", "Mara Ellison"
	id, apart, err := s.CorrectBook(wrong, now)
	if err != nil || apart {
		t.Fatal(apart, err)
	}
	b, _ := s.BookByID(id, nil)
	if b.Title != "Low Water" || b.Author != "Mara Ellison" || b.ISBN != there.ISBN || b.AnalysisModel != store.DeepModelPrefix+"m" || len(s.CalibreIDs(id)) != 2 {
		t.Errorf("%+v", b)
	}
	look := func(scanned bool, model, want string) {
		t.Helper()
		_, _ = s.DB.Exec(`UPDATE books SET status = 'analyzed', analysis_model = ?, blurb = 'found' WHERE id = ?`, model, id)
		if err := s.LookAgain(id, scanned); err != nil {
			t.Fatal(err)
		}
		if b, _ = s.BookByID(id, nil); b.Status != want || b.Blurb != "" || b.HCID != 0 || b.Genres != "" || b.GenreSource != "" {
			t.Errorf("%s: %+v", model, b)
		}
	}
	look(false, store.DeepModelPrefix+"m", "analyzed")
	look(true, store.DeepModelPrefix+"m", "pending")
	look(true, "manual:parent", "analyzed")
	look(false, "m", "pending")
}
