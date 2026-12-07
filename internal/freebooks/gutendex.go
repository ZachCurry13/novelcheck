// Package freebooks finds books that are free to download legally: Project Gutenberg's public-domain books, through Gutendex (a
// JSON search over its catalog). A book is only offered when its title and author agree with what was asked for.
package freebooks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	defaultBase   = "https://gutendex.com"
	maxBytes      = 60 << 20 // an e-book from Gutenberg is a few MB; more than this is not one
	cacheFor      = 6 * time.Hour
	backoff       = 10 * time.Minute // after the service fails to answer
	downloadLimit = 90 * time.Second // for fetching one book
)

// Match is one free book.
type Match struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	EPUB   string `json:"-"` // where the file is
}

// Client asks Gutendex (Base is changed in tests) and keeps answers for a few hours, so a list of books is not many requests.
type Client struct {
	Base      string
	CoverBase string // changed in tests; empty is the Project Gutenberg mirror
	OL        string // Open Library, changed in tests
	Mirror    string // changed in tests; empty is a public Project Gutenberg mirror (catalog file and books)
	HTTP      *http.Client

	mu        sync.Mutex
	cache     map[string]cached
	failedAt  time.Time // the last time the service did not answer: for a while nothing waits for it again
	lastErr   string    // why it last failed, for the bug log
	mirror    *mirrorCatalog
	mirrorErr error
	loading   chan struct{}
}

type cached struct {
	m  Match
	ok bool
	at time.Time
}

func New() *Client {
	return &Client{Base: defaultBase, HTTP: &http.Client{Timeout: 25 * time.Second}, cache: map[string]cached{}}
}

