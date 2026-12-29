package api

import (
	"cmp"
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/zachcurry13/novelcheck/internal/calibre"
	"github.com/zachcurry13/novelcheck/internal/enrich"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/safe"
	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/titles"
)

// "Confirm book with AI" on a book's page: its first pages are read afresh (frontpages.go), and what they and Hardcover say of the
// book is laid beside what NovelCheck has. Nothing changes before a person says so (confirmsave.go).

type bookCheck struct {
	Title     string       `json:"title"` // what the pages say, "" when they don't
	Author    string       `json:"author"`
	By        string       `json:"by"`   // the AI that read them, "" when it wasn't needed
	Why       string       `json:"why"`  // why nothing can be said, or why it isn't sure
	Same      bool         `json:"same"` // it is the book NovelCheck has it down as
	CalibreID int          `json:"calibre_id"`
	Changes   []bookChange `json:"changes"`
	Again     bool         `json:"again"`   // what was looked up under the old name should be looked up again
	Foreign   bool         `json:"foreign"` // the description isn't in the family's language
	Here      string       `json:"here"`    // the library has that book already
	Server    bool         `json:"server"`  // Calibre's Content server is connected
}

// bookChange is one thing that is to be different in Calibre.
type bookChange struct {
	Field  string  `json:"field"` // title, author, series, isbn or description
	Now    string  `json:"now"`
	To     string  `json:"to"`
	Number float64 `json:"number"` // the place in the series
	Tick   bool    `json:"tick"`   // sure enough to be ticked from the start
}

type bookLook struct {
	done chan struct{}
	out  *bookCheck
}

// POST /api/books/{id}/confirm reads the book. A slow AI outlives the 100 seconds a tunnel gives one request, so after a while the
// answer is {"reading": true}: the page asks again and gets the reading it began.
func (s *Server) handleConfirmBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	b, err := s.Store.BookByID(id, nil)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	l := &bookLook{done: make(chan struct{})}
	if was, reading := s.looks.LoadOrStore(id, l); reading {
		l = was.(*bookLook)
	} else {
		ctx, cancel := context.WithTimeout(llm.Quick(context.WithoutCancel(r.Context())), 10*time.Minute)
		safe.Go("confirming a book", func() {
			defer cancel()
			defer time.AfterFunc(5*time.Minute, func() { s.looks.CompareAndDelete(id, l) }) // nobody came back for it
			defer close(l.done)
			out := s.checkBook(ctx, b)
			l.out = &out
		})
	}
	select {
	case <-r.Context().Done():
	case <-time.After(45 * time.Second):
		writeJSON(w, http.StatusAccepted, map[string]bool{"reading": true})
	case <-l.done:
		s.looks.CompareAndDelete(id, l) // the next press reads it afresh
		if l.out == nil {
			writeErr(w, http.StatusInternalServerError, "reading the book went wrong; the log says why")
			return
		}
		writeJSON(w, http.StatusOK, l.out)
	}
}

// epubOf is the book's EPUB and the Calibre entry it belongs to.
func (s *Server) epubOf(bookID int64) (path string, calibreID int) {
	path, _ = s.Deep.EPUBFor(bookID)
	copies, _ := s.Store.OwnCopies(bookID)
	for _, c := range copies {
		if c.Path == path && path != "" {
			calibreID, _ = strconv.Atoi(c.ExternalID)
		}
	}
	return path, calibreID
}

// checkBook reads the first pages of a library book and says what is different.
func (s *Server) checkBook(ctx context.Context, b *store.Book) bookCheck {
	out := bookCheck{Changes: []bookChange{}, Server: s.Store.Setting(store.KeyCalibreSrvURL) != "", Foreign: s.foreign(b.Blurb)}
	out.Again = out.Foreign
	path, calibreID := s.epubOf(b.ID)
	out.CalibreID = calibreID
	if path == "" {
		out.Why = "Calibre has no EPUB of this book, so there are no pages to read."
		return out
	}
	fm, err := epub.Front(path)
	if err != nil {
		out.Why = "The book's file can't be read: " + err.Error()
		return out
	}
	is, info, by, err := s.pagesSay(ctx, b.ID, fm, true)
	if err != nil {
		out.Why = "No AI could read it: " + err.Error()
		return out
	}
	if is.Title == "" {
		out.Why = "Its first pages don't say which book this is."
		return out
	}
	doubt := info.ID != 0 && !hcCalls(info, is.Title)
	if doubt {
		out.Why = "Hardcover has another title for the ISBN in this file: “" + cmp.Or(info.Edition, info.Title) + "”."
		info = hardcover.BookInfo{}
	} else if hc := (&hardcover.Client{Token: s.Store.RatingsToken(), URL: hardcoverURL}); info.ID == 0 && hc.Token != "" && is.Author != "" {
		if i, ok, _ := hc.InfoByTitle(ctx, is.Title, is.Author); ok {
			info, is.Title = i, i.Title
		}
	}
	is.Title = titles.Clean(is.Title)
	if a := firstWriter(info.Authors); a != "" {
		is.Author = a
	} else if !printedIn(fm.TitlePage+"\n"+fm.CopyrightPage+"\n"+fm.Opening, is.Author) {
		is.Author = "" // the AI's own idea
	}
	out.Title, out.Author, out.By = is.Title, is.Author, by
	if s.foreign(info.Description) {
		info.Description = ""
	}
	series := s.Store.SeriesSpelled(info.Series)
	if o, err := s.Store.BookByID(s.Store.LibraryBookByKey(store.NormKey(is.Title, cmp.Or(is.Author, b.Author))), nil); err == nil && o.ID != b.ID && s.Store.Owned(o.ID) {
		out.Here = o.Title
		if o.Series != "" && o.SeriesIndex > 0 { // of two entries the older one says where the book stands: they have to agree
			series, info.Position = o.Series, o.SeriesIndex
		}
	}
	out.compare(b, is, info, series, fm.ISBNs, func(isbn string) string {
		text, _ := s.Worker.Enricher().Blurb(ctx, is.Title, cmp.Or(is.Author, b.Author), isbn, "")
		if s.foreign(text) {
			return ""
		}
		return calibre.StripHTML(text)
	})
	if doubt { // the person decides
		out.Again = false
		for i := range out.Changes {
			out.Changes[i].Tick = false
		}
	}
	return out
}

// foreign says whether a description isn't English although the family reads English.
func (s *Server) foreign(text string) bool {
	return len(text) >= enrich.MinBlurbLen && s.Worker.Enricher().English && !enrich.LooksEnglish(text)
}
