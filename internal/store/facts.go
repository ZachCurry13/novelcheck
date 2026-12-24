package store

import (
	"encoding/json"
	"strings"
	"time"
)

// KeySmartRead: "true" has NovelCheck read books for the smart library in the background (off until an admin
// turns it on; it uses only AIs on the family's own computers).
const KeySmartRead = "smart_read"

func init() { Defaults[KeySmartRead] = "" }

// BookFacts is what is known about a read (or measured) book.
type BookFacts struct {
	BookID    int64   `db:"book_id" json:"book_id"`
	Words     int     `db:"words" json:"words"`
	Grade     float64 `db:"grade" json:"grade"`
	Parts     int     `db:"parts" json:"parts"`
	DoneAt    int64   `db:"done_at" json:"done_at"`
	Model     string  `db:"model" json:"model"`
	Error     string  `db:"error" json:"error"`
	Questions string  `db:"questions" json:"-"`
}

// BookPart is one read part.
type BookPart struct {
	Idx    int     `db:"idx"`
	Words  int     `db:"words"`
	From   float64 `db:"from_pct"`
	To     float64 `db:"to_pct"`
	Label  string  `db:"label"`
	Recap  string  `db:"recap"`
	People string  `db:"people"`
	Themes string  `db:"themes"`
	Heavy  string  `db:"heavy"`
	When   string  `db:"when_key"`
	Why    string  `db:"why"` // why it has no recap, or no themes (no recap and no reason: it is asked for again)
}

// What Why can say.
const (
	NoUse      = "unusable answer" // whatever the AI said about it was no use
	NoAnswer   = "no answer"       // the connection broke at it each time
	NotTheBook = "not the book"    // the end of the file, not read: a sample of another book or the like
)

// Facts is a book's facts (ok false: nothing known yet).
func (s *Store) Facts(bookID int64) (BookFacts, bool) {
	var f BookFacts
	err := s.DB.Get(&f, `SELECT book_id, words, grade, parts, done_at, model, error, questions FROM book_facts WHERE book_id = ?`, bookID)
	return f, err == nil
}

// SaveMeasure keeps a book's word count and reading level.
func (s *Store) SaveMeasure(bookID int64, words int, grade float64) {
	_, _ = s.DB.Exec(`INSERT INTO book_facts (book_id, words, grade) VALUES (?, ?, ?)
		ON CONFLICT (book_id) DO UPDATE SET words = excluded.words, grade = excluded.grade`, bookID, words, grade)
}

// SavePart stores a read part.
func (s *Store) SavePart(bookID int64, p BookPart) error {
	_, err := s.DB.Exec(`INSERT OR REPLACE INTO book_parts (book_id, idx, words, from_pct, to_pct, label, recap, people, themes, heavy, when_key, why)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, bookID, p.Idx, p.Words, p.From, p.To, p.Label, p.Recap, p.People, p.Themes, p.Heavy, p.When, p.Why)
	return err
}

// BookParts are a book's read parts in order.
func (s *Store) BookParts(bookID int64) []BookPart {
	var out []BookPart
	_ = s.DB.Select(&out, `SELECT idx, words, from_pct, to_pct, label, recap, people, themes, heavy, when_key, why FROM book_parts WHERE book_id = ? ORDER BY idx`, bookID)
	return out
}

// FinishFacts marks a book read in this many parts and records each theme's share. Parts past those, from an earlier reading
// that cut the book differently, go.
func (s *Store) FinishFacts(bookID int64, parts int, model string, shares map[string]float64) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM book_themes WHERE book_id = ?`, bookID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM book_parts WHERE book_id = ? AND idx >= ?`, bookID, parts); err != nil {
		return err
	}
	for k, v := range shares {
		if _, err := tx.Exec(`INSERT INTO book_themes (book_id, theme, share) VALUES (?, ?, ?)`, bookID, k, v); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO book_facts (book_id, parts, done_at, model, error) VALUES (?, ?, ?, ?, '')
		ON CONFLICT (book_id) DO UPDATE SET parts = excluded.parts, done_at = excluded.done_at, model = excluded.model, error = ''`,
		bookID, parts, time.Now().Unix(), model); err != nil {
		return err
	}
	return tx.Commit()
}

// FactsError notes why a book couldn't be read, so it isn't tried again and again.
func (s *Store) FactsError(bookID int64, msg string) {
	_, _ = s.DB.Exec(`INSERT INTO book_facts (book_id, error) VALUES (?, ?) ON CONFLICT (book_id) DO UPDATE SET error = excluded.error`, bookID, msg)
}

// RetryFacts has another go at what couldn't be read. It runs at every start, so after every update: what was wrong may be
// fixed, the file may be back, or another model does better. The parts that were read are kept. A part that broke the
// connection each time is left alone in a book that is otherwise read: a router that blocks a sentence in it would do so
// again, and then keep the server from the AI for a while.
func (s *Store) RetryFacts() {
	_, _ = s.DB.Exec(`UPDATE book_parts SET why = '' WHERE recap = '' AND (why = ? OR book_id IN (SELECT book_id FROM book_facts WHERE error != ''))`, NoUse)
	_, _ = s.DB.Exec(`UPDATE book_facts SET error = '' WHERE error != ''`)
}

// SaveQuestions keeps a book's discussion questions (JSON).
func (s *Store) SaveQuestions(bookID int64, qs []string) {
	raw, _ := json.Marshal(qs)
	_, _ = s.DB.Exec(`UPDATE book_facts SET questions = ? WHERE book_id = ?`, string(raw), bookID)
}

