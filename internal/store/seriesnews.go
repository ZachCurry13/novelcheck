package store

import "time"

// SeriesRead is a series someone finished a book of, with the highest number they finished.
type SeriesRead struct {
	Series string  `db:"series"`
	Index  float64 `db:"idx"`
}

// SeriesFinished lists the series someone finished a book of in the last three years, most recent first.
func (s *Store) SeriesFinished(userID int64, limit int) []SeriesRead {
	var out []SeriesRead
	_ = s.DB.Select(&out, `SELECT b.series AS series, MAX(b.series_index) AS idx FROM queue_items q JOIN books b ON b.id = q.book_id
		WHERE q.user_id = ? AND q.status = 'finished' AND b.series != '' AND q.updated_at >= datetime('now', '-3 years')
		GROUP BY lower(b.series) ORDER BY MAX(q.updated_at) DESC LIMIT ?`, userID, limit)
	return out
}

// SeriesDue reports whether a series wasn't looked up at Hardcover in the last week, and notes that it is now.
func (s *Store) SeriesDue(name string, now time.Time) bool {
	var at int64
	if s.DB.Get(&at, `SELECT checked_at FROM series_checked WHERE name = ?`, name) == nil && now.Unix()-at < 7*86400 {
		return false
	}
	_, _ = s.DB.Exec(`INSERT OR REPLACE INTO series_checked (name, checked_at) VALUES (?, ?)`, name, now.Unix())
	return true
}

// SeriesAlerted reports whether someone was already told about a series' book, and notes it if not.
func (s *Store) SeriesAlerted(userID int64, series, title string) bool {
	res, err := s.DB.Exec(`INSERT OR IGNORE INTO series_alerts (user_id, series, title, at) VALUES (?, ?, ?, ?)`, userID, series, title, time.Now().Unix())
	if err != nil {
		return true
	}
	n, _ := res.RowsAffected()
	return n == 0
}

// SeriesReaders are the family members (not friends' accounts) who finished a book of a series.
func (s *Store) SeriesReaders() []int64 {
	var ids []int64
	_ = s.DB.Select(&ids, `SELECT DISTINCT q.user_id FROM queue_items q JOIN books b ON b.id = q.book_id JOIN users u ON u.id = q.user_id
		WHERE q.status = 'finished' AND b.series != '' AND u.role != ?`, RoleFriend)
	return ids
}
