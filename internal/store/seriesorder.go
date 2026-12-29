package store

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/titles"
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

// SeriesSpelled is a series' name as the library writes it, or as it is given when there is no such series here.
func (s *Store) SeriesSpelled(name string) string {
	var names []string
	_ = s.DB.Select(&names, `SELECT MIN(series) FROM books WHERE series != '' GROUP BY LOWER(series) ORDER BY COUNT(*) DESC`)
	key := seriesKey(name)
	if i := slices.IndexFunc(names, func(n string) bool { return len(key) > 0 && slices.Equal(seriesKey(n), key) }); i >= 0 {
		return names[i]
	}
	return name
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
	at := map[string]int{}       // two names of one series ("The Tide" and "The Tide Trilogy") have their numbers in common
	placed := map[int64]string{} // Calibre has it in one of these series, and someone else's list in another
	for _, n := range names {
		for id := range s.placesIn(n) {
			placed[id] = cmp.Or(placed[id], n)
		}
	}
	for _, n := range names {
		books, err := s.SeriesBooks(n, u)
		if err != nil {
			return name, nil, err
		}
		books = slices.DeleteFunc(books, func(b SeriesBook) bool { return cmp.Or(placed[b.ID], n) != n })
		if len(books) == 0 { // nothing of it that the viewer may see: its name isn't told either
			continue
		}
		first = cmp.Or(first, n)
		for i := range books {
			books[i].Side = sideOf(first, n)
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
	name, list := cmp.Or(first, name), byDay(append(lists, loose...))
	mixed := slices.ContainsFunc(list, func(b SeriesBook) bool { return b.Side != "" })
	var owned []SeriesBook
	for i := range list {
		b := &list[i]
		if mixed {
			b.Named = cmp.Or(b.Side, name)
		}
		b.Place, b.Short = placeOf(b.Named, b.SeriesIndex), b.ShortTitle()
		if b.Owned {
			owned = append(owned, *b)
		} else {
			b.Missing = missing(b.Released, time.Now())
		}
	}
	here := listed(owned) // a book that was only looked up and came into the library since, under another title
	list = slices.DeleteFunc(list, func(b SeriesBook) bool { return !b.Owned && b.MyStatus == "" && here(b.Series, b.SeriesIndex, b.Title) })
	SeriesGaps(list) // gives them their numbers
	return name, list, nil
}

// ShortTitle is a book's title without its series in front ("" when it has none there), for lists that name the series beside it.
func (b *Book) ShortTitle() string {
	if t := titles.WithoutSeries(b.Title, b.Series, b.SeriesIndex); t != b.Title {
		return t
	}
	return ""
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
