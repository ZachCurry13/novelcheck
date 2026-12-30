package api

import (
	"context"
	"strings"
	"unicode"

	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// pagesSay is what a book is by the pages that say so. The ISBN printed there settles it when Hardcover's title for it is printed as
// well. Otherwise the file's own title does when those pages bear it out, and else an AI reads them (by is its name). afresh: a person
// asks, so the AI comes before the file's own title, and its answer is given although Hardcover calls the book with that ISBN something
// else (hcCalls). No title: the pages don't say. info is what Hardcover has of the book with the file's ISBN.
func (s *Server) pagesSay(ctx context.Context, bookID int64, fm epub.FrontMatter, afresh bool) (is store.Identity, info hardcover.BookInfo, by string, err error) {
	front := fm.TitlePage + "\n" + fm.CopyrightPage
	if hc := (&hardcover.Client{Token: s.Store.RatingsToken(), URL: hardcoverURL}); hc.Token != "" && len(fm.ISBNs) > 0 {
		found, _ := hc.InfoByISBN(ctx, fm.ISBNs)
		for _, isbn := range fm.ISBNs {
			b := found[isbn]
			for _, t := range []string{b.Title, b.Edition} {
				if len(b.Authors) > 0 && printedIn(front, t) {
					return store.Identity{Title: s.withoutSeries(t, b.Authors[0]), Author: b.Authors[0], ISBN: isbn}, b, "", nil
				}
			}
			if info.ID == 0 {
				info = b
			}
		}
	}
	if len(fm.ISBNs) > 0 {
		is.ISBN = fm.ISBNs[0]
	}
	label := !looksOff(fm.Title) && !authorUnknown(fm.Author) && printedIn(front, fm.Title)
	if b, err := s.Store.BookByID(bookID, nil); label && err == nil && !looksOff(b.Title) && printedIn(fm.TitlePage, b.Title) && s.anothers(bookID, fm.Title, fm.Author) {
		fm.Title = b.Title // the title page has both, and the file calls itself by the name of its series, the title of the first book
	}
	text := front + "\n" + fm.Opening
	if strings.TrimSpace(text) != "" && (afresh || !label) {
		var got llm.Identity
		title, author := fm.Title, fm.Author
		if afresh {
			title, author = "", "" // the file's own title is what a person doubts
		} else if strings.TrimSpace(fm.TitlePage) == "" {
			text += "\n" + title // with no title page to say otherwise, the file's own title counts as printed
		}
		by, err = llm.Ask(ctx, s.Store, s.Store.AIConfigs(), bookID, llm.IdentifySystem,
			llm.IdentifyUser(title, author, fm.Publisher, fm.TitlePage, fm.CopyrightPage, fm.Opening), func(out string) (perr error) {
				got, perr = llm.ParseIdentity(out)
				return perr
			})
		if err == nil && got.Certain && printedIn(text, got.Title) && (afresh || info.ID == 0 || hcCalls(info, got.Title)) {
			is.Author = unshout(got.Author)
			is.Title = s.withoutSeries(unshout(got.Title), is.Author)
			return is, info, by, nil
		}
	}
	if label {
		is.Title, is.Author, err = s.withoutSeries(fm.Title, fm.Author), fm.Author, nil
		return is, info, "", nil
	}
	return is, info, by, err
}

// anothers says whether another book of the library has that title, and not because it is the same one a second time.
func (s *Server) anothers(bookID int64, title, author string) bool {
	id := s.Store.LibraryBookByKey(store.NormKey(title, author))
	return id != 0 && id != bookID && s.Store.Owned(id) && !s.sameFiles(bookID, id)
}

// hcCalls says whether Hardcover has the book under such a title.
func hcCalls(info hardcover.BookInfo, title string) bool {
	return deepread.TitleFits(info.Title, title) || info.Edition != "" && deepread.TitleFits(info.Edition, title)
}

// withoutSeries takes off what many publishers print in front of a title ("Tidewater: The Lost Logs: Low Water") when a book by the
// same author is known here by the rest.
func (s *Server) withoutSeries(title, author string) string {
	for rest, more := title, true; more; {
		if _, rest, more = strings.Cut(rest, ": "); more && s.Store.LibraryBookByKey(store.NormKey(rest, author)) != 0 {
			return rest
		}
	}
	return title
}

// unshout writes what a title page prints in capitals the usual way ("THE IRON QUAY" is "The Iron Quay").
func unshout(s string) string {
	if s != strings.ToUpper(s) || s == strings.ToLower(s) {
		return s
	}
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		if i > 0 && !strings.HasSuffix(words[i-1], ":") && strings.Contains(" a an and as at but by for from in nor of on or the to with ", " "+w+" ") {
			continue
		}
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}
