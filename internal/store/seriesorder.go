package store

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Series that belong together: "Tidewater", "Tidewater: The Lost Logs" with the novellas, "Tidewater Reborn" with what came after.
// They are one list in the order to read them. Each series keeps the order of its numbers, and they are fitted together by the
// days the books came out.

var (
	otherForm  = wordSet("graphic", "manga", "comic", "comics", "edition", "editions", "abridged", "coloring") // the same story once more
	seriesWord = wordSet("series", "saga", "trilogy", "quartet", "cycle", "novels", "books")
	brackets   = regexp.MustCompile(`[(\[][^)\]]*[)\]]`)
)

// seriesKey is a series' name for comparing: the words without an article in front, what stands in brackets, and "Series",
// "Trilogy" or the like at the end. It is empty for one that has nothing to do with others.
func seriesKey(name string) []string {
	if slices.ContainsFunc(wordsOf(name), func(w string) bool { return otherForm[w] }) {
		return nil
	}
	ws := wordsOf(brackets.ReplaceAllString(name, " "))
	if len(ws) > 1 && articles[ws[0]] {
		ws = ws[1:]
	}
	if len(ws) > 1 && seriesWord[ws[len(ws)-1]] {
		ws = ws[:len(ws)-1]
	}
	return ws
}

// seriesFamilies finds, for each series' name in small letters, the series that belong with it, itself among them. The first is
// the one the others are named after. Only series that share an author belong together.
func (s *Store) seriesFamilies() map[string]*[]string {
	type series struct {
		Name    string `db:"name"`
		Authors string `db:"authors"`
		key     []string
	}
	var rows []series
	_ = s.DB.Select(&rows, `SELECT MIN(name) AS name, GROUP_CONCAT(author, ' & ') AS authors FROM
		(SELECT MIN(series) AS name, author FROM books WHERE series != '' GROUP BY LOWER(series), author) GROUP BY LOWER(name)`)
	for i := range rows {
		rows[i].key = seriesKey(rows[i].Name)
	}
	slices.SortFunc(rows, func(a, b series) int {
		return cmp.Or(cmp.Compare(len(a.key), len(b.key)), cmp.Compare(len(a.Name), len(b.Name)), strings.Compare(a.Name, b.Name))
	})
	type family struct {
		names *[]string
		first wordBook // for its authors
	}
	out, byKey := make(map[string]*[]string, len(rows)), map[string][]family{}
	for _, r := range rows {
		key, people := r.key, namesOf(r.Authors)
		var names *[]string
		for n := 1; n <= len(key) && names == nil; n++ {
			for _, f := range byKey[strings.Join(key[:n], " ")] {
				if f.first.by(people) {
					names = f.names
				}
			}
		}
		if names == nil {
			names = &[]string{}
			if len(key) > 0 {
				k := strings.Join(key, " ")
				byKey[k] = append(byKey[k], family{names, wordBook{people: people}})
			}
		}
		*names = append(*names, r.Name)
		out[strings.ToLower(r.Name)] = names
	}
	return out
}

// SeriesInOrder returns the books of a series and of those that belong with it, in the order to read them, with the viewer's
// status (see SeriesBooks), and the name of the series the others are named after.
func (s *Store) SeriesInOrder(name string, u *User) (string, []SeriesBook, error) {
	name = strings.TrimSpace(name)
	names := []string{name}
	if family := s.seriesFamilies()[strings.ToLower(name)]; family != nil {
		names = *family
	}
	first := ""
	var lists, loose [][]SeriesBook
	at := map[string]int{} // two names of one series ("The Tide" and "The Tide Trilogy") have their numbers in common
	for _, n := range names {
		books, err := s.SeriesBooks(n, u)
		if err != nil {
			return name, nil, err
		}
		if len(books) == 0 { // nothing of it that the viewer may see: its name isn't told either
			continue
		}
		first = cmp.Or(first, n)
		for i := range books {
			books[i].Side = sideOf(first, n)
			books[i].Place = placeOf(books[i].Side, books[i].SeriesIndex)
		}
		numbered := books
		if i := slices.IndexFunc(books, func(b SeriesBook) bool { return b.SeriesIndex == 0 }); i >= 0 { // they come last
			numbered = slices.Clip(books[:i])
			for _, b := range books[i:] {
				loose = append(loose, []SeriesBook{b})
			}
		}
		k := strings.Join(seriesKey(n), " ")
		if i, ok := at[k]; ok {
			lists[i] = append(lists[i], numbered...)
			slices.SortStableFunc(lists[i], func(a, b SeriesBook) int { return cmp.Compare(a.SeriesIndex, b.SeriesIndex) })
			continue
		}
		at[k] = len(lists)
		lists = append(lists, numbered)
	}
	return cmp.Or(first, name), byDay(append(lists, loose...)), nil
}

// byDay fits lists of books together by the days the books came out, each in its own order. A day later than the next book's is
// that of a later edition, so the next one's counts. The first list is the main series: everything starts with its first book,
// and it goes first when none of its days is known. Any other list without days goes last.
func byDay(lists [][]SeriesBook) []SeriesBook {
	total := 0
	for n, l := range lists {
		for i := len(l) - 2; i >= 0; i-- {
			if next := l[i+1].Published; next != "" && (l[i].Published == "" || next < l[i].Published) {
				l[i].Published = next
			}
		}
		last := "~" // after every day
		if n == 0 {
			last = ""
		}
		for i := range l {
			l[i].Published = cmp.Or(l[i].Published, last)
			last = l[i].Published
		}
		if n == 0 && len(l) > 0 {
			l[0].Published = ""
		}
		total += len(l)
	}
	out := make([]SeriesBook, 0, total)
	for len(out) < total {
		best := -1
		for i, l := range lists {
			if len(l) > 0 && (best < 0 || l[0].Published < lists[best][0].Published) {
				best = i
			}
		}
		out = append(out, lists[best][0])
		lists[best] = lists[best][1:]
	}
	return out
}

// sideOf is what a series is called beside the one it is named after: "The Lost Logs", or "" for that one itself.
func sideOf(first, series string) string {
	if slices.Equal(seriesKey(series), seriesKey(first)) {
		return ""
	}
	if n := len(first); len(series) > n && strings.EqualFold(series[:n], first) {
		return strings.TrimLeft(series[n:], " :,–—-")
	}
	return series
}

// placeOf is a book's place in the list: "#4", or "The Lost Logs #2".
func placeOf(side string, index float64) string {
	if index > 0 {
		side += " #" + strconv.FormatFloat(index, 'f', -1, 64)
	}
	return strings.TrimSpace(side)
}

// ReleasedInSeries keeps the days a series' books came out, as someone else's list has them (from Hardcover).
func (s *Store) ReleasedInSeries(series string, entries []SeriesFill) {
	for _, e := range entries {
		if e.Released != "" {
			_, _ = s.DB.Exec(`UPDATE books SET hc_released = ? WHERE LOWER(series) = LOWER(?) AND series_index = ?`, e.Released, series, e.Position)
		}
	}
}
