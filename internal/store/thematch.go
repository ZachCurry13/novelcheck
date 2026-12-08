package store

import "github.com/jmoiron/sqlx"

// SaveMatch records, for a finished book's themes, how well it matches each and which times it is set in.
func (s *Store) SaveMatch(bookID int64, match map[string]float64, set []string) {
	for k, v := range match {
		_, _ = s.DB.Exec(`UPDATE book_themes SET match = ?, set_then = 0 WHERE book_id = ? AND theme = ?`, v, bookID, k)
	}
	for _, k := range set {
		_, _ = s.DB.Exec(`UPDATE book_themes SET set_then = 1 WHERE book_id = ? AND theme = ?`, bookID, k)
	}
}

// ThemeMatch is one theme of a read book.
type ThemeMatch struct {
	Theme string  `db:"theme"`
	Match float64 `db:"match"`
	Set   bool    `db:"set_then"`
}

// MatchesOf is a read book's themes with their match (a book read before matches were kept gives its share).
func (s *Store) MatchesOf(bookID int64) map[string]ThemeMatch {
	var rows []ThemeMatch
	_ = s.DB.Select(&rows, `SELECT theme, CASE WHEN match < 0 THEN share ELSE match END AS match, set_then FROM book_themes WHERE book_id = ?`, bookID)
	out := map[string]ThemeMatch{}
	for _, r := range rows {
		out[r.Theme] = r
	}
	return out
}

// BookTheme is the one theme shown on a book's cover.
type BookTheme struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Percent int    `json:"percent"`
}

// ThemeRow is a read book's theme with its share and match.
type ThemeRow struct {
	BookID int64   `db:"book_id"`
	Theme  string  `db:"theme"`
	Share  float64 `db:"share"`
	Match  float64 `db:"match"`
}

// ThemesOf is the themes of several books at once, by book and theme.
func (s *Store) ThemesOf(ids []int64) map[int64]map[string]ThemeRow {
	out := map[int64]map[string]ThemeRow{}
	if len(ids) == 0 {
		return out
	}
	q, args, err := sqlx.In(`SELECT book_id, theme, share, CASE WHEN match < 0 THEN share ELSE match END AS match FROM book_themes WHERE book_id IN (?)`, ids)
	if err != nil {
		return out
	}
	var rows []ThemeRow
	_ = s.DB.Select(&rows, q, args...)
	for _, r := range rows {
		if out[r.BookID] == nil {
			out[r.BookID] = map[string]ThemeRow{}
		}
		out[r.BookID][r.Theme] = r
	}
	return out
}
