package hardcover

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// SeriesEntry is one book of a series, as Hardcover lists it.
type SeriesEntry struct {
	Position float64
	Title    string
	Author   string
	CoverURL string
	Year     int
	Released string // the day it came out ("" = only the year is known, or nothing)
}

// SeriesBooks lists a series' books in order (one per position, the most read edition's book, no box sets
// or merged duplicates). Only a series of that very name counts (ignoring case and punctuation), and only when a book in it
// is by author, so another writer's series of the same name is never taken for it. author "" = not known.
func (c *Client) SeriesBooks(ctx context.Context, name, author string) ([]SeriesEntry, error) {
	ids, err := c.searchIDs(ctx, "Series", name, 10)
	if err != nil || ids == "" {
		return nil, err
	}
	q := `query { series(where: {id: {_in: [` + ids + `]}}) { name
	  book_series(distinct_on: position, order_by: [{position: asc}, {book: {users_count: desc}}],
	    where: {position: {_is_null: false}, book: {compilation: {_eq: false}, canonical_id: {_is_null: true}}}) {
	    position book { title release_year release_date cached_image cached_contributors } } } }`
	var d struct {
		Series []struct {
			Name  string `json:"name"`
			Books []struct {
				Position float64 `json:"position"`
				Book     struct {
					Title        string          `json:"title"`
					Year         int             `json:"release_year"`
					Released     string          `json:"release_date"`
					Image        json.RawMessage `json:"cached_image"`
					Contributors json.RawMessage `json:"cached_contributors"`
				} `json:"book"`
			} `json:"book_series"`
		} `json:"series"`
	}
	if err := c.do(ctx, q, &d); err != nil {
		return nil, err
	}
	var best []SeriesEntry
	for _, found := range d.Series {
		if store.NormKey(found.Name, "") != store.NormKey(name, "") {
			continue
		}
		var out []SeriesEntry
		by := author == ""
		for _, b := range found.Books {
			if b.Position <= 0 || strings.TrimSpace(b.Book.Title) == "" {
				continue
			}
			e := SeriesEntry{Position: b.Position, Title: strings.TrimSpace(b.Book.Title), Year: b.Book.Year}
			if _, err := time.Parse("2006-01-02", b.Book.Released); err == nil {
				e.Released = b.Book.Released
			}
			var img struct {
				URL string `json:"url"`
			}
			if json.Unmarshal(b.Book.Image, &img) == nil {
				e.CoverURL = img.URL
			}
			var people []struct {
				Author struct {
					Name string `json:"name"`
				} `json:"author"`
			}
			_ = json.Unmarshal(b.Book.Contributors, &people)
			for i, p := range people {
				if i == 0 {
					e.Author = p.Author.Name
				}
				by = by || store.NormKey("", p.Author.Name) == store.NormKey("", author)
			}
			out = append(out, e)
		}
		if by && len(out) > len(best) {
			best = out
		}
	}
	return best, nil
}

// Released are the days books came out, by their numbers at Hardcover (a hundred at most); one it has no day of is left out.
func (c *Client) Released(ctx context.Context, ids []int) (map[int]string, error) {
	var d struct {
		Books []struct {
			ID       int    `json:"id"`
			Released string `json:"release_date"`
		} `json:"books"`
	}
	list, _ := json.Marshal(ids)
	if err := c.do(ctx, `query { books(where: {id: {_in: `+string(list)+`}}) { id release_date } }`, &d); err != nil {
		return nil, err
	}
	out := map[int]string{}
	for _, b := range d.Books {
		if _, err := time.Parse(time.DateOnly, b.Released); err == nil {
			out[b.ID] = b.Released
		}
	}
	return out, nil
}
