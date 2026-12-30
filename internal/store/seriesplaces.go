package store

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/titles"
)

// SettleSeries goes over what someone else's list of a series (from Hardcover) says of the books that are here, before the
// missing ones are added. It remembers where a book stands in the series when it is filed in another one, and a book that was only
// looked up gets its English title, or is joined with the one that has it.
func (s *Store) SettleSeries(series, author string, entries []SeriesFill) {
	if len(entries) == 0 {
		return
	}
	_, _ = s.DB.Exec(`DELETE FROM series_places WHERE series = ?`, series)
	for _, e := range entries {
		own := s.listedBook(series, author, e)
		if b, err := s.BookByID(own, nil); err == nil {
			// A library book's series may be one that was only written here, which the next reading of Calibre empties: where the
			// number is the list's, the place is kept as well. Another number in this series is Calibre's own.
			other := !slices.Equal(seriesKey(b.Series), seriesKey(series))
			if in := s.Owned(own); in && (other || b.SeriesIndex == e.Position) || !in && b.Series != "" { // AddSeriesBooks fills in the rest
				s.placeIn(series, own, e.Position)
			}
		}
		s.settleLooked(series, e, own)
	}
}

// listedBook is the book here that an entry of such a list means, one from the library first (0: none). The list may have the
// series in front of the title where Calibre hasn't ("Tidewater: The Lost Logs: Low Water").
func (s *Store) listedBook(series, author string, e SeriesFill) (found int64) {
	if strings.TrimSpace(e.Title) == "" {
		return 0
	}
	for _, title := range []string{e.Title, titles.WithoutSeries(e.Title, series, e.Position)} {
		b, err := s.BookByID(s.MatchBook(title, author), nil)
		if err != nil || author != "" && squash(lastName(b.Author)) != squash(lastName(author)) {
			continue
		}
		if s.Owned(b.ID) {
			return b.ID
		}
		found = cmp.Or(found, b.ID)
	}
	return found
}

// placeIn remembers where someone else's list has a book. One that was only looked up keeps its place that way when it comes
// into the library and Calibre has no series for it.
func (s *Store) placeIn(series string, book int64, at float64) {
	_, _ = s.DB.Exec(`INSERT OR IGNORE INTO series_places (series, book_id, series_index) VALUES (?, ?, ?)`, series, book, at)
}

// settleLooked puts right the books that were looked up for a place of a series; own is the book with its English title (0: none).
func (s *Store) settleLooked(series string, e SeriesFill, own int64) {
	var looked []struct {
		ID     int64  `db:"id"`
		Title  string `db:"title"`
		Author string `db:"author"`
		Wanted bool   `db:"wanted"`
	}
	_ = s.DB.Select(&looked, `SELECT b.id, b.title, b.author, EXISTS (SELECT 1 FROM queue_items q WHERE q.book_id = b.id) OR EXISTS (SELECT 1 FROM wishlist w WHERE w.book_id = b.id) AS wanted
		FROM books b WHERE LOWER(b.series) = LOWER(?) AND b.series_index = ? AND NOT `+ownedCond+`
		AND EXISTS (SELECT 1 FROM catalog_books cb WHERE cb.book_id = b.id AND cb.path LIKE '`+seriesPath+`%')`, series, e.Position)
	for _, l := range looked {
		is := func(title string) bool { return NormKey(title, "") == NormKey(l.Title, "") }
		switch english := is(e.Title); {
		case !english && !slices.ContainsFunc(e.Foreign, is): // another book, or named by hand
		case own > 0 && own != l.ID:
			_, _ = s.MergeKeeping(own, l.ID, own)
		case english:
		case e.Title != "":
			if id, err := s.RenameBook(l.ID, e.Title, l.Author); err == nil { // what was found under the other title is looked for again
				s.placeIn(series, id, e.Position)
				_ = s.LookAgain(id, true)
				_, _ = s.DB.Exec(`UPDATE books SET cover_url = ?1 WHERE id = ?2 AND ?1 != ''`, e.CoverURL, id)
			}
		case !l.Wanted:
			_, _ = s.DB.Exec(`DELETE FROM catalog_books WHERE book_id = ? AND path LIKE '`+seriesPath+`%'`, l.ID)
			_, _ = s.DB.Exec(`DELETE FROM books WHERE id = ? AND `+looseBooks, l.ID)
		}
	}
}

// placesIn are the books that stand in a series by such a list alone, with their numbers.
func (s *Store) placesIn(series string) map[int64]float64 {
	var rows []struct {
		Book  int64   `db:"book_id"`
		Index float64 `db:"series_index"`
	}
	_ = s.DB.Select(&rows, `SELECT book_id, series_index FROM series_places WHERE series = ?`, strings.TrimSpace(series))
	out := map[int64]float64{}
	for _, r := range rows {
		out[r.Book] = r.Index
	}
	return out
}
