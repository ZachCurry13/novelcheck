package store

import "time"

// ReallyRead reports whether a book was read for five minutes or more: seconds is what the asking reader says, and any other
// reader's time counts too. An Xteink's own "finished" mark needs it, as people also mark books they never opened there, to
// tidy up.
func (s *Store) ReallyRead(userID, bookID, seconds int64) bool {
	var known int64
	_ = s.DB.Get(&known, `SELECT COALESCE(SUM(seconds), 0) FROM reading_sessions WHERE user_id = ? AND book_id = ?`, userID, bookID)
	return max(seconds, known) >= 300
}

// FinishOnDevice takes a reader's word that a book is finished since day (YYYY-MM-DD, "" when it doesn't say). On the
// Nightstand it moves to finished, unless it was put back there after that day (to read again). With a day it is a book the
// person has read, on the Nightstand or not: a reader forgets a book with its file. What the person or a list said stays, also
// that they haven't read it, until they read it after saying so.
func (s *Store) FinishOnDevice(userID, bookID int64, day string) {
	var no bool
	if s.DB.Get(&no, `SELECT EXISTS (SELECT 1 FROM not_read n WHERE n.user_id = ? AND n.book_id = ? AND NOT EXISTS (SELECT 1 FROM reading_sessions r
		WHERE r.user_id = n.user_id AND r.book_id = n.book_id AND r.ended_at > n.at AND r.seconds >= 60))`, userID, bookID); no {
		return
	}
	_, _ = s.DB.Exec(`UPDATE queue_items SET status = 'finished', updated_at = CURRENT_TIMESTAMP
		WHERE user_id = ? AND book_id = ? AND status IN ('queued', 'reading') AND (? = '' OR date(updated_at, 'localtime') <= ?)`,
		userID, bookID, day, day)
	if _, err := time.Parse("2006-01-02", day); err != nil {
		return
	}
	_, _ = s.DB.Exec(`DELETE FROM not_read WHERE user_id = ? AND book_id = ?`, userID, bookID)
	_, _ = s.DB.Exec(`INSERT INTO imported_reads (user_id, book_id, finished, by_device) VALUES (?, ?, ?, 1)
		ON CONFLICT(user_id, book_id) DO UPDATE SET finished = excluded.finished, by_device = 1 WHERE finished = ''`, userID, bookID, day)
}
