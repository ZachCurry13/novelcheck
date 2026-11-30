// Package opdsclient searches an OPDS catalog (an e-book catalog in Atom form: Project Gutenberg, Standard Ebooks, a Calibre-Web or
// Calibre server of someone else's, a library's) and downloads an EPUB from it. A catalog is added by an admin; every address that is
// followed afterwards has to be on the catalog's own host.
package opdsclient

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const maxFeed, maxBook = 4 << 20, 60 << 20

// Catalog is one catalog an admin added. User and Pass are for catalogs that need a sign-in.
type Catalog struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
	User string `json:"user,omitempty"`
	Pass string `json:"pass,omitempty"`
	Auto bool   `json:"auto"` // searched by itself for wishes and when a book is checked
	Off  bool   `json:"off"`  // switched off: kept in the list but never searched
	// Prio orders the catalogs (lower first); Daily is how many books may be added from it per day (0: no limit).
	Prio  int `json:"prio"`
	Daily int `json:"daily"`
}

// Item is one book found in a catalog; Href is where its EPUB is.
type Item struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Href   string `json:"href"`
}

type link struct {
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
	Href string `xml:"href,attr"`
}

type feed struct {
	Links   []link `xml:"link"`
	Entries []struct {
		Title   string `xml:"title"`
		Authors []struct {
			Name string `xml:"name"`
		} `xml:"author"`
		Links []link `xml:"link"`
	} `xml:"entry"`
}

// Client fetches from catalogs; HTTP is replaced in tests.
type Client struct{ HTTP *http.Client }

func New() *Client { return &Client{HTTP: &http.Client{Timeout: 30 * time.Second}} }

// Validate says whether the catalog's address is usable.
func (c Catalog) Validate() error {
	u, err := url.Parse(c.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("the address has to start with http:// or https://")
	}
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("give the catalog a name")
	}
	return nil
}

func (cl *Client) get(ctx context.Context, cat Catalog, addr string, limit int64) ([]byte, error) {
	base, err := url.Parse(cat.URL)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(addr)
	if err != nil || u.Host != base.Host || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("that address is not on the catalog's own site")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NovelCheck")
	if cat.User != "" {
		req.SetBasicAuth(cat.User, cat.Pass)
	}
	hc := *cl.HTTP
	hc.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if !sameSite(r.URL.Host, base.Host) || len(via) > 5 {
			return errors.New("the catalog sent us to another site")
		}
		if cat.User != "" {
			r.SetBasicAuth(cat.User, cat.Pass)
		}
		return nil
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the catalog answered %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("that is too large")
	}
	return data, nil
}

// searchURL finds the catalog's search address (with {searchTerms}) from its start page: a direct Atom template, or an OpenSearch file.
func (cl *Client) searchURL(ctx context.Context, cat Catalog) (string, error) {
	data, err := cl.get(ctx, cat, cat.URL, maxFeed)
	if err != nil {
		return "", err
	}
	if isJSON(data) {
		return searchURL2(data, cat)
	}
	var f feed
	if err := xml.Unmarshal(data, &f); err != nil {
		return "", errors.New("that address is not an OPDS catalog")
	}
	base, _ := url.Parse(cat.URL)
	for _, l := range f.Links {
		if l.Rel != "search" {
			continue
		}
		ref, err := base.Parse(l.Href)
		if err != nil {
			continue
		}
		if strings.Contains(l.Href, "{searchTerms}") {
			return strings.ReplaceAll(ref.String(), "%7BsearchTerms%7D", "{searchTerms}"), nil
		}
		desc, err := cl.get(ctx, cat, ref.String(), maxFeed)
		if err != nil {
			continue
		}
		var os struct {
			URLs []struct {
				Type     string `xml:"type,attr"`
				Template string `xml:"template,attr"`
			} `xml:"Url"`
		}
		if xml.Unmarshal(desc, &os) != nil {
			continue
		}
		for _, u := range os.URLs {
			if strings.Contains(u.Type, "atom") && strings.Contains(u.Template, "{searchTerms}") {
				t, err := ref.Parse(u.Template)
				if err == nil {
					return strings.ReplaceAll(t.String(), "%7BsearchTerms%7D", "{searchTerms}"), nil
				}
			}
		}
	}
	return "", errors.New("this catalog has no search")
}

