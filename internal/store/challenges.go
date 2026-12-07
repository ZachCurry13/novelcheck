package store

import (
	"errors"
	"strings"
	"time"
)

// Challenge is a reading challenge: a board of squares, or a family goal.
type Challenge struct {
	ID        int64             `db:"id" json:"id"`
	Name      string            `db:"name" json:"name"`
	Kind      string            `db:"kind" json:"kind"`
	Goal      int               `db:"goal" json:"goal"`
	Unit      string            `db:"unit" json:"unit"`
	Verified  bool              `db:"verified" json:"verified"`
	Starts    string            `db:"starts" json:"starts"`
	Ends      string            `db:"ends" json:"ends"`
	CreatedBy *int64            `db:"created_by" json:"created_by"`
	Squares   []ChallengeSquare `db:"-" json:"squares,omitempty"`
}

// ChallengeSquare is one square of a board.
type ChallengeSquare struct {
	Pos     int    `db:"pos" json:"pos"`
	Prompt  string `db:"prompt" json:"prompt"`
	Rule    string `db:"rule" json:"rule"`
	Meaning string `db:"meaning" json:"meaning"`
	Picks   string `db:"picks" json:"-"` // the AI's finds, JSON
}

// ErrChallenge means the challenge or square isn't there.
var ErrChallenge = errors.New("no such challenge")

// CreateChallenge saves a challenge and its squares (prompts with their rules).
func (s *Store) CreateChallenge(c Challenge, squares []ChallengeSquare, by int64) (int64, error) {
	tx, err := s.DB.Beginx()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO challenges (name, kind, goal, unit, verified, starts, ends, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		strings.TrimSpace(c.Name), c.Kind, c.Goal, c.Unit, c.Verified, c.Starts, c.Ends, by, time.Now().Unix())
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	for i, q := range squares {
		if _, err := tx.Exec(`INSERT INTO challenge_squares (challenge_id, pos, prompt, rule, meaning) VALUES (?, ?, ?, ?, ?)`, id, i, q.Prompt, q.Rule, q.Meaning); err != nil {
			return 0, err
		}
	}
	return id, tx.Commit()
}

// Challenges lists every challenge, newest first (without squares).
func (s *Store) Challenges() ([]Challenge, error) {
	out := []Challenge{}
	err := s.DB.Select(&out, `SELECT id, name, kind, goal, unit, verified, starts, ends, created_by FROM challenges ORDER BY ends DESC, id DESC`)
	return out, err
}

// ChallengeByID is one challenge with its squares.
func (s *Store) ChallengeByID(id int64) (*Challenge, error) {
	var c Challenge
	if err := s.DB.Get(&c, `SELECT id, name, kind, goal, unit, verified, starts, ends, created_by FROM challenges WHERE id = ?`, id); err != nil {
		return nil, ErrChallenge
	}
	err := s.DB.Select(&c.Squares, `SELECT pos, prompt, rule, meaning, picks FROM challenge_squares WHERE challenge_id = ? ORDER BY pos`, id)
	return &c, err
}

