package store

import "time"

// Sharing a reading profile with the family. It is private until the person
// (or, for a kid, a parent) turns it on; "current" separately shows what they
// are reading right now.

// Sharing is who may look at someone's reading stats.
type Sharing struct {
	Profile bool `json:"profile"`
	Current bool `json:"current"`
}

func (s *Store) SharingOf(userID int64) Sharing {
	var sh struct {
		Profile bool `db:"share_profile"`
		Current bool `db:"share_current"`
	}
	_ = s.DB.Get(&sh, `SELECT share_profile, share_current FROM users WHERE id = ?`, userID)
	return Sharing{Profile: sh.Profile, Current: sh.Profile && sh.Current}
}

func (s *Store) SetSharing(userID int64, sh Sharing) error {
	_, err := s.DB.Exec(`UPDATE users SET share_profile = ?, share_current = ? WHERE id = ?`, sh.Profile, sh.Profile && sh.Current, userID)
	return err
}

// ReaderRow is a person on the Readers page.
type ReaderRow struct {
	ID       int64  `db:"id" json:"id"`
	Username string `db:"username" json:"username"`
	Role     string `db:"role" json:"role"`
	AgeLevel int    `db:"age_level" json:"age_level"`
	Shared   bool   `db:"share_profile" json:"shared"` // false for a kid a parent is looking at
	Current  bool   `db:"share_current" json:"-"`
}

// SharingReaders lists the people someone may look at: everyone who shares,
// and, for a parent, their kids whether or not they share.
func (s *Store) SharingReaders(viewerID int64, withKids bool) []ReaderRow {
	out := []ReaderRow{}
	_ = s.DB.Select(&out, `SELECT id, username, role, age_level, share_profile, share_current FROM users
		WHERE id != ? AND (share_profile = 1 OR (? AND role = 'restricted')) ORDER BY username COLLATE NOCASE`, viewerID, withKids)
	return out
}

// ReadingSecondsSince is how long someone read since a time (Unix seconds).
func (s *Store) ReadingSecondsSince(userID, from int64) int64 {
	var n int64
	_ = s.DB.Get(&n, `SELECT COALESCE((SELECT SUM(seconds) FROM reading_hours WHERE user_id = ? AND hour >= ?), 0) +
		COALESCE((SELECT SUM(seconds) FROM reading_sessions WHERE user_id = ? AND started_at >= ? AND `+notKOReader+`), 0)`, userID, from, userID, from)
	return n
}

// FinishedSince is how many books someone finished since the start of a day where they are (Unix seconds), the ones Reading
// stats counts: on KOReader, in NovelCheck's reader, on a known day of an imported list, Hardcover, an Xteink or "I read this".
func (s *Store) FinishedSince(userID, from int64) int {
	day := time.Unix(from+13*3600, 0).UTC().Format("2006-01-02") // that day's date, for a midnight anywhere from UTC-10 to UTC+13
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(*) FROM (
		SELECT COALESCE('b' || book_id, lower(title)) FROM koreader_books WHERE user_id = ? AND ignored = 0 AND percent >= ? AND last_open >= ?
		UNION SELECT 'b' || book_id FROM reading_sessions WHERE user_id = ? AND book_id IS NOT NULL AND to_pct >= ? AND ended_at >= ? AND `+notKOReader+`
		UNION SELECT 'b' || book_id FROM imported_reads WHERE user_id = ? AND finished >= ?
		UNION SELECT COALESCE('b' || book_id, lower(title)) FROM hardcover_books WHERE user_id = ? AND status = 3 AND finished_at >= ?)`,
		userID, FinishedAt, from, userID, FinishedAt, from, userID, day, userID, day)
	return n
}

// NowReading is the library book someone read last and has not finished, when that was within the last two weeks (0: none).
func (s *Store) NowReading(userID int64) (bookID int64, p Progress) {
	since := time.Now().Add(-14 * 24 * time.Hour).Unix()
	for id, x := range s.ReadingProgress(userID) {
		if x.Percent < FinishedAt && x.At >= since && x.At > p.At {
			bookID, p = id, x
		}
	}
	var r struct { // NovelCheck's own reader syncs its place only for some files; its sittings are all here
		BookID  int64   `db:"book_id"`
		Percent float64 `db:"to_pct"`
		At      int64   `db:"ended_at"`
	}
	if s.DB.Get(&r, `SELECT book_id, to_pct, ended_at FROM reading_sessions WHERE user_id = ? AND source = 'app' AND book_id IS NOT NULL AND to_pct < ?
		ORDER BY ended_at DESC LIMIT 1`, userID, FinishedAt) == nil && r.At >= since && r.At > p.At {
		return r.BookID, Progress{Percent: r.Percent, Device: "NovelCheck reader", At: r.At}
	}
	return bookID, p
}
