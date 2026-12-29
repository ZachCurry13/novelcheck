package api

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A reader asks for the place in one file, by its fingerprint. The person may have read on in another copy of the book: an
// edition from elsewhere, or the same file after Calibre wrote new details into it. NovelCheck knows they are the same book and
// answers with the newest place, named so that the file asked about has it: KOReader goes to the first page when it doesn't.

// place is where someone is in the book a file holds (ok false: not known), and why it is that one, for the sync log. xteink
// says that an Xteink asks.
func (s *Server) place(u *store.User, document string, xteink bool) (p store.KosyncProgress, why string, ok bool) {
	own, known := s.Store.Kosync(u.ID, document)
	book := s.kosyncBook(u.ID, document)
	if book == 0 {
		return own, "its own place", known
	}
	own.Document = document
	best := s.Store.NewestPlace(u.ID, book, own, "", !xteink)
	if best.Percentage >= store.FinishedAt || math.Abs(best.Percentage-own.Percentage) < 0.01 {
		best = own
	}
	if best == own && (xteink || !store.IsXteinkSync(own.Device)) { // how the Xteink's firmware names a place isn't published: another reader gets it checked
		return own, "its own place", known
	}
	from := fmt.Sprintf("; elsewhere %.1f%% on %s", best.Percentage*100, s.Store.DeviceName(u.ID, best.Device))
	file, same := s.fileOf(document, book)
	here := placesIn(file)
	switch {
	case file == "":
		return own, "its own place: no EPUB of it to look in" + from, known
	case here == nil:
		return own, "its own place: its EPUB can't be read" + from, known
	}
	if !same && !s.sameText(u, own, known, xteink, here) { // a place in another edition says nothing about this one
		return own, "its own place: it may be another edition" + from, known
	}
	if !has(here, best) {
		at := best.Percentage
		if file, same := s.fileOf(best.Document, book); same { // each reader counts percentages its own way; a paragraph is the same for all
			if there := placesIn(file); there != nil && has(there, best) {
				at, _, _ = there.At(best.Progress)
			}
		}
		if best.Progress = here.Near(at); best.Progress == "" {
			return own, "its own place: the other has no name in this file" + from, known
		}
	}
	best.Document = document
	best.Timestamp = max(best.Timestamp, own.Timestamp+1) // also when this reader only opened the book since
	if xteink {
		best.Progress = epub.Numbered(best.Progress)
	} else if store.IsXteinkSync(best.Device) { // KOReader's own name stays: by it, KOReader knows a place of its own
		best.Device = s.Store.DeviceName(u.ID, best.Device)
	}
	return best, "the place from elsewhere" + from, true
}

// sameText says whether a copy that isn't in the library reads like the library's: the place kept for it is there too or, at the
// start of the book, where a place it doesn't have takes nobody away, it is an EPUB by its name on the reader. The list of an
// Xteink has no fingerprints; what is on it came from here.
func (s *Server) sameText(u *store.User, own store.KosyncProgress, known, xteink bool, here *epub.Places) bool {
	switch place := epub.IsPlace(own.Progress); {
	case place && own.Percentage >= store.Started:
		return has(here, own)
	case known && !place && !store.IsXteinkSync(own.Device): // the page of a PDF
		return false
	}
	name := s.Store.ReaderFile(u.ID, own.Document)
	return isEPUB(name) || xteink && name == ""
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
	for _, f := range s.Store.FingerprintFiles(document) { // also where the file was before Calibre moved it
		if !isEPUB(f) {
			return "", false // a PDF or a Kindle file, where places have other names
		}
		if _, err := os.Stat(f); err == nil && s.insideCalibre(f) {
			return f, true
		}
	}
	copies, _ := s.Store.BookCopies(book)
	for _, c := range store.Originals(copies) {
		if strings.EqualFold(c.Format, "epub") && s.insideCalibre(c.Path) {
			return c.Path, false
		}
	}
	return "", false
}

var placeNumbers = regexp.MustCompile(`\d+`)

// notePlace adds a place a reader sent or got to what its sync asked for (synctrace.go): which book, how far, the form of its
// name, without the numbers, as that isn't published for the Xteink, who it is from, and why it is this one.
func (s *Server) notePlace(w http.ResponseWriter, u *store.User, document, why string, p store.KosyncProgress) {
	known := "a file NovelCheck doesn't know"
	if id := s.Store.DocBookFor(u.ID, document); id > 0 {
		known = fmt.Sprintf("book %d", id)
	}
	if p.Progress == "" && p.Percentage == 0 {
		setDetail(w, fmt.Errorf("%s: %s", known, why))
		return
	}
	setDetail(w, fmt.Errorf("%s: %s, %.1f%%, a place like %q, signed %q", known, why, p.Percentage*100, clipText(placeNumbers.ReplaceAllString(p.Progress, "#"), 80), clipText(p.Device, 40)))
}

// asksFromXteink says whether an Xteink's own sync sends a request (the maker's firmware or CrossPoint).
func asksFromXteink(r *http.Request) bool { return strings.Contains(r.UserAgent(), "ESP32") }
