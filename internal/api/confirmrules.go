package api

import (
	"cmp"
	"slices"

	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// compare lists what NovelCheck has differently. info is what Hardcover has of the book the pages name, empty when it doesn't know it;
// describe looks for a description elsewhere.
func (c *bookCheck) compare(b *store.Book, is store.Identity, info hardcover.BookInfo, series string, printed []string, describe func(isbn string) string) {
	add := func(field, now, to string, number float64, tick bool) {
		c.Changes = append(c.Changes, bookChange{field, now, to, number, tick})
	}
	sure := info.ID != 0
	writer := is.Author != "" && (authorUnknown(b.Author) || !deepread.AuthorFits(b.Author, is.Author))
	c.Same = deepread.SameTitleWords(b.Title, is.Title) && (!writer || authorUnknown(b.Author))
	// "Low Water: A Tale" can be the "Low Water" that is here, or another book of a series called that.
	other := !c.Same && (writer || !within(b.Title, is.Title) || sure && info.ID != b.HCID)
	if b.Title != is.Title && (sure || !c.Same) {
		add("title", b.Title, is.Title, 0, c.Same || other)
	}
	if writer {
		add("author", b.Author, is.Author, 0, true)
	}
	place := b.Series
	if b.Series != "" && b.SeriesIndex > 0 {
		place += " #" + num(b.SeriesIndex)
	}
	switch same, numbered := seriesKey(b.Series) == seriesKey(series), series != "" && info.Position > 0; {
	case numbered && (b.Series == "" || other || same) && !(same && b.SeriesIndex == info.Position):
		add("series", place, series, info.Position, b.SeriesIndex == 0 || other) // the family may count them its own way
	case !numbered && other && !same && b.Series != "":
		add("series", place, "", 0, sure)
	}
	isbn := cmp.Or(is.ISBN, info.ISBN13, info.ISBN10)
	if isbn != "" && (b.ISBN == "" || other && !slices.ContainsFunc(append(printed, isbn), func(p string) bool { return isbnCore(p) == isbnCore(b.ISBN) })) {
		add("isbn", b.ISBN, isbn, 0, true)
	}
	if other || b.Description == "" {
		if about := cmp.Or(info.Description, describe(isbn)); about != "" {
			add("description", b.Description, about, 0, true)
		} else if b.Description != "" {
			add("description", b.Description, "", 0, writer && !authorUnknown(b.Author)) // under a mere wrong title it may be the right one
		}
	}
	c.Again = c.Again || other
}

// within says whether every word of the shorter title is in the longer one.
func within(a, b string) bool {
	x, y := words(a), words(b)
	if len(x) > len(y) {
		x, y = y, x
	}
	return !slices.ContainsFunc(x, func(w string) bool { return !slices.Contains(y, w) })
}

// isbnCore is the part an ISBN-10 and the ISBN-13 of the same book share.
func isbnCore(isbn string) string {
	switch d := digitsOnly(isbn); len(d) {
	case 13:
		return d[3:12]
	case 10:
		return d[:9]
	default:
		return d
	}
}