// ThemeShares are a read book's themes (empty when it hasn't been read).
func (s *Store) ThemeShares(bookID int64) map[string]float64 {
	var rows []struct {
		Theme string  `db:"theme"`
		Share float64 `db:"share"`
	}
	_ = s.DB.Select(&rows, `SELECT theme, share FROM book_themes WHERE book_id = ?`, bookID)
	out := make(map[string]float64, len(rows))
	for _, r := range rows {
		out[r.Theme] = r.Share
	}
	return out
}

// ThemeBooks are the books where a theme is at least minShare of the book, most first.
func (s *Store) ThemeBooks(theme string, minShare float64, limit int) []int64 {
	var ids []int64
	_ = s.DB.Select(&ids, `SELECT book_id FROM book_themes WHERE theme = ? AND share >= ? ORDER BY share DESC, book_id LIMIT ?`, theme, minShare, limit)
	return ids
}

// ThemeCounts is how many read books have at least minShare of each theme.
func (s *Store) ThemeCounts(minShare float64) map[string]int {
	var rows []struct {
		Theme string `db:"theme"`
		N     int    `db:"n"`
	}
	_ = s.DB.Select(&rows, `SELECT theme, COUNT(*) AS n FROM book_themes WHERE share >= ? GROUP BY theme`, minShare)
	out := map[string]int{}
	for _, r := range rows {
		out[r.Theme] = r.N
	}
	return out
}

// ReadProgressCounts: books read for the smart library, and how many could still be (Calibre EPUBs).
func (s *Store) ReadProgressCounts() (read, failed, total int) {
	_ = s.DB.Get(&read, `SELECT COUNT(*) FROM book_facts WHERE done_at > 0`)
	_ = s.DB.Get(&failed, `SELECT COUNT(*) FROM book_facts WHERE done_at = 0 AND error != ''`)
	_ = s.DB.Get(&total, `SELECT COUNT(DISTINCT cb.book_id) FROM catalog_books cb JOIN catalogs c ON c.id = cb.catalog_id WHERE c.source = 'calibre' AND lower(cb.format) = 'epub'`)
	return
}

// toRead are the books the smart library still has to read: never read, or with a part to ask for again. Those that 2.1.103
// left out are such parts: it kept no reason.
const toRead = ` FROM catalog_books cb JOIN catalogs c ON c.id = cb.catalog_id LEFT JOIN book_facts f ON f.book_id = cb.book_id
	WHERE c.source = 'calibre' AND lower(cb.format) = 'epub' AND COALESCE(f.error, '') = '' AND (COALESCE(f.done_at, 0) = 0
		OR EXISTS (SELECT 1 FROM book_parts p WHERE p.book_id = cb.book_id AND p.recap = '' AND p.why = ''))`

// NextToRead is the next book for the smart library: ones on someone's Nightstand first, then the newest.
func (s *Store) NextToRead() (int64, bool) {
	var id int64
	err := s.DB.Get(&id, `SELECT cb.book_id`+toRead+`
		ORDER BY EXISTS (SELECT 1 FROM queue_items q WHERE q.book_id = cb.book_id AND q.status IN ('reading', 'queued')) DESC, cb.added_at DESC, cb.book_id DESC LIMIT 1`)
	return id, err == nil
}

// SearchParts finds read books whose recaps or people mention every word; more mentions rank higher.
func (s *Store) SearchParts(words []string, limit int) []int64 {
	if len(words) == 0 {
		return nil
	}
	var where, score []string
	var args, sargs []any
	for _, w := range words {
		like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(w) + "%"
		where = append(where, `EXISTS (SELECT 1 FROM book_parts p WHERE p.book_id = f.book_id AND (p.recap LIKE ? ESCAPE '\' OR p.people LIKE ? ESCAPE '\'))`)
		args = append(args, like, like)
		score = append(score, `(SELECT COUNT(*) FROM book_parts p WHERE p.book_id = f.book_id AND p.recap LIKE ? ESCAPE '\')`)
		sargs = append(sargs, like)
	}
	var ids []int64
	q := `SELECT f.book_id FROM book_facts f WHERE f.done_at > 0 AND ` + strings.Join(where, " AND ") +
		` ORDER BY ` + strings.Join(score, " + ") + ` DESC LIMIT ?`
	all := append(append(args, sargs...), limit)
	_ = s.DB.Select(&ids, q, all...)
	return ids
}

// ReadingSpeed is someone's words a minute from their measured reading of books whose length is known (fallback
// without at least half an hour of it).
func (s *Store) ReadingSpeed(userID int64, fallback int) int {
	var r struct {
		Words float64 `db:"words"`
		Secs  float64 `db:"secs"`
	}
	_ = s.DB.Get(&r, `SELECT COALESCE(SUM((x.to_pct - x.from_pct) * f.words), 0) AS words, COALESCE(SUM(x.seconds), 0) AS secs
		FROM reading_sessions x JOIN book_facts f ON f.book_id = x.book_id
		WHERE x.user_id = ? AND f.words > 0 AND x.to_pct > x.from_pct`, userID)
	if r.Secs < 1800 {
		return fallback
	}
	if wpm := int(r.Words / (r.Secs / 60)); wpm >= 80 && wpm <= 800 {
		return wpm
	}
	return fallback
}

// CountToRead is how many books the smart library has not read yet (the same books NextToRead walks through).
func (s *Store) CountToRead() int {
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(DISTINCT cb.book_id)`+toRead)
	return n
}
