package discover

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The Hardcover rows: "popular" is the month's most finished books, the others are picked out of the year's by
// release year and by the genres Hardcover's readers gave them.
func (c *Client) hardcoverLists(ctx context.Context, token string, now time.Time) (map[string][]store.DiscoverEntry, error) {
	hc := &hardcover.Client{Token: token, URL: c.HardcoverURL, HTTP: c.HTTP}
	month, err := hc.Trending(ctx, "month", 60)
	if err != nil {
		return nil, err
	}
	year, err := hc.Trending(ctx, "one_year", 100)
	if err != nil {
		return nil, err
	}
	if len(month) == 0 || len(year) == 0 { // never swap good lists for nothing
		return nil, errors.New("Hardcover sent no trending books")
	}
	out := map[string][]store.DiscoverEntry{}
	for _, l := range hardcoverLists {
		out[l] = nil
	}
	seen := map[string]bool{}
	add := func(list string, b hardcover.BookInfo) {
		key := list + "|" + store.NormKey(b.Title, strings.Join(b.Authors, ","))
		if seen[key] || b.Title == "" || len(b.Authors) == 0 {
			return
		}
		seen[key] = true
		isbn := b.ISBN13
		if isbn == "" {
			isbn = b.ISBN10
		}
		out[list] = append(out[list], store.DiscoverEntry{Title: b.Title, Author: b.Authors[0], ISBN: isbn, Description: b.Description, CoverURL: b.Image})
	}
	fresh := now.AddDate(0, -6, 0).Year() // this year's books; until July, last year's too
	for _, b := range month {
		if !tagged(b, "nonfiction", "non-fiction") {
			add(listPopular, b)
		}
		if b.Year >= fresh {
			add(listNew, b)
		}
	}
	for _, b := range year {
		if b.Year >= fresh {
			add(listNew, b)
		}
		switch {
		case tagged(b, "nonfiction", "non-fiction"):
			add(listNonfiction, b)
		case tagged(b, "young adult"):
			add(listTeen, b)
		case tagged(b, "children", "middle grade", "juvenile", "picture book"):
			add(listKids, b)
		}
	}
	return out, nil
}

// tagged: one of the book's genres contains one of the words.
func tagged(b hardcover.BookInfo, words ...string) bool {
	for _, t := range b.Tags {
		for _, w := range words {
			if strings.Contains(strings.ToLower(t), w) {
				return true
			}
		}
	}
	return false
}
