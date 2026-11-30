// Package opdsclient searches an OPDS catalog (an e-book catalog in Atom form: Project Gutenberg, Standard Ebooks, a Calibre-Web or
// Calibre server of someone else's, a library's) and downloads an EPUB from it. A catalog is added by an admin; every address that is
// followed afterwards has to be on the catalog's own host.
package opdsclient

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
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
		if r.URL.Host != base.Host || len(via) > 5 {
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
