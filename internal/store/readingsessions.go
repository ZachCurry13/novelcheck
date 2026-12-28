package store

import "strings"

// ReadingSession is one sitting with a book for the reading log. Measured ones come from KOReader's page turns or
// NovelCheck's reader; Estimated ones are worked out from two synced places (see the readlog package).
type ReadingSession struct {
	Source    string  `db:"source" json:"source"` // koreader, app, xteink or sync
	SID       string  `db:"sid" json:"-"`
	BookID    *int64  `db:"book_id" json:"book_id"`
	Title     string  `db:"title" json:"title"`
	Authors   string  `db:"authors" json:"authors"`
	Device    string  `db:"device" json:"device"`
	StartedAt int64   `db:"started_at" json:"started_at"`
	EndedAt   int64   `db:"ended_at" json:"ended_at"`
	Seconds   int64   `db:"seconds" json:"seconds"`
	Pages     int     `db:"pages" json:"pages"`
	FromPct   float64 `db:"from_pct" json:"from_pct"`
	ToPct     float64 `db:"to_pct" json:"to_pct"`
	Estimated bool    `db:"-" json:"estimated"`
	WholeDay  bool    `db:"whole_day" json:"whole_day,omitempty"` // a day's total with no clock time (stored at noon)
	About     bool    `db:"-" json:"about,omitempty"`             // the pages are worked out, not counted
}

