package freebooks

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Item is one book in a list of free books.
type Item struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Downloads int    `json:"downloads"`
}

// Page is a page of a search or topic list.
type Page struct {
	Items []Item `json:"items"`
	More  bool   `json:"more"`
}

// List searches Gutendex (query) or lists a subject (topic), most downloaded first; only books with an EPUB are shown. Not cached or
// held back by the back-off beyond a refusal while the service is failing: it is a person looking at a page.
func (c *Client) List(ctx context.Context, query, topic string, page int) (p Page, err error) {
	c.mu.Lock()
	down := time.Since(c.failedAt) < backoff && c.lastErr != ""
	last := c.lastErr
	c.mu.Unlock()
	if down { // it did not answer a moment ago: a stand-in answers instead of waiting again
		if mp, merr := c.standIn(ctx, query, topic, page); merr == nil {
			return mp, nil
		}
		return Page{}, fmt.Errorf("the free-book service failed a moment ago (%s)", last)
	}
	defer func() {
		if err != nil {
			c.mu.Lock()
			c.failedAt, c.lastErr = time.Now(), err.Error()
			c.mu.Unlock()
			c.warmMirror()
			if mp, merr := c.standIn(ctx, query, topic, page); merr == nil { // this once: a stand-in
				p, err = mp, nil
			}
		}
	}()
	q := url.Values{"languages": {"en"}}
	if s := strings.TrimSpace(query); s != "" {
		q.Set("search", s)
	}
	if t := strings.TrimSpace(topic); t != "" {
		q.Set("topic", t)
	}
	if page > 1 {
		q.Set("page", fmt.Sprint(page))
	}
	gctx, gcancel := context.WithTimeout(ctx, 4*time.Second) // the search service gets four seconds; the mirror's catalog then has the rest
	defer gcancel()
	req, err := http.NewRequestWithContext(gctx, http.MethodGet, c.Base+"/books/?"+q.Encode(), nil)
	if err != nil {
		return Page{}, err
	}
	req.Header.Set("User-Agent", "NovelCheck")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return Page{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Page{}, fmt.Errorf("gutendex answered %d", res.StatusCode)
	}
	var out struct {
		Next    string `json:"next"`
		Results []struct {
			result
			Downloads int `json:"download_count"`
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&out); err != nil {
		return Page{}, err
	}
	p = Page{Items: []Item{}, More: out.Next != ""}
	for _, r := range out.Results {
		if r.Formats["application/epub+zip"] == "" {
			continue
		}
		names := make([]string, 0, len(r.Authors))
		for _, a := range r.Authors {
			names = append(names, tidyName(a.Name))
		}
		p.Items = append(p.Items, Item{ID: r.ID, Title: r.Title, Author: strings.Join(names, " & "), Downloads: r.Downloads})
	}
	return p, nil
}

// tidyName turns "Shelley, Mary Wollstonecraft" into "Mary Wollstonecraft Shelley".
func tidyName(n string) string {
	if i := strings.Index(n, ","); i > 0 {
		return strings.TrimSpace(n[i+1:] + " " + n[:i])
	}
	return n
}

// Cover is a book's cover picture from Project Gutenberg (the page cannot load it from there itself, so NovelCheck passes it on).
func (c *Client) Cover(ctx context.Context, id int) ([]byte, error) {
	base := c.CoverBase
	if base == "" {
		base = c.Mirror
	}
	if base == "" {
		base = defaultMirror
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/cache/epub/%d/pg%d.cover.medium.jpg", base, id, id), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NovelCheck")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("no cover (%d)", res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, 2<<20))
}

// standIn answers a list when the search service cannot: Open Library (a typed search, or a subject), and the catalog file when
// Open Library finds nothing and the catalog has already arrived.
func (c *Client) standIn(ctx context.Context, query, topic string, page int) (Page, error) {
	p, err := c.olList(ctx, query, topic, page)
	if err == nil && len(p.Items) > 0 {
		return p, nil
	}
	c.mu.Lock()
	have := c.mirror != nil
	c.mu.Unlock()
	if have {
		return c.mirrorList(ctx, query, topic, page)
	}
	return p, err
}
