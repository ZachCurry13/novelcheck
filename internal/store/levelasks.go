package store

import "fmt"

// "Was the spice level right?": what a parent is asked about a book they have read. The answers (SaveFeedback) tell how far the AI
// can be trusted; they don't change the book.

// LevelAsk is a book to ask about, with the level the AI gave it.
type LevelAsk struct {
	ID     int64  `db:"id" json:"id"`
	Title  string `db:"title" json:"title"`
	Author string `db:"author" json:"author"`
	Level  int    `db:"spice_level" json:"level"`
}

// levelOpen: the level of book b is the AI's, and person ?1 has neither answered nor skipped the question.
const levelOpen = `b.spice_level IS NOT NULL AND COALESCE(b.analysis_model, '') NOT LIKE 'manual:%'
	AND NOT EXISTS (SELECT 1 FROM rating_feedback f WHERE f.book_id = b.id AND f.user_id = ?1)
	AND NOT EXISTS (SELECT 1 FROM inbox_snooze z WHERE z.user_id = ?1 AND z.item = 'level:' || b.id)`

// LevelsToAsk are the books a parent finished on or after a day ("" = whenever, also when nobody knows the day), the newest first.
func (s *Store) LevelsToAsk(u *User, since string, n int) []LevelAsk {
	out := []LevelAsk{}
	if u.CanManage() {
		_ = s.DB.Select(&out, `SELECT b.id, b.title, b.author, b.spice_level FROM books b
			JOIN (SELECT book_id, MAX(day) AS day FROM books_read WHERE user_id = ?1 GROUP BY book_id) r ON r.book_id = b.id
			WHERE r.day >= ?2 AND `+levelOpen+` ORDER BY r.day DESC, b.id DESC LIMIT ?3`, u.ID, since, n)
	}
	return out
}

// LevelToAsk is the question about one book, nil when this person isn't asked.
func (s *Store) LevelToAsk(u *User, bookID int64) *LevelAsk {
	var a LevelAsk
	if !u.CanManage() || s.DB.Get(&a, `SELECT b.id, b.title, b.author, b.spice_level FROM books b WHERE b.id = ?2 AND `+levelOpen, u.ID, bookID) != nil {
		return nil
	}
	return &a
}

// SkipLevel has a person never asked about a book again.
func (s *Store) SkipLevel(userID, bookID int64) error {
	return s.Snooze(userID, fmt.Sprintf("level:%d", bookID), 100*365)
}
