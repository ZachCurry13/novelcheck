package store

import "github.com/zachcurry13/novelcheck/internal/readwise"

// ReadwiseToken is the person's Readwise access token ("" when not connected).
func (s *Store) ReadwiseToken(userID int64) string {
	var t string
	_ = s.DB.Get(&t, `SELECT token FROM readwise_tokens WHERE user_id = ?`, userID)
	return t
}

// SetReadwiseToken saves the token; "" disconnects (and forgets what was sent, so connecting again sends it all).
func (s *Store) SetReadwiseToken(userID int64, token string) error {
	if token == "" {
		_, err := s.DB.Exec(`DELETE FROM readwise_tokens WHERE user_id = ?`, userID)
		_, _ = s.DB.Exec(`DELETE FROM readwise_sent WHERE user_id = ?`, userID)
		return err
	}
	_, err := s.DB.Exec(`INSERT INTO readwise_tokens (user_id, token) VALUES (?, ?) ON CONFLICT(user_id) DO UPDATE SET token = excluded.token`, userID, token)
	return err
}

// UnsentReadwise is a person's highlights not yet sent to Readwise (up to limit), with each one's key to mark after.
type UnsentHighlight struct {
	BookID int64
	Key    string
	Item   readwise.Item
}

func (s *Store) UnsentReadwise(userID int64, limit int) []UnsentHighlight {
	rows, err := s.DB.Queryx(`SELECT h.book_id, h.key, h.text, h.note, h.page, h.taken_at, b.title, COALESCE(b.author, '')
		FROM book_highlights h JOIN books b ON b.id = h.book_id
		WHERE h.user_id = ? AND NOT EXISTS (SELECT 1 FROM readwise_sent r WHERE r.user_id = h.user_id AND r.book_id = h.book_id AND r.key = h.key)
		ORDER BY h.created_at, h.key LIMIT ?`, userID, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []UnsentHighlight
	for rows.Next() {
		var u UnsentHighlight
		var page, taken string
		if rows.Scan(&u.BookID, &u.Key, &u.Item.Text, &u.Item.Note, &page, &taken, &u.Item.Title, &u.Item.Author) != nil {
			continue
		}
		u.Item.SourceType = "novelcheck"
		if len(taken) >= 19 { // "2026-11-12 21:04:11" as Readwise wants it
			u.Item.HighlightAt = taken[:10] + "T" + taken[11:19] + "Z"
		}
		if u.Item.Text == "" { // a note with no passage: Readwise needs some text
			u.Item.Text, u.Item.Note = u.Item.Note, ""
		}
		out = append(out, u)
	}
	return out
}

// MarkReadwiseSent notes that these highlights went to Readwise.
func (s *Store) MarkReadwiseSent(userID int64, sent []UnsentHighlight) {
	for _, u := range sent {
		_, _ = s.DB.Exec(`INSERT OR IGNORE INTO readwise_sent (user_id, book_id, key) VALUES (?, ?, ?)`, userID, u.BookID, u.Key)
	}
}

// CountUnsentReadwise is how many highlights are waiting.
func (s *Store) CountUnsentReadwise(userID int64) int {
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(*) FROM book_highlights h WHERE h.user_id = ? AND NOT EXISTS
		(SELECT 1 FROM readwise_sent r WHERE r.user_id = h.user_id AND r.book_id = h.book_id AND r.key = h.key)`, userID)
	return n
}
