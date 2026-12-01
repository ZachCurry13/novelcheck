package freebooks

import (
	"compress/gzip"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// When Gutendex (the search service) or gutenberg.org is down, books are found in Project Gutenberg's own catalog file and fetched from
// one of its public mirrors (they carry the same books). The catalog is one download of a few MB, kept a day in memory.
const (
	defaultMirror = "https://aleph.pglaf.org"
	catalogFor    = 24 * time.Hour
	pageSize      = 32
)

type mirrorBook struct {
	ID                                   int
	Title, Author, Subjects, Bookshelves string
}

type mirrorCatalog struct {
	at    time.Time
	books []mirrorBook
}

var years = regexp.MustCompile(`,?\s*\d{3,4}\??\s*-\s*\d{0,4}\??$|,?\s*\d{3,4}\??$`)

// loadMirror gives the catalog, fetching it in the background when it is not here yet (a few MB: the first caller may time out
// while it arrives, the next finds it ready).
func (c *Client) loadMirror(ctx context.Context) (*mirrorCatalog, error) {
	c.mu.Lock()
	if m := c.mirror; m != nil && time.Since(m.at) < catalogFor {
		c.mu.Unlock()
		return m, nil
	}
	if c.loading == nil {
		done := make(chan struct{})
		c.loading = done
		go func() {
			bg, cancel := context.WithTimeout(context.Background(), 15*time.Minute) // the public mirrors are slow for everyone but their mirrors
			defer cancel()
			m, err := c.fetchMirror(bg)
			c.mu.Lock()
			if err == nil {
				c.mirror = m
			}
			c.mirrorErr = err
			c.loading = nil
			c.mu.Unlock()
			close(done)
		}()
	}
	done := c.loading
	c.mu.Unlock()
	select {
	case <-done:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.mirror == nil {
		return nil, c.mirrorErr
	}
	return c.mirror, nil
}

func (c *Client) fetchMirror(ctx context.Context) (*mirrorCatalog, error) {
	base := c.Mirror
	if base == "" {
		base = defaultMirror
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/cache/epub/feeds/pg_catalog.csv.gz", nil)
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
		return nil, fmt.Errorf("the mirror answered %d", res.StatusCode)
	}
	zr, err := gzip.NewReader(io.LimitReader(res.Body, 40<<20))
	if err != nil {
		return nil, err
	}
	rd := csv.NewReader(zr)
	rd.FieldsPerRecord = -1
	head, err := rd.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimPrefix(h, "\ufeff")] = i
	}
	get := func(rec []string, name string) string {
		if i, ok := col[name]; ok && i < len(rec) {
			return rec[i]
		}
		return ""
	}
	out := &mirrorCatalog{at: time.Now()}
	for {
		rec, err := rd.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		id, err := strconv.Atoi(get(rec, "Text#"))
		if err != nil || get(rec, "Type") != "Text" || get(rec, "Language") != "en" {
			continue
		}
		var names []string
		for _, a := range strings.Split(get(rec, "Authors"), ";") {
			if a = strings.TrimSpace(years.ReplaceAllString(strings.TrimSpace(a), "")); a != "" {
				names = append(names, a)
			}
		}
		out.books = append(out.books, mirrorBook{ID: id, Title: strings.TrimSpace(get(rec, "Title")), Author: strings.Join(names, " & "),
			Subjects: strings.ToLower(get(rec, "Subjects")), Bookshelves: strings.ToLower(get(rec, "Bookshelves"))})
	}
	return out, nil
}

func (c *Client) epubURL(id int) string {
	base := c.Mirror
	if base == "" {
		base = defaultMirror
	}
	return fmt.Sprintf("%s/cache/epub/%d/pg%d.epub", base, id, id)
}

// mirrorList searches the catalog the way List does: by words in the title or author, or by subject.
func (c *Client) mirrorList(ctx context.Context, query, topic string, page int) (Page, error) {
	m, err := c.loadMirror(ctx)
	if err != nil {
		return Page{}, err
	}
	words := strings.Fields(squashWords(query))
	topic = strings.ToLower(strings.TrimSpace(topic))
	var hits []mirrorBook
	for _, b := range m.books {
		hay := squashWords(b.Title + " " + b.Author)
		ok := true
		for _, w := range words {
			ok = ok && strings.Contains(hay, w)
		}
		if topic != "" && len(words) == 0 {
			ok = strings.Contains(b.Bookshelves, topic) || strings.Contains(b.Subjects, topic)
		}
		if ok && (len(words) > 0 || topic != "") {
			hits = append(hits, b)
		}
	}
	if len(words) > 0 { // titles that start with the words come first, then shorter titles
		q := strings.Join(words, " ")
		sort.SliceStable(hits, func(i, j int) bool {
			pi, pj := strings.HasPrefix(squashWords(hits[i].Title), q), strings.HasPrefix(squashWords(hits[j].Title), q)
			if pi != pj {
				return pi
			}
			return len(hits[i].Title) < len(hits[j].Title)
		})
	}
	if page < 1 {
		page = 1
	}
	from := (page - 1) * pageSize
	p := Page{Items: []Item{}}
	if from < len(hits) {
		to := min(from+pageSize, len(hits))
		for _, b := range hits[from:to] {
			p.Items = append(p.Items, Item{ID: b.ID, Title: b.Title, Author: b.Author})
		}
		p.More = to < len(hits)
	}
	return p, nil
}

