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
		if _, err := s.DB.Exec(`UPDATE books SET status = 'analyzed', analysis_model = ?, spice_level = 2, premise = IIF(?1 = '', premise, 'read'), blurb = 'found', hc_id = 5, genres = ',crime,', genre_source = 'ai' WHERE id = ?`, model, id); err != nil {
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
	plain := have("3", "Salt Letters", "Tomas Reed", "m")
	if _, _, err := s.CorrectBook(plain, now); err != nil {
		t.Fatal(err)
	}
	if real := have("4", "Salt Letters", "Tomas Reed", ""); real.ID == id || real.Premise != "" {
		t.Errorf("a book that really has the old name got the rating of this one: %+v", real)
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
	_ = s.ForgetRating(id)
	if b, _ = s.BookByID(id, nil); b.SpiceLevel == nil {
		t.Error("a parent's rating is gone")
	}
	look(false, "m", "pending")
	_, _ = s.DB.Exec(`UPDATE books SET genres = ',crime,', genre_source = 'calibre' WHERE id = ?`, id)
	_ = s.LookAgain(id, false)
	if b, _ = s.BookByID(id, nil); b.Genres != ",crime," || b.GenreSource != "calibre" {
		t.Errorf("Calibre's genres are gone: %+v", b)
	}
}
