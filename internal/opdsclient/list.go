package opdsclient

import (
	"context"
	"encoding/xml"
	"errors"
	"net/url"
	"strings"
)

// Some catalogs have only a list (Standard Ebooks' newest books, Unglue.it's popular ones). Those are searched by
// looking through the list itself, a few pages of it.

const listPages = 4

// items are the feed's books that have an EPUB; with words, only those whose title or author has every word.
func (f feed) items(base *url.URL, words []string) []Item {
	items := []Item{}
	for _, e := range f.Entries {
		href := ""
		for _, l := range e.Links {
			if (strings.HasPrefix(l.Rel, "http://opds-spec.org/acquisition") || l.Rel == "enclosure") && strings.Contains(l.Type, "epub") {
				if r, err := base.Parse(l.Href); err == nil {
					href = r.String()
				}
				break
			}
		}
		if href == "" {
			continue
		}
		names := []string{}
		for _, a := range e.Authors {
			names = append(names, strings.TrimSpace(a.Name))
		}
		it := Item{Title: strings.TrimSpace(e.Title), Author: strings.Join(names, " & "), Href: href}
		hay := strings.ToLower(it.Title + " " + it.Author)
		ok := true
		for _, w := range words {
			ok = ok && strings.Contains(hay, w)
		}
		if ok && len(items) < 40 {
			items = append(items, it)
		}
	}
	return items
}

// list reads the catalog's own address as a book list, following "next" a few times.
func (cl *Client) list(ctx context.Context, cat Catalog, query string) ([]Item, error) {
	words := strings.Fields(strings.ToLower(query))
	addr := cat.URL
	out, listed := []Item{}, false
	for page := 0; page < listPages && addr != ""; page++ {
		data, err := cl.get(ctx, cat, addr, maxFeed)
		if err != nil {
			if listed {
				break
			}
			return nil, err
		}
		var f feed
		if err := xml.Unmarshal(data, &f); err != nil {
			return nil, errors.New("the catalog's answer was not readable")
		}
		base, _ := url.Parse(addr)
		if len(f.items(base, nil)) > 0 {
			listed = true
		}
		out = append(out, f.items(base, words)...)
		addr = ""
		for _, l := range f.Links {
			if l.Rel == "next" {
				if r, err := base.Parse(l.Href); err == nil && r.Host == base.Host {
					addr = r.String()
				}
			}
		}
	}
	if !listed {
		return nil, errors.New("this catalog has no search and no list of books")
	}
	return out, nil
}