// mirrorFind is Find's answer from the catalog: a book whose title agrees and whose author's last name is among the authors.
func (c *Client) mirrorFind(ctx context.Context, title, author string) (Match, bool, error) {
	m, err := c.loadMirror(ctx)
	if err != nil {
		return Match{}, false, err
	}
	want := surname(author)
	for _, b := range m.books {
		if !titleAgrees(b.Title, title) {
			continue
		}
		hit := want == ""
		for _, a := range strings.Split(b.Author, "&") {
			hit = hit || surname(a) == want
		}
		if hit {
			return Match{ID: b.ID, Title: b.Title, Author: b.Author, EPUB: c.epubURL(b.ID)}, true, nil
		}
	}
	return Match{}, false, nil
}

func squashWords(s string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		if r >= 'A' && r <= 'Z' {
			return r + 32
		}
		if r > 127 {
			return r
		}
		return ' '
	}, s)), " ")
}

// Open Library knows which of its books are on Project Gutenberg (id_project_gutenberg) and answers in a second, so it is the first
// stand-in for the search service; the catalog file is the second (complete, but its mirror is slow to download from).
type olDoc struct {
	Title   string   `json:"title"`
	Authors []string `json:"author_name"`
	IDs     []string `json:"id_project_gutenberg"`
}

func (c *Client) olSearch(ctx context.Context, q, sortBy string, offset int) ([]olDoc, int, error) {
	base := c.OL
	if base == "" {
		base = "https://openlibrary.org"
	}
	addr := base + "/search.json?fields=title,author_name,id_project_gutenberg&limit=" + strconv.Itoa(pageSize) + "&offset=" + strconv.Itoa(offset) + "&q=" + url.QueryEscape(q)
	if sortBy != "" {
		addr += "&sort=" + sortBy
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "NovelCheck")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("open library answered %d", res.StatusCode)
	}
	var out struct {
		Docs  []olDoc `json:"docs"`
		Found int     `json:"numFound"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&out); err != nil {
		return nil, 0, err
	}
	return out.Docs, out.Found, nil
}

func firstID(d olDoc) int {
	for _, s := range d.IDs {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			return n
		}
	}
	return 0
}

// olFind is Find's answer from Open Library: a book on Project Gutenberg whose title agrees and whose author's last name matches.
func (c *Client) olFind(ctx context.Context, title, author string) (Match, bool, error) {
	docs, _, err := c.olSearch(ctx, strings.TrimSpace(title+" "+author), "", 0)
	if err != nil {
		return Match{}, false, err
	}
	want := surname(author)
	for _, d := range docs {
		id := firstID(d)
		if id == 0 || !titleAgrees(d.Title, title) {
			continue
		}
		hit := want == ""
		for _, a := range d.Authors {
			hit = hit || surname(a) == want
		}
		if hit {
			return Match{ID: id, Title: d.Title, Author: strings.Join(d.Authors, " & "), EPUB: c.epubURL(id)}, true, nil
		}
	}
	return Match{}, false, nil
}

// olList is List's answer from Open Library: a typed search, or a subject (its books that are on Project Gutenberg, English, the most
// published first). An empty answer is an answer: nothing on Project Gutenberg matches.
func (c *Client) olList(ctx context.Context, query, topic string, page int) (Page, error) {
	q, sortBy := strings.TrimSpace(query), ""
	if q == "" {
		q, sortBy = `subject:"`+strings.ReplaceAll(strings.TrimSpace(topic), `"`, "")+`" AND id_project_gutenberg:[* TO *] AND language:eng`, "editions"
	}
	if page < 1 {
		page = 1
	}
	docs, found, err := c.olSearch(ctx, q, sortBy, (page-1)*pageSize)
	if err != nil {
		return Page{}, err
	}
	p := Page{Items: []Item{}, More: found > page*pageSize && sortBy != ""}
	for _, d := range docs {
		if id := firstID(d); id > 0 {
			p.Items = append(p.Items, Item{ID: id, Title: d.Title, Author: strings.Join(d.Authors, " & ")})
		}
	}
	return p, nil
}

// warmMirror starts the catalog download in the background (when it is not here), so a list for a subject is ready the next time.
func (c *Client) warmMirror() {
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	_, _ = c.loadMirror(gone)
}