// ReplaceKOReaderSessions swaps in the sittings read from someone's latest KOReader statistics file (the file holds
// all of them, so nothing is lost by replacing).
func (s *Store) ReplaceKOReaderSessions(userID int64, list []ReadingSession) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM reading_sessions WHERE user_id = ? AND source = 'koreader'`, userID); err != nil {
		return err
	}
	for _, r := range list {
		if _, err := tx.Exec(`INSERT OR REPLACE INTO reading_sessions (user_id, source, sid, book_id, title, authors, device,
			started_at, ended_at, seconds, pages, from_pct, to_pct) VALUES (?, 'koreader', ?, ?, ?, ?, 'KOReader', ?, ?, ?, ?, ?, ?)`,
			userID, r.SID, r.BookID, r.Title, r.Authors, r.StartedAt, r.EndedAt, r.Seconds, r.Pages, r.FromPct, r.ToPct); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SaveAppSession stores (or updates, as it goes on) a sitting in NovelCheck's reader.
func (s *Store) SaveAppSession(userID int64, r ReadingSession) error {
	_, err := s.DB.Exec(`INSERT INTO reading_sessions (user_id, source, sid, book_id, title, authors, device, started_at, ended_at,
		seconds, pages, from_pct, to_pct) VALUES (?, 'app', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, source, sid) DO UPDATE SET ended_at = excluded.ended_at, seconds = excluded.seconds,
			pages = excluded.pages, from_pct = MIN(reading_sessions.from_pct, excluded.from_pct), to_pct = excluded.to_pct`,
		userID, r.SID, r.BookID, r.Title, r.Authors, r.Device, r.StartedAt, r.EndedAt, r.Seconds, r.Pages, r.FromPct, r.ToPct)
	return err
}

const sittingsSQL = `SELECT source, sid, book_id, title, authors, device, started_at, ended_at, seconds, pages, from_pct, to_pct,
	(source = 'xteink' AND sid LIKE 'day:%') AS whole_day
	FROM reading_sessions WHERE user_id = ? AND ended_at >= ? AND started_at < ?`

// ReadingSessions lists someone's measured sittings that ended between from and to (Unix seconds), oldest first.
func (s *Store) ReadingSessions(userID, from, to int64) ([]ReadingSession, error) {
	var out []ReadingSession
	err := s.DB.Select(&out, sittingsSQL+` ORDER BY started_at`, userID, from, to)
	return out, err
}

// notKOReader picks the sittings in NovelCheck's reader and on an Xteink. KOReader's are left out wherever its hours
// (reading_hours) are counted: they are the same reading.
const notKOReader = `source IN ('app', 'xteink')`

// OtherSittings are ReadingSessions without KOReader's.
func (s *Store) OtherSittings(userID, from, to int64) ([]ReadingSession, error) {
	var out []ReadingSession
	err := s.DB.Select(&out, sittingsSQL+` AND `+notKOReader+` ORDER BY started_at`, userID, from, to)
	return out, err
}

// Day is the reader's own day (YYYY-MM-DD) of a whole day's total, "" for a sitting with a clock time.
func (r ReadingSession) Day() string {
	if !r.WholeDay || len(r.SID) < 14 {
		return ""
	}
	return r.SID[4:14] // "day:2026-12-25:b12"
}

// BookPace is how long someone takes for one percent of a book, from their measured sittings with it (0 = unknown).
func (s *Store) BookPace(userID, bookID int64) float64 {
	var r struct {
		Secs float64 `db:"secs"`
		Pct  float64 `db:"pct"`
	}
	_ = s.DB.Get(&r, `SELECT COALESCE(SUM(seconds), 0) AS secs, COALESCE(SUM(to_pct - from_pct), 0) * 100 AS pct
		FROM reading_sessions WHERE user_id = ? AND book_id = ? AND to_pct > from_pct`, userID, bookID)
	if r.Pct < 1 || r.Secs < 300 { // under 1% or 5 minutes of measured reading is too little to go by
		return 0
	}
	return r.Secs / r.Pct
}

// ReadingMark is one synced place.
type ReadingMark struct {
	BookID int64   `db:"book_id"`
	Device string  `db:"device"`
	Pct    float64 `db:"pct"`
	At     int64   `db:"at"`
}

// AddReadingMark remembers a synced place (the same place sent again by that device is skipped).
func (s *Store) AddReadingMark(userID int64, m ReadingMark) {
	if m.Device = strings.TrimSpace(m.Device); len(m.Device) > 60 { // the reader names itself: keep it short
		m.Device = m.Device[:60]
	}
	var last float64
	if s.DB.Get(&last, `SELECT pct FROM reading_marks WHERE user_id = ? AND book_id = ? AND device = ? ORDER BY at DESC LIMIT 1`,
		userID, m.BookID, m.Device) == nil && last == m.Pct {
		return
	}
	_, _ = s.DB.Exec(`INSERT INTO reading_marks (user_id, book_id, device, pct, at) VALUES (?, ?, ?, ?, ?)`,
		userID, m.BookID, m.Device, m.Pct, m.At)
}

// ReadingMarks lists someone's synced places between from and to, with the place just before from for each book
// (so the first reading of the day has a starting point), oldest first.
func (s *Store) ReadingMarks(userID, from, to int64) ([]ReadingMark, error) {
	var out []ReadingMark
	err := s.DB.Select(&out, `SELECT book_id, device, pct, at FROM reading_marks m WHERE user_id = ? AND (
			(at >= ? AND at < ?) OR at = (SELECT MAX(at) FROM reading_marks p WHERE p.user_id = m.user_id AND p.book_id = m.book_id AND p.at < ?))
		ORDER BY at`, userID, from, to, from)
	return out, err
}

// BookPages is the page count of a book as someone's KOReader knows it, else the printed one (0 = unknown).
func (s *Store) BookPages(userID, bookID int64) int {
	var n int
	_ = s.DB.Get(&n, `SELECT COALESCE(MAX(pages), 0) FROM koreader_books WHERE user_id = ? AND book_id = ?`, userID, bookID)
	if n == 0 {
		n = s.BookPrintPages(bookID)
	}
	return n
}

// FinishDays is, for each book someone finished, how many days passed from the first to the last measured sitting
// with it (KOReader's statistics, NovelCheck's reader and an Xteink; books without sittings are left out).
func (s *Store) FinishDays(userID int64) map[int64]int {
	var rows []struct {
		Book int64 `db:"book_id"`
		Span int64 `db:"span"`
	}
	_ = s.DB.Select(&rows, `SELECT r.book_id, MAX(r.ended_at) - MIN(r.started_at) AS span FROM reading_sessions r
		JOIN queue_items q ON q.book_id = r.book_id AND q.user_id = r.user_id AND q.status = 'finished'
		WHERE r.user_id = ? AND r.book_id IS NOT NULL AND r.source IN ('koreader', 'app', 'xteink') GROUP BY r.book_id`, userID)
	out := make(map[int64]int, len(rows))
	for _, r := range rows {
		out[r.Book] = int(r.Span/86400) + 1
	}
	return out
}