// squash keeps the letters and digits of s, lowercase.
func squash(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// surname is the last name of "First Last" or "Last, First".
func surname(a string) string {
	a = strings.TrimSpace(a)
	if i := strings.Index(a, ","); i > 0 {
		return squash(a[:i])
	}
	f := strings.Fields(a)
	if len(f) == 0 {
		return ""
	}
	return squash(f[len(f)-1])
}

// titleAgrees: the catalog's title is the asked one, or the asked one followed by a subtitle ("Frankenstein; Or, The Modern Prometheus").
func titleAgrees(catalog, asked string) bool {
	c, a := squash(catalog), squash(asked)
	return len(a) >= 3 && (c == a || strings.HasPrefix(c, a))
}

type result struct {
	ID      int `json:"id"`
	Title   string
	Authors []struct {
		Name string `json:"name"`
	} `json:"authors"`
	Languages []string          `json:"languages"`
	Formats   map[string]string `json:"formats"`
}

// Find is the free copy of a book, when there is one: the catalog's title agrees with the title, the author's last name is among
// the catalog's authors (when an author is given), and an EPUB exists.
func (c *Client) Find(ctx context.Context, title, author string) (Match, bool) {
	key := squash(title) + "|" + surname(author)
	if len(squash(title)) < 3 {
		return Match{}, false
	}
	c.mu.Lock()
	if v, ok := c.cache[key]; ok && time.Since(v.at) < cacheFor {
		c.mu.Unlock()
		return v.m, v.ok
	}
	down := time.Since(c.failedAt) < backoff // it did not answer a moment ago: no page waits for it again yet
	c.mu.Unlock()
	var m Match
	var ok bool
	var err error
	if down {
		err = errors.New("the search service failed a moment ago")
	} else {
		sctx, scancel := context.WithTimeout(ctx, 5*time.Second) // a service that is down must not hold the page for its whole 25 s
		m, ok, err = c.search(sctx, title, author)
		scancel()
	}
	gerr := err
	if err != nil {
		c.warmMirror()
	}
	if err != nil { // the catalog on a mirror says the same (with its own time: the search service may have used up this one)
		mctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
		defer cancel()
		if mm, mok, merr := c.olFind(mctx, title, author); merr == nil && mok {
			m, ok, err = mm, true, nil
		} else if mm, mok, merr := c.mirrorFind(mctx, title, author); merr == nil {
			m, ok, err = mm, mok, nil
		}
	}
	c.mu.Lock()
	if err == nil { // an error (the service down) is not remembered as "no free copy", only as "not now"
		c.cache[key] = cached{m, ok, time.Now()}
	} else if !down {
		c.failedAt = time.Now()
		c.lastErr = err.Error()
	}
	if gerr != nil && !down { // the search service failed even though the mirror answered: remember it for the bug log and the wait
		c.failedAt, c.lastErr = time.Now(), gerr.Error()
	}
	c.mu.Unlock()
	return m, ok
}

// Cached is what Find would answer without asking anyone: known says whether it is already known, so a page can show the answer at once
// when it is and ask in the background when it is not.
func (c *Client) Cached(title, author string) (m Match, ok, known bool) {
	key := squash(title) + "|" + surname(author)
	if len(squash(title)) < 3 {
		return Match{}, false, true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, found := c.cache[key]; found && time.Since(v.at) < cacheFor {
		return v.m, v.ok, true
	}
	return Match{}, false, false
}

func (c *Client) search(ctx context.Context, title, author string) (Match, bool, error) {
	q := strings.TrimSpace(title + " " + author)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+"/books/?languages=en&search="+url.QueryEscape(q), nil)
	if err != nil {
		return Match{}, false, err
	}
	req.Header.Set("User-Agent", "NovelCheck")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return Match{}, false, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Match{}, false, fmt.Errorf("gutendex answered %d", res.StatusCode)
	}
	var out struct {
		Results []result `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&out); err != nil {
		return Match{}, false, err
	}
	want := surname(author)
	for _, r := range out.Results {
		epub := r.Formats["application/epub+zip"]
		if epub == "" || !titleAgrees(r.Title, title) {
			continue
		}
		names := make([]string, 0, len(r.Authors))
		hit := want == ""
		for _, a := range r.Authors {
			names = append(names, a.Name)
			hit = hit || surname(a.Name) == want
		}
		if hit {
			return Match{ID: r.ID, Title: r.Title, Author: strings.Join(names, " & "), EPUB: epub}, true, nil
		}
	}
	return Match{}, false, nil
}

// Fetch downloads the book's EPUB (from where the search said, or else from a Project Gutenberg mirror), refusing anything that is
// not an EPUB (a zip) or is too big.
func (c *Client) Fetch(ctx context.Context, m Match) ([]byte, error) {
	// Under the 100 seconds a tunnel such as Cloudflare's waits for an answer, both tries together.
	ctx, cancel := context.WithTimeout(ctx, downloadLimit)
	defer cancel()
	data, err := c.fetchOne(ctx, m.EPUB)
	if err != nil && m.ID > 0 && m.EPUB != c.epubURL(m.ID) {
		if d2, err2 := c.fetchOne(ctx, c.epubURL(m.ID)); err2 == nil {
			return d2, nil
		}
	}
	return data, err
}

func (c *Client) fetchOne(ctx context.Context, addr string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NovelCheck")
	slow := *c.HTTP // a book from a slow mirror takes longer than a search may: only ctx limits the download
	slow.Timeout = 0
	res, err := slow.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the free library answered %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxBytes {
		return nil, errors.New("that file is too large to be an e-book")
	}
	if len(data) < 4 || string(data[:2]) != "PK" {
		return nil, errors.New("what came back is not an e-book")
	}
	return data, nil
}

// Agree says whether a catalog's book (its title and author) is the asked-for one: the title is the same or the asked one followed by a
// subtitle, and the asked author's last name is among the catalog's authors (when an author was asked for).
func Agree(catTitle, catAuthor, title, author string) bool {
	if !titleAgrees(catTitle, title) {
		return false
	}
	want := surname(author)
	if want == "" {
		return true
	}
	for _, a := range strings.Split(catAuthor, "&") {
		if surname(a) == want {
			return true
		}
	}
	return false
}

// Status says whether the service answered last time ("" when it never failed), for the bug log.
func (c *Client) Status() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lastErr == "" {
		return ""
	}
	return c.failedAt.UTC().Format("2006-01-02 15:04") + " UTC: " + c.lastErr
}
