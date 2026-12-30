package api

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Identifying books from their own first pages. A book NovelCheck is unsure of (a title that looks like a file name, a book
// Hardcover does not know) or unsure is a duplicate of another is read (frontpages.go): the ISBN printed in its EPUB says what
// it is, or its first pages go to the AI. The answer only counts when that title really is in the text. Then:
//   - a wrongly named book is renamed in Calibre (and its author set when it had none), with the old name in the cleanup log;
//   - two entries that are probably one book are joined when their files hold the same text, or both say the same title and
//     author, and marked as different books when their pages name different titles. Anything less certain is left for a person.

const keyIdentify = "identify_auto" // "off" turns it off

func (s *Server) identifyOn() bool { return s.Store.Setting(keyIdentify) != "off" }

func norm(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// printedIn says whether the title really is written in the text (the AI must not make one up).
func printedIn(text, title string) bool {
	t := norm(title)
	return len(t) >= 3 && strings.Contains(norm(text), t)
}

var codeWord = regexp.MustCompile(`^\S*[a-z]\S*\d\S*[a-z]\S*\d\S*$`)

// looksOff says whether a title looks like a file name or junk, such as a program's own code for the file
// (IdentifyCandidates in internal/store looks for the same).
func looksOff(title string) bool {
	l := strings.ToLower(strings.TrimSpace(title))
	return l == "" || l == "unknown" || l == "untitled" || strings.Contains(l, "_") || strings.Contains(l, "oceanofpdf") || strings.Contains(l, ".epub") ||
		len(l) >= 15 && codeWord.MatchString(l)
}

func authorUnknown(a string) bool {
	l := strings.ToLower(strings.TrimSpace(a))
	return l == "" || l == "unknown" || l == "unknown author"
}

// identifyBook says what the book's first pages say it is (kept, so each book is read once). ok is false when it could not be told.
func (s *Server) identifyBook(ctx context.Context, bookID int64) (store.Identity, bool) {
	if id, tried := s.Store.IdentityOf(bookID); tried {
		return id, id.Title != ""
	}
	if s.Deep == nil {
		return store.Identity{}, false
	}
	path, found := s.Deep.EPUBFor(bookID)
	if !found {
		s.Store.SaveIdentity(bookID, "", "", "") // no EPUB to read (an audiobook, a PDF): not asked again for a month
		return store.Identity{}, false
	}
	fm, err := epub.Front(path) // the package's metadata, the title page, the copyright page: where a book says what it is
	if err != nil {
		s.Store.SaveIdentity(bookID, "", "", "")
		return store.Identity{}, false
	}
	is, _, _, err := s.pagesSay(ctx, bookID, fm, false)
	if err != nil {
		return store.Identity{}, false // the AI did not answer: not kept, so it is asked again next time
	}
	s.Store.SaveIdentity(bookID, is.Title, is.Author, is.ISBN)
	return is, is.Title != ""
}

// nameFromPages renames a wrongly named book in Calibre from what its pages say; true when it did.
func (s *Server) nameFromPages(ctx context.Context, bookID int64) bool {
	ident, ok := s.identifyBook(ctx, bookID)
	if !ok {
		return false
	}
	b, err := s.Store.BookByID(bookID, nil)
	if err != nil {
		return false
	}
	if b.ISBN == "" && ident.ISBN != "" && s.Store.SetMissingISBN(b.ID, ident.ISBN) { // the copyright page's ISBN, for a book with none
		s.saveISBNInCalibre(ctx, b.ID, ident.ISBN)
	}
	if !looksOff(b.Title) {
		if deepread.TitleFits(b.Title, ident.Title) {
			return false // already named right
		}
		if hc := (&hardcover.Client{Token: s.Store.RatingsToken(), URL: hardcoverURL}); hc.Token != "" { // a real title only goes for one Hardcover has too
			byISBN, _ := hc.InfoByISBN(ctx, []string{ident.ISBN})
			info, known := byISBN[ident.ISBN]
			if known = known && hcCalls(info, ident.Title); !known {
				_, known, _ = hc.InfoByTitle(ctx, ident.Title, ident.Author)
			}
			if !known {
				return false
			}
		}
	}
	author := b.Author
	if authorUnknown(author) {
		author = ident.Author
	}
	if s.anothers(b.ID, ident.Title, author) { // two books must not become one by a name: pages may only print that of the series
		return false
	}
	calibreID := 0
	copies, _ := s.Store.BookCopies(bookID)
	for _, c := range copies {
		if c.Source == "calibre" && c.ExternalID != "" {
			fmt.Sscan(c.ExternalID, &calibreID)
			break
		}
	}
	if calibreID == 0 || s.Store.Setting(store.KeyCalibreSrvURL) == "" {
		return false
	}
	fields := [][]any{{"title", ident.Title}}
	if authorUnknown(b.Author) && ident.Author != "" {
		fields = append(fields, []any{"authors", []string{ident.Author}})
	}
	if found, err := s.calibreClient().SetFields(ctx, calibreID, fields); err != nil || !found {
		return false
	}
	s.cleanupNote("Identified from the first pages", fmt.Sprintf("Renamed “%s” by %s to “%s” by %s, as its own title page prints it (Calibre #%d).", b.Title, b.Author, ident.Title, ident.Author, calibreID))
	return true
}

// decidePair says what two entries' own pages settle: "merge" (the same title and author), "differ" (clearly different titles)
// or "" (not settled: the AI is not asked to guess).
func decidePair(a, b store.Identity) string {
	if a.Title == "" || b.Title == "" {
		return ""
	}
	if deepread.SameTitleWords(a.Title, b.Title) && (authorUnknown(a.Author) || authorUnknown(b.Author) || deepread.AuthorFits(a.Author, b.Author)) {
		return "merge"
	}
	if !deepread.TitleFits(a.Title, b.Title) {
		return "differ"
	}
	return ""
}

const identifyPagesKey = "identify_pages_pass"

// IdentifyLoop reads unsure books every six hours (a little after start), a few at a time.
func (s *Server) IdentifyLoop(ctx context.Context) {
	wait := 20 * time.Minute
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = 6 * time.Hour
		if s.Store.Setting(identifyPagesKey) != "2" { // a file may only have named its series before (2.1.115)
			s.Store.ForgetUnsaid()
			_ = s.Store.SetSetting(identifyPagesKey, "2")
		}
		if s.identifyOn() {
			s.identifyOnce(ctx, 15, 10)
		}
	}
}

func (s *Server) identifyOnce(ctx context.Context, books, pairs int) {
	named := 0
	for _, id := range s.Store.IdentifyCandidates(books) {
		if ctx.Err() != nil {
			return
		}
		if s.nameFromPages(ctx, id) {
			named++
		}
	}
	merged, differ, looked := 0, 0, 0
	list, _ := s.Store.SamePairs()
	for _, p := range list {
		pair := [2]int64{p.A.ID, p.B.ID}
		if _, done := s.compared.Load(pair); done || p.Confidence == "sure" || looked >= pairs || ctx.Err() != nil {
			continue
		}
		looked++
		join := func(why string) {
			keep := map[string]int64{"a": p.A.ID, "b": p.B.ID}[p.Suggest]
			if _, err := s.Store.MergeKeeping(p.A.ID, p.B.ID, keep); err == nil {
				merged++
				s.cleanupNote("Identified from the first pages", fmt.Sprintf("Joined “%s” and “%s”: %s.", p.A.Title, p.B.Title, why))
			}
		}
		if s.sameFiles(p.A.ID, p.B.ID) {
			join("their files hold the same text")
			continue
		}
		ia, oka := s.identifyBook(ctx, p.A.ID)
		ib, okb := s.identifyBook(ctx, p.B.ID)
		_, readA := s.Store.IdentityOf(p.A.ID)
		if _, readB := s.Store.IdentityOf(p.B.ID); readA && readB {
			s.compared.Store(pair, true)
		}
		if !oka || !okb {
			continue
		}
		switch decidePair(ia, ib) {
		case "merge":
			join(fmt.Sprintf("both pages say “%s” by %s", ia.Title, ia.Author))
		case "differ":
			if s.Store.IgnoreSame(p.A.ID, p.B.ID) == nil {
				differ++
				s.cleanupNote("Identified from the first pages", fmt.Sprintf("“%s” and “%s” are different books: their pages say “%s” and “%s”.", p.A.Title, p.B.Title, ia.Title, ib.Title))
			}
		}
	}
	if named+merged+differ > 0 {
		s.Store.NotifyRoutine("identify", fmt.Sprintf("Read the first pages of unsure books: %d renamed, %d pairs joined, %d pairs marked as different.", named, merged, differ), "#/admin?tab=cleanup")
	}
}

// FixWrongFile is the Deep Scan's way out of "this file isn't the book it is filed under": the file's first pages are read (the same
// reading as for unsure titles, only when that is switched on). If they say it is the library's book the metadata was only odd; if
// they name another book with certainty it is renamed in Calibre to that; otherwise nothing is settled and the scan stops as before.
func (s *Server) FixWrongFile(ctx context.Context, b *store.Book) (string, string, deepread.FileVerdict) {
	if !s.identifyOn() {
		return "", "", deepread.FileUnsure
	}
	ident, ok := s.identifyBook(ctx, b.ID)
	if !ok {
		return "", "", deepread.FileUnsure
	}
	if !looksOff(b.Title) && deepread.TitleFits(b.Title, ident.Title) {
		return "", "", deepread.FileAgrees
	}
	if !s.nameFromPages(ctx, b.ID) {
		return "", "", deepread.FileUnsure
	}
	author := b.Author
	if authorUnknown(author) && ident.Author != "" {
		author = ident.Author
	}
	return ident.Title, author, deepread.FileIs
}
