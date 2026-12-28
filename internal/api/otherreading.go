package api

import (
	"slices"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/readlog"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Reading outside KOReader for the Reading stats page: in NovelCheck's own reader and on an Xteink. KOReader's statistics
// come by the hour with the pages turned; these are sittings, and from an Xteink often only a day's total.

// What a row of hours lacks: its fifth value, both added up when it lacks both. A row with four values has the hour and the pages, as KOReader's do.
const (
	rowNoPages = 1 // a sitting on an Xteink, or one in NovelCheck's reader without a page turned
	rowNoClock = 2 // only a day's total: it stands at noon UTC of the reader's own day
)

// finish is when a book was finished, by the clock or only by the day (YYYY-MM-DD).
type finish struct {
	at int64
	on string
}

func (f finish) unix() int64 {
	if t, err := time.Parse("2006-01-02", f.on); err == nil {
		return t.Unix() + 12*3600
	}
	return f.at
}

// readBook is one book of the stats: KOReader's, NovelCheck's reader's, an Xteink's, or read in several of them.
type readBook struct {
	store.KOReaderBook
	done *finish // nil: only KOReader knows the book, and its last hour is the end; or it isn't finished
}

// allReading is everything someone read: KOReader's books and hours together with the sittings in NovelCheck's reader and on
// an Xteink. A book read in both is one book. Rows are [hour, place of the book in the list, seconds, pages, what it lacks].
func (s *Server) allReading(userID int64) ([]readBook, [][]int64) {
	ko, _ := s.Store.KOReaderBooks(userID, 5000)
	hours, _ := s.Store.ReadingHours(userID, maxStatHours)
	sittings, _ := s.Store.OtherSittings(userID, 0, time.Now().AddDate(1, 0, 0).Unix())

	books := make([]readBook, len(ko))
	byFile, byID, byTitle := map[[3]string]int{}, map[int64]int{}, map[string]int{}
	know := func(i int) { // of several files of a book, the one opened last stands for it
		b := books[i]
		if _, ok := byTitle[titleKey(b.Title)]; !ok {
			byTitle[titleKey(b.Title)] = i
		}
		if b.BookID != nil {
			if _, ok := byID[*b.BookID]; !ok {
				byID[*b.BookID] = i
			}
		}
	}
	for i, b := range ko {
		books[i].KOReaderBook = b
		byFile[[3]string{b.Title, b.Authors, b.MD5}] = i
		know(i)
	}
	rows := make([][]int64, 0, len(hours)+len(sittings))
	last := map[int]int64{} // KOReader's last hour with a book
	for _, h := range hours {
		if i, ok := byFile[[3]string{h.Title, h.Authors, h.MD5}]; ok {
			rows = append(rows, []int64{h.Hour, int64(i), h.Seconds, int64(h.Pages)})
			last[i] = max(last[i], h.Hour)
		}
	}
	s.countPages(userID, sittings)
	parts := map[int][]store.ReadingSession{}
	for _, r := range sittings {
		i, ok := -1, false
		if r.BookID != nil {
			i, ok = byID[*r.BookID]
		}
		if !ok {
			i, ok = byTitle[titleKey(r.Title)]
			ok = ok && (r.BookID == nil || books[i].BookID == nil) // two books of the library may share a title
		}
		if !ok {
			i = len(books)
			books = append(books, readBook{KOReaderBook: store.KOReaderBook{Title: r.Title, Authors: r.Authors, BookID: r.BookID}})
			know(i)
		} else if books[i].BookID == nil && r.BookID != nil { // KOReader's copy was never matched to the library
			books[i].BookID = r.BookID
			know(i)
		}
		parts[i] = append(parts[i], r)
		rows = append(rows, hourRows(r, int64(i))...)
	}
	if len(parts) > 0 {
		places := s.Store.ReadingProgress(userID)
		for i, list := range parts {
			addSittings(&books[i], list, places, last[i])
		}
	}
	slices.SortStableFunc(rows, func(a, b []int64) int { return int(a[0] - b[0]) })
	first := map[int]int64{}
	for _, r := range rows {
		if _, ok := first[int(r[1])]; !ok {
			first[int(r[1])] = r[0]
		}
	}
	read := s.Store.BooksRead(userID)
	for i := range books {
		if b := &books[i]; b.BookID != nil {
			day, ok := read[*b.BookID]
			b.agree(day, ok, first[i], last[i])
		}
	}
	return books, rows
}

// agree takes over what every other page says of a book (store.BooksRead): that it is read, though its place stops before the
// end (a sample of the next book follows, or the person said so), on which day, or that it isn't. first and last are its first
// hour and KOReader's last one; a day from before the first is from an earlier reading.
func (b *readBook) agree(day string, read bool, first, last int64) {
	const slack = 36 * 3600 // a day's noon against a clock time, anywhere on earth
	if !read {
		b.Percent, b.done = min(b.Percent, store.FinishedAt-0.01), nil
		return
	}
	end := finish{on: day}
	if day == "" || end.unix() <= first-slack {
		return
	}
	if b.Percent >= store.FinishedAt {
		at := max(last, 0)
		if b.done != nil {
			at = b.done.unix()
		} else if at == 0 {
			at = b.LastOpen
		}
		if d := end.unix() - at; max(d, -d) <= slack {
			return // the same, and by the clock
		}
	}
	b.Percent, b.done = 1, &end
}

// addSittings puts what was read of a book outside KOReader (oldest first) into its totals, its place and its end. lastHour
// is KOReader's last hour with it (0: none).
func addSittings(b *readBook, list []store.ReadingSession, places map[int64]store.Progress, lastHour int64) {
	if b.Percent >= store.FinishedAt { // on KOReader; what was read since is another reading
		if b.done = &(finish{at: lastHour}); lastHour == 0 {
			b.done.at = b.LastOpen
		}
	}
	for _, r := range list {
		if r.ToPct >= store.FinishedAt && (b.done == nil || r.EndedAt > b.done.unix()) {
			b.done = &finish{at: r.EndedAt}
		}
	}
	place := store.Progress{Percent: b.Percent, At: lastHour}
	if b.BookID != nil {
		if p := places[*b.BookID]; p.At >= place.At && p.Device != "Hardcover" { // Hardcover's finished books come with their own day
			place = p
		}
	}
	for _, r := range list {
		b.ReadSeconds += r.Seconds
		b.LastOpen = max(b.LastOpen, r.EndedAt)
		if r.ToPct > 0 && r.EndedAt >= place.At {
			place = store.Progress{Percent: r.ToPct, At: r.EndedAt}
		}
	}
	if b.done == nil && place.Percent >= store.FinishedAt {
		b.done = &finish{at: place.At}
	}
	if b.Percent = place.Percent; b.done != nil { // reading it again doesn't undo the finish
		b.Percent = 1
	}
}

// countPages adds the pages to what was read on an Xteink, which counts only the time (see readlog.Pages).
func (s *Server) countPages(userID int64, list []store.ReadingSession) {
	if !slices.ContainsFunc(list, func(r store.ReadingSession) bool { return r.Source == store.XteinkSource }) {
		return
	}
	now := time.Now().AddDate(1, 0, 0).Unix()
	all, _ := s.Store.OtherSittings(userID, 0, now)
	marks, _ := s.Store.ReadingMarks(userID, 0, now)
	names := s.Store.XteinkNames(userID)
	pages := readlog.Pages(all, marks, func(d string) bool { return names[strings.ToLower(d)] }, func(id int64) int { return s.Store.BookPages(userID, id) })
	for i, r := range list {
		if n := pages[r.SID]; r.Source == store.XteinkSource && n > 0 {
			list[i].Pages, list[i].About = n, true
		}
	}
}

func titleKey(t string) string { return strings.ToLower(strings.TrimSpace(t)) }

// hourRows spreads a sitting over the hours it ran through.
func hourRows(r store.ReadingSession, book int64) [][]int64 {
	if r.WholeDay {
		lacks := int64(rowNoClock)
		if r.Pages == 0 {
			lacks |= rowNoPages
		}
		return [][]int64{{finish{on: r.Day()}.unix(), book, r.Seconds, int64(r.Pages), lacks}}
	}
	row := func(hour, sec, pages int64) []int64 {
		if r.Pages == 0 {
			return []int64{hour, book, sec, 0, rowNoPages}
		}
		return []int64{hour, book, sec, pages}
	}
	var out [][]int64
	length, sec, pages := max(r.EndedAt-r.StartedAt, 1), r.Seconds, int64(r.Pages)
	for h := r.StartedAt / 3600 * 3600; ; h += 3600 {
		if h+3600 >= r.EndedAt { // the last hour takes what rounding left over
			return append(out, row(h, sec, pages))
		}
		part := h + 3600 - max(r.StartedAt, h)
		s, p := r.Seconds*part/length, int64(r.Pages)*part/length
		out = append(out, row(h, s, p))
		sec, pages = sec-s, pages-p
	}
}
