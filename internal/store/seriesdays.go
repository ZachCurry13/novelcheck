package store

import (
	"cmp"
	"strings"
	"time"
)

// The days books came out, which the books of series that belong together are put in order by (byDay). Calibre often has only the
// year, or the day of a later edition, so Hardcover's come first.

// ReleasedInSeries keeps the days a series' books came out, as someone else's list has them (from Hardcover).
func (s *Store) ReleasedInSeries(series string, entries []SeriesFill) {
	for _, e := range entries {
		if e.Released != "" {
			_, _ = s.DB.Exec(`UPDATE books SET hc_released = ?1 WHERE (LOWER(series) = LOWER(?2) AND series_index = ?3
				OR id IN (SELECT book_id FROM series_places WHERE series = ?2 AND series_index = ?3)) AND (LENGTH(hc_released) < 10 OR LENGTH(?1) = 10)`,
				e.Released, series, e.Position)
		}
	}
}

// DaysToCheck lists books of the library that are in a series and have no day from Hardcover yet, by their number there.
func (s *Store) DaysToCheck(limit int) (ids []int) {
	_ = s.DB.Select(&ids, `SELECT DISTINCT b.hc_id FROM books b WHERE b.hc_id > 0 AND b.series != '' AND LENGTH(b.hc_released) < 10 AND `+ownedCond+` LIMIT ?`, limit)
	return ids
}

// SaveDays keeps the days books came out, by their number at Hardcover.
func (s *Store) SaveDays(days map[int]string) {
	for id, day := range days {
		_, _ = s.DB.Exec(`UPDATE books SET hc_released = ? WHERE hc_id = ?`, day, id)
	}
}

// dayOut is the day a book came out, by Hardcover or else by Calibre when that is a day of the same year. January 1 mostly stands
// for a year alone, and that counts as September: a novella mostly comes out shortly before the next novel.
func dayOut(hardcover, calibre string) string {
	real := func(d string) bool { return len(d) == 10 && !strings.HasSuffix(d, "-01-01") }
	switch year := cmp.Or(hardcover, calibre); {
	case real(hardcover):
		return hardcover
	case real(calibre) && strings.HasPrefix(calibre, year[:min(4, len(year))]):
		return calibre
	case len(year) >= 4:
		return year[:4] + "-09"
	}
	return ""
}

const notHere = "Not in your library"

// missing is what is said of a book of a series that isn't in the library: when it comes out, if that is still ahead.
func missing(released string, now time.Time) string {
	if day, err := time.Parse(time.DateOnly, released); err == nil && day.After(now) {
		return "Comes out " + day.Format("January 2, 2006")
	}
	if len(released) == 4 && released > now.Format("2006") {
		return "Comes out in " + released
	}
	return notHere
}
