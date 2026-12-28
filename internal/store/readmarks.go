package store

import "time"

// Which books someone has read, and when they finished them, for every page that asks. The answer is the view books_read
// (internal/db/views.go): it joins the person's own word, imported lists, their readers, the Nightstand and Hardcover.

// haveRead picks the books someone has read (the argument is their id).
const haveRead = `b.id IN (SELECT book_id FROM books_read WHERE user_id = ?)`

// BooksRead is every book someone has read, with the last day they finished it ("" when nobody knows it).
func (s *Store) BooksRead(userID int64) map[int64]string {
	var rows []struct {
		Book int64  `db:"book_id"`
		Day  string `db:"day"`
	}
	_ = s.DB.Select(&rows, `SELECT book_id, MAX(day) AS day FROM books_read WHERE user_id = ? GROUP BY book_id`, userID)
	out := make(map[int64]string, len(rows))
	for _, r := range rows {
		out[r.Book] = r.Day
	}
	return out
}

// HasRead reports whether someone has read a book.
func (s *Store) HasRead(userID, bookID int64) bool {
	var yes bool
	_ = s.DB.Get(&yes, `SELECT EXISTS (SELECT 1 FROM books_read WHERE user_id = ? AND book_id = ?)`, userID, bookID)
	return yes
}

// FinishedOn is the last day someone finished a book ("" when they haven't, or nobody knows the day).
func (s *Store) FinishedOn(userID, bookID int64) string {
	var day string
	_ = s.DB.Get(&day, `SELECT COALESCE(MAX(day), '') FROM books_read WHERE user_id = ? AND book_id = ?`, userID, bookID)
	return day
}

// LastReadDay is the last day a book was read for a minute or more, as far as the reading log knows ("" when it doesn't).
func (s *Store) LastReadDay(userID, bookID int64) string {
	var day string
	_ = s.DB.Get(&day, `SELECT COALESCE(date(MAX(ended_at), 'unixepoch', 'localtime'), '') FROM reading_sessions
		WHERE user_id = ? AND book_id = ? AND seconds >= 60`, userID, bookID)
	return day
}

// SetFinishedOn records that the person finished a book on a day (YYYY-MM-DD), whatever a reader or a list said. "" says they
// haven't read it: the record goes (with the pages, stars and format a list brought), a finished book on the Nightstand is one
// to read again, and what readers and Hardcover say of it no longer counts, until they read it after this.
func (s *Store) SetFinishedOn(userID, bookID int64, day string) error {
	if day != "" {
		if _, err := s.DB.Exec(`DELETE FROM not_read WHERE user_id = ? AND book_id = ?`, userID, bookID); err != nil {
			return err
		}
		_, err := s.DB.Exec(`INSERT INTO imported_reads (user_id, book_id, finished, set_at) VALUES (?, ?, ?, ?)
			ON CONFLICT(user_id, book_id) DO UPDATE SET finished = excluded.finished, by_device = 0, set_at = excluded.set_at`, userID, bookID, day, time.Now().Unix())
		return err
	}
	if _, err := s.DB.Exec(`INSERT OR REPLACE INTO not_read (user_id, book_id, at) VALUES (?, ?, ?)`, userID, bookID, time.Now().Unix()); err != nil {
		return err
	}
	if _, err := s.DB.Exec(`DELETE FROM imported_reads WHERE user_id = ? AND book_id = ?`, userID, bookID); err != nil {
		return err
	}
	_, err := s.DB.Exec(`UPDATE queue_items SET status = 'queued', delivery_note = '', updated_at = CURRENT_TIMESTAMP
		WHERE user_id = ? AND book_id = ? AND status = 'finished'`, userID, bookID)
	return err
}

// AtEnd reports whether a place in a book is its end (see the view book_ends).
func (s *Store) AtEnd(bookID int64, percent float64) bool {
	if percent < 0.5 || percent >= FinishedAt { // a sample of the next book can't be half of the file
		return percent >= FinishedAt
	}
	var end float64
	return s.DB.Get(&end, `SELECT pct FROM book_ends WHERE book_id = ?`, bookID) == nil && percent >= end
}
