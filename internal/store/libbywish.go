package store

import "time"

// OpenWish is a wish still waiting, for the library check.
type OpenWish struct {
	ID     int64  `db:"id"`
	BookID int64  `db:"book_id"`
	Title  string `db:"title"`
	Author string `db:"author"`
	Format string `db:"format"`
}

// WishesWaiting lists someone's wishes still waiting (wanted or approved), oldest first.
func (s *Store) WishesWaiting(userID int64, limit int) []OpenWish {
	var out []OpenWish
	_ = s.DB.Select(&out, `SELECT w.id, w.book_id, b.title, b.author, w.format FROM wishlist w JOIN books b ON b.id = w.book_id
		WHERE w.user_id = ? AND w.status IN ('wanted', 'approved') ORDER BY w.created_at LIMIT ?`, userID, limit)
	return out
}

// WishAlertDue reports whether a wish wasn't told about in the last two weeks.
func (s *Store) WishAlertDue(wishID int64, now time.Time) bool {
	var at int64
	return s.DB.Get(&at, `SELECT at FROM libby_wish_alerts WHERE wish_id = ?`, wishID) != nil || now.Unix()-at >= 14*86400
}

// NoteWishAlert remembers that a wish was told about now.
func (s *Store) NoteWishAlert(wishID int64, now time.Time) {
	_, _ = s.DB.Exec(`INSERT OR REPLACE INTO libby_wish_alerts (wish_id, at) VALUES (?, ?)`, wishID, now.Unix())
}
