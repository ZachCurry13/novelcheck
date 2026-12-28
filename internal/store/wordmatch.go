package store

import (
	"slices"
	"strings"
	"time"
)

// Finding a library book by its words, for entries named after files on an e-reader: "Glass Harbor, The", "Tidewater Chronicles 2",
// "The-Salt-Road", "The Glass Harbor Book One Of The Tidewater Chronicles", or title and author the wrong way round. A book fits
// when its whole title is there and all that is left is its author, its series, its place in the series or packaging ("Enhanced
// Edition"); or when only its author, series and number are there. With anything else left over ("The Glass Harbor Trilogy") it
// may be another book, which is for a person to say.

// wordIndex is the library by its words: every book, and which of them a word in an author's name leads to.
type wordIndex struct {
	books  []wordBook
	byName map[string][]int
}

func newWordIndex(books []wordBook) wordIndex {
	x := wordIndex{books, map[string][]int{}}
	for i, b := range books {
		for _, p := range b.people {
			for w := range p {
				x.byName[w] = append(x.byName[w], i)
			}
		}
	}
	return x
}

// by is the books one of the people wrote.
func (x wordIndex) by(people []words) (out []wordBook) {
	var at []int
	for _, p := range people {
		for w := range p {
			at = append(at, x.byName[w]...)
		}
	}
	slices.Sort(at)
	for _, i := range slices.Compact(at) {
		if x.books[i].by(people) {
			out = append(out, x.books[i])
		}
	}
	return out
}

// byWords is the library book that a title and author name, whichever way round: 0 when none does, or two different ones do
// equally well. perhaps is then a book worth showing to a person.
func byWords(library wordIndex, title, author string) (id, perhaps int64) {
	title = strings.TrimSpace(storeCode.ReplaceAllString(TidyBookTitle(title), ""))
	if p := strings.Split(title, " -- "); len(p) > 1 { // "Title -- Author -- Place, year -- Publisher"
		title, author = p[0], p[1]
	}
	author = calibreNumber.ReplaceAllString(strings.TrimSpace(author), "")
	if junkAuthors[strings.ToLower(author)] {
		author = ""
	}
	readings := [][2]string{{title, author}}
	if author != "" {
		readings = append(readings, [2]string{author, title})
	}
	var best wordBook
	top, doubt := 0, false
	for _, r := range readings {
		ws, books := wordsOf(r[0]), library.books
		if r[1] != "" {
			books = library.by(namesOf(r[1]))
		}
		for _, b := range books {
			switch f := b.fit(ws, r[1] != ""); {
			case f > top:
				best, top, doubt = b, f, false
			case f > 0 && f == top: // the same book twice in the library is no doubt: the first will do
				doubt = doubt || !b.by(best.people) || !slices.Equal(b.titles[len(b.titles)-1], best.titles[len(best.titles)-1])
			case f < 0 && perhaps == 0:
				perhaps = b.id
			}
		}
	}
	if doubt {
		return 0, best.id
	}
	return best.id, perhaps
}

// MatchNamed is MatchBook for a title and author that come from an e-reader's file: failing that, by their words.
func (s *Store) MatchNamed(title, author string) int64 {
	if id := s.MatchBook(title, author); id > 0 {
		return id
	}
	return s.matchWords([2]string{title, author})
}

// matchWords is the library book that the first of the titles and authors names by its words (0: none).
func (s *Store) matchWords(tries ...[2]string) int64 {
	library := s.wordLibrary()
	for _, t := range tries {
		if id, _ := byWords(library, t[0], t[1]); id > 0 {
			return id
		}
	}
	return 0
}

// wordLibrary is the family's own books, kept for ten minutes or until a copy is added or goes: a report from an e-reader asks
// for every file it can't place otherwise.
func (s *Store) wordLibrary() wordIndex {
	s.wordMu.Lock()
	defer s.wordMu.Unlock()
	print := ""
	_ = s.DB.Get(&print, `SELECT COUNT(*) || '/' || COALESCE(MAX(rowid), 0) FROM catalog_books`)
	if print == s.wordPrint && time.Since(s.wordAt) < 10*time.Minute {
		return s.wordBooks
	}
	var rows []Book
	_ = s.DB.Select(&rows, `SELECT b.id, b.title, b.author, b.series, b.series_index FROM books b WHERE `+ownedCond+` ORDER BY b.id`)
	books := make([]wordBook, len(rows))
	for i, r := range rows {
		books[i] = newWordBook(r.ID, r.Title, r.Author, r.Series, r.SeriesIndex)
	}
	s.wordBooks, s.wordPrint, s.wordAt = newWordIndex(books), print, time.Now()
	return s.wordBooks
}
