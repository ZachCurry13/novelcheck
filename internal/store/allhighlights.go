package store

import "strings"

// BookHighlight is a highlight with the book it is from.
type BookHighlight struct {
	Highlight
	BookID int64  `db:"book_id" json:"book_id"`
	Title  string `db:"title" json:"title"`
	Author string `db:"author" json:"author"`
}

// AllHighlights lists someone's highlights across their books, newest first; q (optional) keeps the ones whose
// words, note, book title or author contain it.
func (s *Store) AllHighlights(userID int64, q string, limit int) []BookHighlight {
	out := []BookHighlight{}
	like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.TrimSpace(q)) + "%"
	_ = s.DB.Select(&out, `SELECT h.key, h.text, h.note, h.chapter, h.page, h.taken_at, h.device, h.book_id, b.title, b.author
		FROM book_highlights h JOIN books b ON b.id = h.book_id
		WHERE h.user_id = ? AND (? = '%%' OR h.text LIKE ? ESCAPE '\' OR h.note LIKE ? ESCAPE '\' OR b.title LIKE ? ESCAPE '\' OR b.author LIKE ? ESCAPE '\')
		ORDER BY h.taken_at DESC, h.created_at DESC LIMIT ?`, userID, like, like, like, like, like, limit)
	return out
}
