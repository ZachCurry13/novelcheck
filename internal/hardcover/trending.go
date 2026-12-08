package hardcover

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Trending is the books most readers finished in a window ("month", "one_year"), most first (at most 100).
func (c *Client) Trending(ctx context.Context, duration string, limit int) ([]BookInfo, error) {
	var d struct {
		Trending struct {
			IDs   []int  `json:"ids"`
			Error string `json:"error"`
		} `json:"books_trending"`
	}
	if err := c.do(ctx, fmt.Sprintf(`query { books_trending(duration: %s, limit: %d) { ids error } }`, duration, limit), &d); err != nil {
		return nil, err
	}
	if d.Trending.Error != "" {
		return nil, errors.New("Hardcover: " + d.Trending.Error)
	}
	ids := make([]string, len(d.Trending.IDs))
	for i, id := range d.Trending.IDs {
		ids[i] = strconv.Itoa(id)
	}
	raw, err := c.booksByID(ctx, ids)
	out := make([]BookInfo, len(raw))
	for i, r := range raw {
		out[i] = r.info()
	}
	return out, err
}

// booksByID looks books up by their ids and keeps the ids' order (the books query doesn't).
func (c *Client) booksByID(ctx context.Context, ids []string) ([]rawBook, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var d struct {
		Books []rawBook `json:"books"`
	}
	q := fmt.Sprintf(`query { books(where: {id: {_in: [%s]}}) { %s editions(order_by: {users_count: desc_nulls_last}, limit: 1) { pages isbn_13 isbn_10 } } }`, strings.Join(ids, ", "), bookFields)
	if err := c.do(ctx, q, &d); err != nil {
		return nil, err
	}
	out := make([]rawBook, 0, len(d.Books))
	for _, id := range ids {
		for _, r := range d.Books {
			if strconv.Itoa(r.ID) == id {
				out = append(out, r)
			}
		}
	}
	return out, nil
}