// Search finds the books in a catalog that have an EPUB.
func (cl *Client) Search(ctx context.Context, cat Catalog, query string) ([]Item, error) {
	tmpl, err := cl.searchURL(ctx, cat)
	if err != nil {
		return nil, err
	}
	addr := strings.ReplaceAll(tmpl, "{searchTerms}", url.QueryEscape(query))
	data, err := cl.get(ctx, cat, addr, maxFeed)
	if err != nil {
		return nil, err
	}
	if isJSON(data) {
		return cl.items2(ctx, cat, data, addr)
	}
	var f feed
	if err := xml.Unmarshal(data, &f); err != nil {
		return nil, errors.New("the catalog's answer was not readable")
	}
	base, _ := url.Parse(addr)
	items := []Item{}
	for _, e := range f.Entries {
		href := ""
		for _, l := range e.Links {
			if strings.HasPrefix(l.Rel, "http://opds-spec.org/acquisition") && strings.Contains(l.Type, "epub") {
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
		items = append(items, Item{Title: strings.TrimSpace(e.Title), Author: strings.Join(names, " & "), Href: href})
		if len(items) == 40 {
			break
		}
	}
	return items, nil
}

// Fetch downloads an EPUB from the catalog's own site, refusing anything that is not a zip or is too big.
func (cl *Client) Fetch(ctx context.Context, cat Catalog, href string) ([]byte, error) {
	data, err := cl.get(ctx, cat, href, maxBook)
	if err != nil {
		return nil, err
	}
	if isJSON(data) { // the Internet Archive sometimes answers a redirect as JSON ({"_headers": {"location": ...}}): follow it once
		var w struct {
			Headers map[string]string `json:"_headers"`
		}
		if json.Unmarshal(data, &w) == nil && w.Headers["location"] != "" {
			if data, err = cl.get(ctx, cat, w.Headers["location"], maxBook); err != nil {
				return nil, err
			}
		}
	}
	if len(data) < 4 || string(data[:2]) != "PK" {
		return nil, errors.New("what came back is not an e-book")
	}
	return data, nil
}

// Probe says whether the catalog answers and has a search (what a person pressing Test wants to know).
func (cl *Client) Probe(ctx context.Context, cat Catalog) error {
	_, err := cl.searchURL(ctx, cat)
	return err
}

// sameSite says whether host is the catalog's host or one of its subdomains (a download is often passed on to a file server like
// dn790003.ca.archive.org).
func sameSite(host, base string) bool {
	return host == base || strings.HasSuffix(host, "."+base)
}

// ----- OPDS 2.0 (JSON), as the Internet Archive and Open Library serve it -----

type pub2 struct {
	Metadata struct {
		Title  string          `json:"title"`
		Author json.RawMessage `json:"author"`
	} `json:"metadata"`
	Links []link `json:"links"`
}

type feed2 struct {
	Links        []link `json:"links"`
	Publications []pub2 `json:"publications"`
	Groups       []struct {
		Publications []pub2 `json:"publications"`
	} `json:"groups"`
}

func isJSON(b []byte) bool {
	t := strings.TrimLeft(string(b[:min(len(b), 20)]), " \t\r\n\ufeff")
	return strings.HasPrefix(t, "{")
}

// authorNames reads an OPDS 2 author: a name, a list of names, or a list of {"name"}.
func authorNames(raw json.RawMessage) string {
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return strings.TrimSpace(one)
	}
	var objs []struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &objs) == nil {
		names := []string{}
		for _, o := range objs {
			if n := strings.TrimSpace(o.Name); n != "" {
				names = append(names, n)
			}
		}
		return strings.Join(names, " & ")
	}
	var strs []string
	if json.Unmarshal(raw, &strs) == nil {
		return strings.Join(strs, " & ")
	}
	var obj struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return strings.TrimSpace(obj.Name)
	}
	return ""
}

