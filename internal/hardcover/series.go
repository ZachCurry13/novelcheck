package hardcover

import (
	"cmp"
	"context"
	"encoding/json"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// SeriesEntry is one book of a series, as Hardcover lists it.
type SeriesEntry struct {
	Position float64
	Title    string // "" = it only exists in other languages
	Author   string
	CoverURL string
	Year     int
	Released string   // the day it came out ("" = only the year is known, or nothing)
	Foreign  []string // what the book at this position is called in other languages
}

// seriesRow is a book at a position of a series in Hardcover's answer.
type seriesRow struct {
	Position float64 `json:"position"`
	Book     struct {
		Title        string          `json:"title"`
		Year         int             `json:"release_year"`
		Released     string          `json:"release_date"`
		Image        json.RawMessage `json:"cached_image"`
		Contributors json.RawMessage `json:"cached_contributors"`
		English      []edition       `json:"english"` // the most read first
		Foreign      []edition       `json:"foreign"`
		Unmarked     []edition       `json:"unmarked"` // nobody said in which language
	} `json:"book"`
}

type edition struct {
	Title string          `json:"title"`
	Image json.RawMessage `json:"cached_image"`
}

// authors are the people on the book, the first one the author.
func (r *seriesRow) authors() (names []string) {
	var people []struct {
		Author struct {
			Name string `json:"name"`
		} `json:"author"`
	}
	_ = json.Unmarshal(r.Book.Contributors, &people)
	for _, p := range people {
		names = append(names, p.Author.Name)
	}
	return names
}

func imageURL(raw json.RawMessage) string {
	var img struct {
		URL string `json:"url"`
	}
	_ = json.Unmarshal(raw, &img)
	return img.URL
}

// SeriesBooks lists a series' books in order (one per position, the most read book, no box sets or merged duplicates), under
// their English titles. Only a series of that very name counts (ignoring case and punctuation), and only when a book in it is by
// author, so another writer's series of the same name is never taken for it. author "" = not known.
func (c *Client) SeriesBooks(ctx context.Context, name, author string) ([]SeriesEntry, error) {
	ids, err := c.searchIDs(ctx, "Series", name, 10)
	if err != nil || ids == "" {
		return nil, err
	}
	type series struct {
		ID    int         `json:"id"`
		Name  string      `json:"name"`
		Books []seriesRow `json:"book_series"`
	}
	ask := func(ids, one, editions string) (found []series, err error) {
		var d struct {
			Series []series `json:"series"`
		}
		err = c.do(ctx, `query { series(where: {id: {_in: [`+ids+`]}}) { id name
	  book_series(`+one+`order_by: [{position: asc}, {book: {users_count: desc}}],
	    where: {position: {_is_null: false}, book: {compilation: {_eq: false}, canonical_id: {_is_null: true}}}) {
	    position book { title release_year release_date cached_image cached_contributors `+editions+` } } } }`, &d)
		return d.Series, err
	}
	list, err := ask(ids, "distinct_on: position, ", "")
	if err != nil {
		return nil, err
	}
	var best series
	for _, found := range list {
		if store.NormKey(found.Name, "") != store.NormKey(name, "") {
			continue
		}
		by := author == ""
		found.Books = slices.DeleteFunc(found.Books, func(b seriesRow) bool { return b.Position <= 0 || strings.TrimSpace(b.Book.Title) == "" })
		for _, b := range found.Books {
			by = by || slices.ContainsFunc(b.authors(), func(n string) bool { return store.NormKey("", n) == store.NormKey("", author) })
		}
		if by && len(found.Books) > len(best.Books) {
			best = found
		}
	}
	if len(best.Books) == 0 {
		return nil, nil
	}
	// The title is that of one edition, in any language, and some translations are books of their own.
	more, err := ask(strconv.Itoa(best.ID), "limit: 400, ", `english: editions(where: {language: {code3: {_eq: "eng"}}}, order_by: {users_count: desc}, limit: 10) { title cached_image }
	      foreign: editions(where: {language: {code3: {_neq: "eng"}}}, order_by: {users_count: desc}, limit: 20) { title }
	      unmarked: editions(where: {language_id: {_is_null: true}}, order_by: {users_count: desc}, limit: 10) { title }`)
	last := best.Books[len(best.Books)-1].Position
	if err != nil {
		log.Printf("hardcover: the languages of a series' books: %v", err)
	} else if len(more) == 1 && slices.ContainsFunc(more[0].Books, func(b seriesRow) bool { return b.Position == last }) { // not cut short
		best = more[0]
	}
	return inEnglish(best.Books), nil
}

// inEnglish makes one entry for each position: the most read book there is in English.
func inEnglish(rows []seriesRow) (out []SeriesEntry) {
	for i := range rows {
		r := &rows[i]
		if r.Position <= 0 || strings.TrimSpace(r.Book.Title) == "" {
			continue
		}
		if len(out) == 0 || out[len(out)-1].Position != r.Position {
			out = append(out, SeriesEntry{Position: r.Position})
		}
		e, title, cover := &out[len(out)-1], strings.TrimSpace(r.Book.Title), imageURL(r.Book.Image)
		for _, f := range r.Book.Foreign {
			e.Foreign = append(e.Foreign, strings.TrimSpace(f.Title))
		}
		same := func(x edition) bool { return store.NormKey(x.Title, "") == store.NormKey(title, "") }
		switch en := r.Book.English; {
		case len(en) > 0 && !slices.ContainsFunc(en, func(x edition) bool { return alike(x.Title, title) }):
			e.Foreign = append(e.Foreign, title)
			title, cover = strings.TrimSpace(en[0].Title), cmp.Or(imageURL(en[0].Image), cover)
		case len(en) == 0 && slices.ContainsFunc(r.Book.Foreign, same) && !slices.ContainsFunc(r.Book.Unmarked, same):
			title = ""
		}
		if e.Title != "" || title == "" {
			continue
		}
		e.Title, e.CoverURL, e.Year = title, cover, r.Book.Year
		if _, err := time.Parse(time.DateOnly, r.Book.Released); err == nil {
			e.Released = r.Book.Released
		}
		if names := r.authors(); len(names) > 0 {
			e.Author = names[0]
		}
	}
	return out
}

// alike says whether one title is the other, or has all of its words in a row ("The Lost Logs: Salt Letters").
func alike(a, b string) bool {
	words := func(t string) string {
		return " " + strings.Join(strings.FieldsFunc(strings.ToLower(t), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }), " ") + " "
	}
	x, y := words(a), words(b)
	return strings.Contains(x, y) || strings.Contains(y, x)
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
