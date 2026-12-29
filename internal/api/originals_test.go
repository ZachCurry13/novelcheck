package api

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/config"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A book the library has on its own and in a split set too: the Kindle app, its conversion and the places all take the book's
// own file, also when only the set's has the format that is wanted.
func TestTheSetsFileIsOnlyTheFallback(t *testing.T) {
	dir := t.TempDir()
	s := &Server{Cfg: config.Config{CalibreDir: dir}}
	own, set := filepath.Join(dir, "Low Water.mobi"), filepath.Join(dir, "Tidewater.azw3")
	for _, f := range []string{own, set} {
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	inSet := store.BookCopy{Source: "calibre", Format: "azw3", Path: set, ExternalID: "1", FromBox: "Tidewater"}
	alone := store.BookCopy{Source: "calibre", Format: "mobi", Path: own, ExternalID: "2"}
	if got, _ := s.kindleFile([]store.BookCopy{inSet, alone}); got != own {
		t.Errorf("the Kindle got %q", got)
	}
	if got, _ := s.kindleFile([]store.BookCopy{inSet}); got != set {
		t.Errorf("a book only the set has is read in the set's file: %q", got)
	}
	inSet.Format = "epub"
	if _, id := s.convertSource([]store.BookCopy{inSet, alone}); id != 2 {
		t.Errorf("Calibre converts entry %d", id)
	}
}
