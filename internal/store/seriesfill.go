package store

import (
	"cmp"
	"math"
	"sort"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/titles"
)

// seriesPath starts the path of a book that was looked up only for its series: nobody checked it, so the list of those leaves it out.
const seriesPath = "series:"

// SeriesFill is a book of a series that someone else's list says exists (from Hardcover).
type SeriesFill struct {
	Position float64
	Title    string // "" = it only exists in other languages
	Author   string
	CoverURL string
	Released string   // the day it came out, or only the year ("" = unknown)
	Foreign  []string // what it is called in other languages
}

// SeriesAuthor is the author most of a series' books have here (what the missing ones are filed under).
func (s *Store) SeriesAuthor(series string) string {
	var a string
	_ = s.DB.Get(&a, `SELECT author FROM books WHERE LOWER(series) = LOWER(?) AND author != '' GROUP BY author ORDER BY COUNT(*) DESC LIMIT 1`, series)
	return a
}

// FollowedSeries lists the series someone is reading a book of or has one of on their Nightstand, and those books were looked up
// for before.
func (s *Store) FollowedSeries() (names []string) {
	_ = s.DB.Select(&names, `SELECT DISTINCT b.series FROM queue_items q JOIN books b ON b.id = q.book_id WHERE q.status IN ('queued', 'reading') AND b.series != ''
		UNION SELECT b.series FROM catalog_books cb JOIN books b ON b.id = cb.book_id WHERE cb.path LIKE '`+seriesPath+`%' AND b.series != ''`)
	return names
}

// listed says of a book of a series, by its number and title, whether it is one of these.
func listed(books []SeriesBook) func(series string, index float64, title string) bool {
	type number struct {
		series string
		index  float64
	}
	of := func(series string, index float64) number { return number{strings.Join(seriesKey(series), " "), index} }
	plain := func(title string) string { return squash(dropArticle(titles.Clean(title))) }
	at, named := map[number]bool{}, map[string]bool{}
	for _, b := range books {
		at[of(b.Series, b.SeriesIndex)], named[plain(cmp.Or(b.Short, b.Title))] = true, true
	}
	return func(series string, index float64, title string) bool {
		return at[of(series, index)] || named[plain(titles.WithoutSeries(title, series, index))]
	}
}

// Lacking are the entries of someone else's list of a series that can be added without anyone asking: none of the books here
// (SeriesInOrder) is one of them. Left out are books nobody knows the year of, often only plans, and the halves of a series whose
// novellas are a series of their own here, as such a list has them there as well. Of a series with a great many more books than
// the family has, nothing is added.
func Lacking(series string, entries []SeriesFill, books []SeriesBook) (out []SeriesFill) {
	here, side, mixed := listed(books), false, false
	for _, b := range books {
		mixed = mixed || b.Side != ""
		side = side || b.Side != "" && strings.EqualFold(b.Series, series)
	}
	for _, e := range entries {
		half := e.Position != math.Trunc(e.Position)
		if e.Released != "" && !(half && mixed && !side) && !here(series, e.Position, e.Title) {
			out = append(out, e)
		}
	}
	if len(out) > 20 {
		return nil
	}
	return out
}

// AddSeriesBooks adds the books of a series the family does not have, as looked-up books (not in a library):
// each takes its place in the series, so it shows on the Series page with its number, can be requested, and
// can be found at a Libby library. A book the family already has (under the same number, or under a title
// that matches) is left alone. It says how many were added.
func (s *Store) AddSeriesBooks(series, author string, entries []SeriesFill) (int, error) {
	catID, err := s.EnsureCatalog(LookedUpCatalog, "custom")
	if err != nil {
		return 0, err
	}
	have := map[float64]bool{}
	var idx []float64
	_ = s.DB.Select(&idx, `SELECT series_index FROM books WHERE LOWER(series) = LOWER(?) AND series_index > 0
		UNION SELECT series_index FROM series_places WHERE series = ?`, series, series)
	for _, i := range idx {
		have[i] = true
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Position < entries[j].Position })
	added := 0
	for _, e := range entries {
		if have[e.Position] || strings.TrimSpace(e.Title) == "" {
			continue
		}
		who := author
		if who == "" {
			who = e.Author
		}
		if id := s.listedBook(series, who, e); id > 0 { // already a book here: only its place in the series
			_, _ = s.DB.Exec(`UPDATE books SET series = CASE WHEN series = '' THEN ? ELSE series END,
				series_index = CASE WHEN series_index = 0 THEN ? ELSE series_index END WHERE id = ?`, series, e.Position, id)
			continue
		}
		id, err := s.UpsertBook(e.Title, who, "", "")
		if err != nil {
			continue
		}
		if err := s.AddCopy(catID, id, seriesPath+e.Title, "list", ""); err != nil {
			return added, err
		}
		_, _ = s.DB.Exec(`UPDATE books SET series = ?, series_index = ?, cover_url = CASE WHEN ? != '' THEN ? ELSE cover_url END WHERE id = ?`,
			series, e.Position, e.CoverURL, e.CoverURL, id)
		s.placeIn(series, id, e.Position)
		have[e.Position] = true
		added++
	}
	return added, nil
}

// BookCoverURL is a cover address kept with a book (from the series lookup), or "".
func (s *Store) BookCoverURL(id int64) string {
	var u string
	_ = s.DB.Get(&u, `SELECT cover_url FROM books WHERE id = ?`, id)
	return u
}
