package api

import (
	"context"
	"errors"
	"net/http"
	"os"
	"slices"

	"github.com/zachcurry13/novelcheck/internal/calibresrv"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/titles"
)

// Every way a book file gets into Calibre ends here. Calibre refuses a file when it has any book with the title inside it, whoever
// wrote that one, and takes the same book a second time under another title. So NovelCheck compares the texts of EPUBs.

// hereAlready is a file that isn't added because the library has its book: Sure when the texts are the same, else going by the title.
type hereAlready struct {
	ID   int64 // 0 when only Calibre knows which book it means
	Book string
	Sure bool
}

func (e *hereAlready) Error() string {
	if e.Sure {
		return "the library has this book already: " + e.Book
	}
	return "the library has " + e.Book + ", and this file has the same title inside"
}

// addFile puts a book file in Calibre and gives its number there, or a *hereAlready. anyway: a person says it is another book.
func (s *Server) addFile(ctx context.Context, cal *calibresrv.Client, name string, data []byte, anyway bool) (int, error) {
	if anyway {
		return cal.AddBook(ctx, name, data, true)
	}
	file, front := "", epub.FrontMatter{}
	if e := ext(name); e == ".epub" || e == ".kepub" {
		if f, err := os.CreateTemp("", "novelcheck-add-*.epub"); err == nil {
			defer os.Remove(f.Name())
			_, err = f.Write(data)
			if f.Close() == nil && err == nil {
				file = f.Name()
				front, _ = epub.Front(file)
			}
		}
	}
	for _, id := range s.lookalikes(name, front) {
		if same, _ := s.sameBook(file, id); same {
			return 0, s.hereAs(id, true)
		}
	}
	id, err := cal.AddBook(ctx, name, data, false)
	var dup *calibresrv.Duplicate
	if !errors.As(err, &dup) {
		return id, err
	}
	if here := s.refusedFor(dup, file, name); here != nil {
		return 0, here
	}
	return cal.AddBook(ctx, name, data, true)
}

// refusedFor is the book a file was refused for, nil when the file is another book for sure: that one is by someone else, or its text
// is different and the file's name gives a title that tells the two apart.
func (s *Server) refusedFor(dup *calibresrv.Duplicate, file, name string) *hereAlready {
	ids := s.Store.CalibreTitled(dup.Title)
	if len(ids) == 0 {
		return &hereAlready{Book: "“" + dup.Title + "”"}
	}
	author := firstWriter(dup.Authors)
	for _, id := range ids {
		if s.otherAuthor(id, author) {
			continue
		}
		if same, known := s.sameBook(file, id); same || !known || titleInName(name, dup.Title, author) == "" {
			return s.hereAs(id, same)
		}
	}
	return nil
}

func (s *Server) hereAs(id int64, sure bool) *hereAlready {
	e := &hereAlready{ID: id, Sure: sure}
	if b, err := s.Store.BookByID(id, nil); err == nil {
		e.Book = "“" + b.Title + "”"
		if b.Author != "" {
			e.Book += " by " + b.Author
		}
	}
	return e
}

// writeHere answers an upload with the book the library has already. The page offers to open it, or to add the file all the same.
func writeHere(w http.ResponseWriter, e *hereAlready) {
	writeJSON(w, http.StatusConflict, map[string]any{"error": e.Error(), "here": true, "book_id": e.ID})
}

// lookalikes are the library's books that a file may be, going by its ISBNs, its own title and author, and its name.
func (s *Server) lookalikes(name string, f epub.FrontMatter) []int64 {
	ids := []int64{s.Store.MatchDeviceBook(store.MatchRef{Filename: name, Title: f.Title, Authors: f.Author})}
	for _, isbn := range f.ISBNs {
		ids = append(ids, s.Store.BookByISBN(isbn))
	}
	for _, g := range readings(name, f.Title, f.Author) {
		ids = append(ids, s.Store.MatchBook(g.Title, g.Author), s.Store.Resembling(g.Title, g.Author))
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// sameBook says whether a file has the text of the library's own EPUB of a book. known is false when there is nothing to compare.
func (s *Server) sameBook(file string, id int64) (same, known bool) {
	if s.Deep == nil || file == "" {
		return false, false
	}
	own, ok := s.Deep.EPUBFor(id)
	if !ok {
		return false, false
	}
	same, err := epub.SameText(file, own)
	return same, err == nil
}

// sameFiles says whether the library's EPUBs of two books hold the same text.
func (s *Server) sameFiles(a, b int64) bool {
	if s.Deep == nil {
		return false
	}
	file, _ := s.Deep.EPUBFor(a)
	same, _ := s.sameBook(file, b)
	return same
}

// readings are the books a file may be: what it calls itself, then what its name says, each title once. When the file gives its
// writer, only that writer's part of the name counts; without one "Mara Ellison - Low Water" is read both ways.
func readings(name, title, author string) (out []titles.Guess) {
	if authorUnknown(author) {
		author = ""
	}
	all := []titles.Guess{{Title: title, Author: author}}
	if g, series, _ := titles.SeriesInName(name); series != "" {
		all = append(all, g)
	}
	seen := map[string]bool{norm(""): true}
	for i, g := range append(all, titles.FromFilename(name)...) {
		if i > 0 && (g.Author == "" || author != "" && !sameWriter(g.Author, author)) || seen[norm(g.Title)] {
			continue
		}
		seen[norm(g.Title)] = true
		out = append(out, g)
	}
	return out
}

// titleInName is the title a file's name gives when it isn't the one inside the file. "" when there is none, or it isn't clear.
func titleInName(name, title, author string) string {
	if authorUnknown(author) {
		return ""
	}
	for _, g := range readings(name, title, author) {
		if norm(g.Title) != norm(title) {
			return g.Title
		}
	}
	return ""
}

func firstWriter(authors []string) string {
	if len(authors) == 0 || authorUnknown(authors[0]) {
		return ""
	}
	return authors[0]
}