// DeleteChallenge removes a challenge with its squares and everyone's marks.
func (s *Store) DeleteChallenge(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM challenges WHERE id = ?`, id)
	return err
}

// SetSquare changes a square's rule or (picks != nil) the AI's finds for it.
func (s *Store) SetSquare(id int64, pos int, rule string, picks *string) error {
	q, args := `UPDATE challenge_squares SET rule = ? WHERE challenge_id = ? AND pos = ?`, []any{rule, id, pos}
	if picks != nil {
		q, args = `UPDATE challenge_squares SET picks = ? WHERE challenge_id = ? AND pos = ?`, []any{*picks, id, pos}
	}
	res, err := s.DB.Exec(q, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrChallenge
	}
	return nil
}

// SetSquareMeaning changes what a square means (what counts for it).
func (s *Store) SetSquareMeaning(id int64, pos int, meaning string) error {
	_, err := s.DB.Exec(`UPDATE challenge_squares SET meaning = ? WHERE challenge_id = ? AND pos = ?`, strings.TrimSpace(meaning), id, pos)
	return err
}

// DeepReadIDs are the books NovelCheck read in full (a finished Deep Scan).
func (s *Store) DeepReadIDs() map[int64]bool {
	var ids []int64
	_ = s.DB.Select(&ids, `SELECT book_id FROM deep_reads WHERE status = 'done' UNION SELECT book_id FROM book_facts WHERE done_at > 0`)
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

// MarkSquare puts a book in one of someone's squares (bookID 0 empties it).
func (s *Store) MarkSquare(id, userID int64, pos int, bookID int64) error {
	if bookID == 0 {
		_, err := s.DB.Exec(`DELETE FROM challenge_marks WHERE challenge_id = ? AND user_id = ? AND pos = ?`, id, userID, pos)
		return err
	}
	_, err := s.DB.Exec(`INSERT OR REPLACE INTO challenge_marks (challenge_id, user_id, pos, book_id, at) VALUES (?, ?, ?, ?, ?)`,
		id, userID, pos, bookID, time.Now().Unix())
	return err
}

// ChallengeMark is a filled square.
type ChallengeMark struct {
	Pos    int    `db:"pos" json:"pos"`
	BookID int64  `db:"book_id" json:"book_id"`
	Title  string `db:"title" json:"title"`
}

// ChallengeMarks are someone's filled squares on a board.
func (s *Store) ChallengeMarks(id, userID int64) ([]ChallengeMark, error) {
	out := []ChallengeMark{}
	err := s.DB.Select(&out, `SELECT m.pos, m.book_id, b.title FROM challenge_marks m JOIN books b ON b.id = m.book_id
		WHERE m.challenge_id = ? AND m.user_id = ? ORDER BY m.pos`, id, userID)
	return out, err
}

// FinishedBetween lists the books someone finished between two days (YYYY-MM-DD, both included), newest first: from
// the Nightstand and from imported reading lists.
func (s *Store) FinishedBetween(userID int64, from, to string) []int64 {
	var ids []int64
	_ = s.DB.Select(&ids, `SELECT book_id FROM (
			SELECT book_id, date(updated_at) AS d FROM queue_items WHERE user_id = ? AND status = 'finished'
			UNION SELECT book_id, finished AS d FROM imported_reads WHERE user_id = ? AND finished != ''
		) WHERE d >= ? AND d <= ? GROUP BY book_id ORDER BY MAX(d) DESC`, userID, userID, from, to)
	return ids
}

// AuthorCounts is how many books by each author (lower case) someone has finished, ever.
func (s *Store) AuthorCounts(userID int64) map[string]int {
	var rows []struct {
		Author string `db:"author"`
		N      int    `db:"n"`
	}
	_ = s.DB.Select(&rows, `SELECT lower(b.author) AS author, COUNT(DISTINCT b.id) AS n FROM books b WHERE b.author != '' AND b.id IN (
			SELECT book_id FROM queue_items WHERE user_id = ? AND status = 'finished' UNION SELECT book_id FROM imported_reads WHERE user_id = ?)
		GROUP BY lower(b.author)`, userID, userID)
	out := map[string]int{}
	for _, r := range rows {
		out[r.Author] = r.N
	}
	return out
}

// BookPrintPages is a book's printed page count as Hardcover has it (0 = unknown).
func (s *Store) BookPrintPages(bookID int64) int {
	var n int
	_ = s.DB.Get(&n, `SELECT hc_pages FROM books WHERE id = ?`, bookID)
	return n
}

// BookColors is a cover's main colors as worked out before (ok false: not yet).
func (s *Store) BookColors(bookID int64) ([]string, bool) {
	var raw string
	if s.DB.Get(&raw, `SELECT colors FROM book_colors WHERE book_id = ?`, bookID) != nil {
		return nil, false
	}
	if raw == "" {
		return nil, true
	}
	return strings.Split(raw, ","), true
}

// SaveBookColors remembers a cover's colors (nil: the book has no cover to read).
func (s *Store) SaveBookColors(bookID int64, colors []string) {
	_, _ = s.DB.Exec(`INSERT OR REPLACE INTO book_colors (book_id, colors) VALUES (?, ?)`, bookID, strings.Join(colors, ","))
}
