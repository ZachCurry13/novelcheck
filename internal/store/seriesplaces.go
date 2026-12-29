package store

import (
	"slices"
	"strings"
)

// SettleSeries goes over what someone else's list of a series (from Hardcover) says of the books that are here, before the
// missing ones are added. It remembers where a book of the library stands in the series when Calibre has it in another one, and
// a book that was only looked up gets its English title, or becomes the library's when it is that one.
func (s *Store) SettleSeries(series, author string, entries []SeriesFill) {
	if len(entries) == 0 {
		return
	}
	_, _ = s.DB.Exec(`DELETE FROM series_places WHERE series = ?`, series)
	for _, e := range entries {
		own := int64(0)
		if e.Title != "" {
			own = s.MatchBook(e.Title, author)
		}
		b, err := s.BookByID(own, nil)
		if err != nil || !s.Owned(own) || author != "" && squash(lastName(b.Author)) != squash(lastName(author)) {
			own = 0
		} else if !slices.Equal(seriesKey(b.Series), seriesKey(series)) {
			_, _ = s.DB.Exec(`INSERT OR IGNORE INTO series_places (series, book_id, series_index) VALUES (?, ?, ?)`, series, own, e.Position)
		}
		s.settleLooked(series, e, own)
	}
}

// settleLooked puts right the books that were looked up for a place of a series; own is the library's book there (0: none).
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
		case own > 0:
			_, _ = s.MergeKeeping(own, l.ID, own)
		case english:
		case e.Title != "":
			if id, err := s.RenameBook(l.ID, e.Title, l.Author); err == nil { // what was found under the other title is looked for again
				_, _ = s.DB.Exec(`UPDATE books SET cover_url = CASE WHEN ?1 != '' THEN ?1 ELSE cover_url END, blurb = '', hc_rated_at = 0,
					status = CASE WHEN analysis_model LIKE 'manual:%' THEN status ELSE 'pending' END WHERE id = ?2`, e.CoverURL, id)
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
