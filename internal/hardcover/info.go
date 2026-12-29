package hardcover

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// BookInfo is what Hardcover knows about a book: used to suggest corrections for a Calibre library.
type BookInfo struct {
	ID          int
	Title       string // that of its most read edition, in any language
	Edition     string // that of the edition with the ISBN that was asked for
	Authors     []string
	Series      string
	Position    float64 // 0 = not numbered
	Year        int
	Description string
	Tags        []string // the genres Hardcover's readers gave it, most used first: the first six
	Genres      []string // all of them
	Loose       []string // the readers' own words for it, for a book that has no genre
	Image       string
	ISBN13      string
	ISBN10      string
	Pages       int
	Warnings    []string // the content warnings Hardcover's readers gave it, most used first
	Moods       []string // and the moods ("dark", "funny")
	Rating      float64  // Hardcover readers' average, 0 to 5 (0 when nobody rated it)
	Ratings     int      // how many rated it
}

// bookFields is what is asked about a book (the same in every lookup).
const bookFields = `id title release_year description cached_tags cached_image rating ratings_count
  contributions(limit: 3) { author { name } }
  book_series(order_by: {position: asc}, limit: 1, where: {position: {_is_null: false}}) { position series { name } }`

type rawBook struct {
	ID            int             `json:"id"`
	Title         string          `json:"title"`
	Year          int             `json:"release_year"`
	Description   string          `json:"description"`
	Tags          json.RawMessage `json:"cached_tags"`
	Image         json.RawMessage `json:"cached_image"`
	Rating        float64         `json:"rating"`
	RatingsCount  int             `json:"ratings_count"`
	Contributions []struct {
		Author struct {
			Name string `json:"name"`
		} `json:"author"`
	} `json:"contributions"`
	BookSeries []struct {
		Position float64 `json:"position"`
		Series   struct {
			Name string `json:"name"`
		} `json:"series"`
	} `json:"book_series"`
	Editions []struct {
		Pages  int    `json:"pages"`
		ISBN13 string `json:"isbn_13"`
		ISBN10 string `json:"isbn_10"`
	} `json:"editions"`
}

func (r rawBook) info() BookInfo {
	b := BookInfo{ID: r.ID, Title: strings.TrimSpace(r.Title), Year: r.Year, Description: strings.TrimSpace(r.Description), Rating: r.Rating, Ratings: r.RatingsCount}
	for _, c := range r.Contributions {
		if n := strings.TrimSpace(c.Author.Name); n != "" {
			b.Authors = append(b.Authors, n)
		}
	}
	if len(r.BookSeries) > 0 {
		b.Series, b.Position = strings.TrimSpace(r.BookSeries[0].Series.Name), r.BookSeries[0].Position
	}
	var img struct {
		URL string `json:"url"`
	}
	if json.Unmarshal(r.Image, &img) == nil {
		b.Image = img.URL
	}
	var tags map[string][]struct {
		Tag string `json:"tag"`
	}
	if json.Unmarshal(r.Tags, &tags) == nil {
		first := func(kind string, most int) (out []string) {
			for _, t := range tags[kind] {
				if n := strings.TrimSpace(t.Tag); n != "" && len(out) < most {
					out = append(out, n)
				}
			}
			return out
		}
		b.Tags, b.Genres, b.Loose = first("Genre", 6), first("Genre", 60), first("Tag", 60)
		b.Warnings, b.Moods = first("Content Warning", 10), first("Mood", 5)
	}
	if len(r.Editions) > 0 {
		b.ISBN13, b.ISBN10, b.Pages = r.Editions[0].ISBN13, r.Editions[0].ISBN10, r.Editions[0].Pages
	}
	return b
}

// InfoByISBN looks up many ISBNs in one call (up to 25 at a time) and returns each one's book, keyed by the
// ISBN that was asked about.
func (c *Client) InfoByISBN(ctx context.Context, isbns []string) (map[string]BookInfo, error) {
	var clean []string
	for _, i := range isbns {
		if d := digits(i); len(d) == 10 || len(d) == 13 {
			clean = append(clean, `"`+d+`"`)
		}
	}
	out := map[string]BookInfo{}
	if len(clean) == 0 {
		return out, nil
	}
	if len(clean) > 25 {
		clean = clean[:25]
	}
	list := strings.Join(clean, ", ")
	var d struct {
		Editions []struct {
			Title  string  `json:"title"`
			ISBN13 string  `json:"isbn_13"`
			ISBN10 string  `json:"isbn_10"`
			Pages  int     `json:"pages"`
			Book   rawBook `json:"book"`
		} `json:"editions"`
	}
	q := fmt.Sprintf(`query { editions(where: {_or: [{isbn_13: {_in: [%s]}}, {isbn_10: {_in: [%s]}}]}, limit: 50) { title isbn_13 isbn_10 pages book { %s } } }`, list, list, bookFields)
	if err := c.do(ctx, q, &d); err != nil {
		return nil, err
	}
	for _, e := range d.Editions {
		b := e.Book.info()
		b.Edition, b.ISBN13, b.ISBN10, b.Pages = strings.TrimSpace(e.Title), e.ISBN13, e.ISBN10, e.Pages
		for _, k := range []string{e.ISBN13, e.ISBN10} {
			if k != "" {
				out[k] = b
			}
		}
	}
	return out, nil
}

// searchBooks runs Hardcover's search for text and returns the top books (up to 5), best match first.
func (c *Client) searchBooks(ctx context.Context, text string) ([]rawBook, error) {
	lit, _ := json.Marshal(strings.TrimSpace(text))
	var s struct {
		Search struct {
			IDs []json.RawMessage `json:"ids"`
		} `json:"search"`
	}
	if err := c.do(ctx, `query { search(query: `+string(lit)+`, query_type: "Book", per_page: 5, page: 1) { ids } }`, &s); err != nil {
		return nil, err
	}
	var ids []string
	for _, raw := range s.Search.IDs {
		if n, err := strconv.Atoi(strings.Trim(string(raw), `"`)); err == nil {
			ids = append(ids, strconv.Itoa(n))
		}
	}
	return c.booksByID(ctx, ids)
}

// InfoByTitle finds a book by title and author through Hardcover's search, accepting only an exact title and
// author match (so a look-alike never provides "corrections").
func (c *Client) InfoByTitle(ctx context.Context, title, author string) (BookInfo, bool, error) {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(author) == "" {
		return BookInfo{}, false, nil
	}
	books, err := c.searchBooks(ctx, title+" "+author)
	if err != nil {
		return BookInfo{}, false, err
	}
	want := store.NormKey(title, author)
	for _, r := range books {
		b := r.info()
		for _, a := range b.Authors {
			if store.NormKey(b.Title, a) == want {
				return b, true, nil
			}
		}
	}
	return BookInfo{}, false, nil
}

// BestGuess is Hardcover's top search result for a title (and author, when known), exact or not: a suggestion for
// a person to confirm, never something to save by itself.
func (c *Client) BestGuess(ctx context.Context, title, author string) (BookInfo, bool, error) {
	if strings.TrimSpace(title) == "" {
		return BookInfo{}, false, nil
	}
	books, err := c.searchBooks(ctx, title+" "+author)
	if err != nil || len(books) == 0 {
		return BookInfo{}, false, err
	}
	return books[0].info(), true, nil
}