// searchURL2 finds the search template in an OPDS 2 start page ("...catalog{?query}&type=search" becomes "...catalog?query={searchTerms}&type=search").
func searchURL2(data []byte, cat Catalog) (string, error) {
	var f feed2
	if err := json.Unmarshal(data, &f); err != nil {
		return "", errors.New("that address is not an OPDS catalog")
	}
	base, _ := url.Parse(cat.URL)
	for _, l := range f.Links {
		if l.Rel != "search" {
			continue
		}
		h := strings.NewReplacer("{?query}", "?query={searchTerms}", "{&query}", "&query={searchTerms}", "{query}", "{searchTerms}").Replace(l.Href)
		if ref, err := base.Parse(h); err == nil && strings.Contains(h, "{searchTerms}") {
			return strings.ReplaceAll(ref.String(), "%7BsearchTerms%7D", "{searchTerms}"), nil
		}
	}
	return "", errors.New("this catalog has no search")
}

// items2 lists the open-access books of an OPDS 2 answer that can be had as an EPUB. A catalog that offers an open-access PDF with
// a "glob_pattern=*pdf" address (the Internet Archive) can give the EPUB the same way; those are checked, and only the ones that
// exist are kept. Borrow-only books and audiobooks are left out.
func (cl *Client) items2(ctx context.Context, cat Catalog, data []byte, from string) ([]Item, error) {
	var f feed2
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, errors.New("the catalog's answer was not readable")
	}
	pubs := f.Publications
	for _, g := range f.Groups {
		pubs = append(pubs, g.Publications...)
	}
	base, _ := url.Parse(from)
	type cand struct {
		it      Item
		derived bool
	}
	var cands []cand
	for _, p := range pubs {
		var href string
		derived := false
		for _, l := range p.Links {
			if !strings.Contains(l.Rel, "open-access") {
				continue
			}
			switch {
			case strings.Contains(l.Type, "epub"):
				href = l.Href
			case strings.Contains(l.Type, "pdf") && href == "" && strings.Contains(l.Href, "glob_pattern=*pdf"):
				href, derived = strings.Replace(l.Href, "glob_pattern=*pdf", "glob_pattern=*epub", 1), true
			}
		}
		if href == "" {
			continue
		}
		r, err := base.Parse(href)
		if err != nil {
			continue
		}
		cands = append(cands, cand{Item{Title: strings.TrimSpace(p.Metadata.Title), Author: authorNames(p.Metadata.Author), Href: r.String()}, derived})
		if len(cands) == 24 {
			break
		}
	}
	keep := make([]bool, len(cands))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, c := range cands {
		if !c.derived {
			keep[i] = true
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			hctx, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			keep[i] = cl.exists(hctx, cat, c.it.Href)
		}()
	}
	wg.Wait()
	items := []Item{}
	for i, c := range cands {
		if keep[i] {
			items = append(items, c.it)
		}
	}
	return items, nil
}

// exists asks (a GET of the first bytes: some catalogs refuse HEAD) whether an address on the catalog's own site answers with an EPUB.
func (cl *Client) exists(ctx context.Context, cat Catalog, addr string) bool {
	base, err := url.Parse(cat.URL)
	u, err2 := url.Parse(addr)
	if err != nil || err2 != nil || u.Host != base.Host {
		return false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", "NovelCheck")
	req.Header.Set("Range", "bytes=0-3")
	if cat.User != "" {
		req.SetBasicAuth(cat.User, cat.Pass)
	}
	hc := *cl.HTTP
	hc.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if !sameSite(r.URL.Host, base.Host) || len(via) > 5 {
			return errors.New("another site")
		}
		return nil
	}
	res, err := hc.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	head, _ := io.ReadAll(io.LimitReader(res.Body, 2))
	return (res.StatusCode == http.StatusOK || res.StatusCode == http.StatusPartialContent) && string(head) == "PK"
}
