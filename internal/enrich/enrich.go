// Package enrich looks up book blurbs from Open Library and Google Books so
// the LLM classifies from real publisher text instead of guessing — this
// matters most for indie and self-published titles.
package enrich

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// MinBlurbLen is the shortest description considered useful for analysis.
const MinBlurbLen = 80

type Client struct {
	HTTP           *http.Client
	GoogleAPIKey   string
	OpenLibraryURL string
	GoogleBooksURL string
	English        bool // prefer a description in English (the family's language setting is English)
}

func New(googleKey string) *Client {
	return &Client{
		HTTP:           &http.Client{Timeout: 15 * time.Second},
		GoogleAPIKey:   googleKey,
		OpenLibraryURL: "https://openlibrary.org",
		GoogleBooksURL: "https://www.googleapis.com/books/v1",
	}
}

// Blurb returns the best available summary: Open Library first, then Google
// Books, then the existing (e.g. Calibre) description. source names where it
// came from.
// With English on, a description that isn't English is only taken when no English one is found.
func (c *Client) Blurb(ctx context.Context, title, author, isbn, existing string) (blurb, source string) {
	var fallback, fallbackSource string
	try := func(b, src string) bool {
		if len(b) < MinBlurbLen {
			return false
		}
		if !c.English || LooksEnglish(b) {
			blurb, source = b, src
			return true
		}
		if fallback == "" {
			fallback, fallbackSource = b, src
		}
		return false
	}
	if b, err := c.openLibrary(ctx, title, author, isbn); err == nil && try(b, "openlibrary") {
		return
	}
	if b, err := c.googleBooks(ctx, title, author, isbn); err == nil && try(b, "googlebooks") {
		return
	}
	if existing != "" && (!c.English || LooksEnglish(existing) || fallback == "") {
		return existing, "local"
	}
	if fallback != "" {
		return fallback, fallbackSource
	}
	return existing, "local"
}

func (c *Client) getJSON(ctx context.Context, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "NovelCheck/1.0 (self-hosted library analyzer)")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return statusErr{code: resp.StatusCode, msg: fmt.Sprintf("GET %s: %s", u, resp.Status)}
	}
	return json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 2<<20)).Decode(out)
}

func (c *Client) openLibrary(ctx context.Context, title, author, isbn string) (string, error) {
	q := url.Values{"limit": {"1"}, "fields": {"key,title"}}
	if isbn != "" {
		q.Set("isbn", isbn)
	} else {
		q.Set("title", title)
		if author != "" {
			q.Set("author", author)
		}
	}
	var search struct {
		Docs []struct {
			Key   string `json:"key"`
			Title string `json:"title"`
		} `json:"docs"`
	}
	if err := c.getJSON(ctx, c.OpenLibraryURL+"/search.json?"+q.Encode(), &search); err != nil {
		return "", err
	}
	if len(search.Docs) == 0 || !strings.HasPrefix(search.Docs[0].Key, "/works/") || otherBook(title, search.Docs[0].Title) {
		return "", fmt.Errorf("no open library match")
	}
	var work struct {
		Description json.RawMessage `json:"description"`
	}
	if err := c.getJSON(ctx, c.OpenLibraryURL+search.Docs[0].Key+".json", &work); err != nil {
		return "", err
	}
	return olText(work.Description), nil
}

// olText handles Open Library's description being a string or {"value": ...}.
func olText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var obj struct {
		Value string `json:"value"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return strings.TrimSpace(obj.Value)
	}
	return ""
}

func (c *Client) googleBooks(ctx context.Context, title, author, isbn string) (string, error) {
	if GoogleResting() {
		return "", fmt.Errorf("Google Books' daily limit is used up until 08:00 UTC")
	}
	query := "intitle:" + title
	if isbn != "" {
		query = "isbn:" + isbn
	} else if author != "" {
		query += " inauthor:" + author
	}
	q := url.Values{"q": {query}, "maxResults": {"1"}, "printType": {"books"}}
	if c.GoogleAPIKey != "" {
		q.Set("key", c.GoogleAPIKey)
	}
	var res struct {
		Items []struct {
			VolumeInfo struct {
				Title       string `json:"title"`
				Description string `json:"description"`
			} `json:"volumeInfo"`
		} `json:"items"`
	}
	if err := c.getJSON(ctx, c.GoogleBooksURL+"/volumes?"+q.Encode(), &res); err != nil {
		noteGoogleRefusal(err)
		return "", err
	}
	if len(res.Items) == 0 || otherBook(title, res.Items[0].VolumeInfo.Title) {
		return "", fmt.Errorf("no google books match")
	}
	return strings.TrimSpace(res.Items[0].VolumeInfo.Description), nil
}

// otherBook says that a record can't be the book asked for: their titles have no word in common. A search gives its nearest match,
// whatever that is, and the ISBN in a file or a catalog can be another book's.
func otherBook(title, found string) bool {
	ws, fs := words(title), words(found)
	return len(ws) > 0 && len(fs) > 0 && !slices.ContainsFunc(fs, func(w string) bool { return slices.Contains(ws, w) })
}

// CheckOpenLibrary confirms Open Library answers a search.
func (c *Client) CheckOpenLibrary(ctx context.Context) error {
	var res struct {
		NumFound int `json:"numFound"`
	}
	if err := c.getJSON(ctx, c.OpenLibraryURL+"/search.json?q=the+hobbit&limit=1&fields=key", &res); err != nil {
		return err
	}
	if res.NumFound == 0 {
		return fmt.Errorf("Open Library returned no results for a test search")
	}
	return nil
}

// CheckGoogleBooks confirms Google Books answers a lookup (with the API key
// if one is set). The error text says whether the key or the quota is at fault.
func (c *Client) CheckGoogleBooks(ctx context.Context) error {
	q := url.Values{"q": {"isbn:9780547928227"}, "maxResults": {"1"}}
	if c.GoogleAPIKey != "" {
		q.Set("key", c.GoogleAPIKey)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.GoogleBooksURL+"/volumes?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusBadRequest, http.StatusForbidden:
		if c.GoogleAPIKey != "" {
			return fmt.Errorf("Google rejected the API key (%s)", resp.Status)
		}
		return fmt.Errorf("Google Books refused the request (%s)", resp.Status)
	case http.StatusTooManyRequests:
		return fmt.Errorf("Google Books daily limit reached (%s)", resp.Status)
	}
	return fmt.Errorf("Google Books answered %s", resp.Status)
}
