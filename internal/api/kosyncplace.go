package api

import (
	"fmt"
	"math"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A reader asks for the place in one file, by its fingerprint. The person may have read on in another copy of the book: an
// edition from elsewhere, or the same file after Calibre wrote new details into it. NovelCheck knows they are the same book and
// answers with the newest place, named so that the file asked about has it: KOReader goes to the first page when it doesn't.

// place is where someone is in the book a file holds (ok false: not known). xteink says that an Xteink asks.
func (s *Server) place(u *store.User, document string, xteink bool) (store.KosyncProgress, bool) {
	own, known := s.Store.Kosync(u.ID, document)
	book := s.kosyncBook(u.ID, document)
	if book == 0 {
		return own, known
	}
	own.Document = document
	best := s.Store.NewestPlace(u.ID, book, own, "", !xteink)
	if best.Percentage >= store.FinishedAt || math.Abs(best.Percentage-own.Percentage) < 0.01 {
		best = own
	}
	if best == own && (xteink || !store.IsXteinkSync(own.Device)) { // how the Xteink's firmware names a place isn't published: another reader gets it checked
		return own, known
	}
	file, same := s.fileOf(document, book)
	here := placesIn(file)
	if here == nil || !same && !s.sameText(u, own, known, here) { // no file to look in, or another edition: a place in it says nothing about this one
		return own, known
	}
	if !has(here, best) {
		at := best.Percentage
		if file, same := s.fileOf(best.Document, book); same { // each reader counts percentages its own way; a paragraph is the same for all
			if there := placesIn(file); there != nil && has(there, best) {
				at, _, _ = there.At(best.Progress)
			}
		}
		if best.Progress = here.Near(at); best.Progress == "" {
			return own, known
		}
	}
	best.Document = document
	if !xteink {
		best.Device = s.Store.DeviceName(u.ID, best.Device)
	}
	return best, true
}

// sameText says whether a copy that isn't in the library reads like the library's: the place kept for it is there too or,
// without one another reader could open, it is an EPUB by its name on the reader.
func (s *Server) sameText(u *store.User, own store.KosyncProgress, known bool, here *epub.Places) bool {
	if epub.IsPlace(own.Progress) {
		return has(here, own)
	}
	return (!known || store.IsXteinkSync(own.Device)) && isEPUB(s.Store.ReaderFile(u.ID, own.Document))
}

func isEPUB(name string) bool { return strings.EqualFold(filepath.Ext(name), ".epub") }

// has says whether a book has a place about where its percentage says.
func has(p *epub.Places, k store.KosyncProgress) bool {
	from, to, ok := p.At(k.Progress)
	return ok && k.Percentage > from-0.05 && k.Percentage < to+0.05
}

// placesIn maps a library file (nil when that can't be done).
func placesIn(file string) *epub.Places {
	if file == "" {
		return nil
	}
	p, _ := epub.ReadPlaces(file)
	return p
}

// fileOf is the EPUB with a fingerprint (same), or the book's EPUB in the library: a copy that Calibre, or a tool like it, wrote
// new details into on the way to the reader has the same text under another fingerprint.
func (s *Server) fileOf(document string, book int64) (file string, same bool) {
	files := s.Store.FingerprintFiles(document)
	for _, f := range files {
		if isEPUB(f) && s.insideCalibre(f) {
			return f, true
		}
	}
	if len(files) > 0 {
		return "", false // a PDF or a Kindle file, where places have other names
	}
	copies, _ := s.Store.BookCopies(book)
	for _, c := range copies {
		if strings.EqualFold(c.Format, "epub") && s.insideCalibre(c.Path) {
			return c.Path, false
		}
	}
	return "", false
}

var placeNumbers = regexp.MustCompile(`\d+`)

// notePlace adds the last place a reader sent or got to what its sync asked for (synctrace.go): its form, without the numbers,
// as that isn't published for the Xteink; who it is from; and whether NovelCheck knows the book.
func (s *Server) notePlace(w http.ResponseWriter, u *store.User, document string, p store.KosyncProgress) {
	known := "a book NovelCheck knows"
	if s.Store.DocBookFor(u.ID, document) == 0 {
		known = "a file NovelCheck doesn't know"
	}
	setDetail(w, fmt.Errorf("last: %s, a place like %q, signed %q", known, clipText(placeNumbers.ReplaceAllString(p.Progress, "#"), 80), clipText(p.Device, 40)))
}

// asksFromXteink says whether an Xteink's own sync sends a request (the maker's firmware or CrossPoint).
func asksFromXteink(r *http.Request) bool { return strings.Contains(r.UserAgent(), "ESP32") }
