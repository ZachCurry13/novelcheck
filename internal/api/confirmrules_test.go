package api

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// What is offered for what the pages and Hardcover say, and what of it is ticked (+): only what isn't a matter of taste, and nothing
// that is there already. The book is Tomas Reed's "The Far Shore", number 2 of "Coastline", and its pages say something else.
func TestWhatIsOffered(t *testing.T) {
	const printed, ebook = "9780141439518", "9780000000099"
	known := hardcover.BookInfo{ID: 5, Title: "Low Water", Series: "Tidewater", Position: 1}
	for name, k := range map[string]struct {
		title, author string // the book here, when it isn't that one
		series        string
		number        float64
		isbn          string
		info          hardcover.BookInfo
		want          string
		same          bool
	}{
		"another book":                        {info: known, want: "+title=Low Water | +author=Mara Ellison | +series=Tidewater #1 | +isbn=" + printed + " | +description="},
		"another book without a series":       {info: hardcover.BookInfo{ID: 5}, want: "+title=Low Water | +author=Mara Ellison | +series= | +isbn=" + printed + " | +description="},
		"nobody knows its series":             {want: "+title=Low Water | +author=Mara Ellison | -series= | +isbn=" + printed + " | +description="},
		"the title of two writers' books":     {title: "Low Water", info: known, want: "+author=Mara Ellison | +series=Tidewater #1 | +isbn=" + printed + " | +description="},
		"its ISBN is the file's other one":    {isbn: ebook, info: known, want: "+title=Low Water | +author=Mara Ellison | +series=Tidewater #1 | +description="},
		"the right book":                      {title: "Low Water", author: "Mara Ellison", series: "Tidewater", number: 1, info: known, same: true},
		"spelled another way":                 {title: "Low water", author: "Mara Ellison", series: "Tidewater", number: 1, info: known, want: "+title=Low Water", same: true},
		"Hardcover counts another way":        {title: "Low Water", author: "Mara Ellison", series: "Tidewater", number: 3, info: known, want: "-series=Tidewater #1", same: true},
		"no number yet":                       {title: "Low Water", author: "Mara Ellison", series: "Tidewater", info: known, want: "+series=Tidewater #1", same: true},
		"the family has it in its own series": {title: "Low Water", author: "Mara Ellison", series: "The Lost Logs", number: 12, info: known, same: true},
	} {
		b := &store.Book{Title: "The Far Shore", Author: "Tomas Reed", Series: "Coastline", SeriesIndex: 2, ISBN: "9780306406157", Description: aboutShore}
		if k.title != "" {
			b.Title = k.title
		}
		if k.author != "" {
			b.Author, b.Series, b.SeriesIndex = k.author, k.series, k.number
		}
		if k.isbn != "" {
			b.ISBN = k.isbn
		}
		var c bookCheck
		c.compare(b, store.Identity{Title: "Low Water", Author: "Mara Ellison", ISBN: printed}, k.info, k.info.Series, []string{printed, ebook}, func(string) string { return "" })
		if got := said(c); got != k.want || c.Same != k.same || c.Again == k.same {
			t.Errorf("%s: same %v, again %v, %s\nwant %s", name, c.Same, c.Again, got, k.want)
		}
	}
}
