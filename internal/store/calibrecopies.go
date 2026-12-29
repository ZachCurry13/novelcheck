package store

import (
	"cmp"
	"database/sql"
	"errors"
	"strings"
)

// Calibre can have a book more than once: a second file added later, or an entry of another title that was joined to it here. Of
// the entries that go by the book's own title the first one says what it is called and where it stands in its series.

// fillIn makes a copy say of its book what an entry before it did. Its own details stay where that left something open. key is the
// copy's title and author.
func (s *Store) fillIn(id int64, key string, e *CalibreEntry) {
	how := 2
	if s.aliasKey(key) != key {
		how = 1
	}
	if e.Told[id] < how {
		if e.Told != nil {
			e.Told[id] = how
		}
		return
	}
	var had struct {
		Series    string  `db:"series"`
		Index     float64 `db:"series_index"`
		Published string  `db:"published"`
		Tags      string  `db:"tags"`
		Untidy    string  `db:"title_fix"`
	}
	_ = s.DB.Get(&had, `SELECT series, series_index, published, tags, title_fix FROM books WHERE id = ?`, id)
	if had.Series != "" {
		e.Series, e.SeriesIndex = had.Series, had.Index
	}
	if had.Tags != "" {
		e.Tags = strings.Split(had.Tags, ", ")
	}
	e.Published, e.Title = cmp.Or(had.Published, e.Published), cmp.Or(had.Untidy, e.Title)
}

// followRename keeps a Calibre entry on the same book when its title or
// author changes in Calibre: the book is renamed in place. A new name that
// matches another book, or a book that also has copies elsewhere, is left
// for the normal matching (the entry then joins the book it now matches).
// Another copy of a book that is told of already doesn't spell it anew.
func (s *Store) followRename(catalogID int64, extID, title, author string, told map[int64]int) error {
	var cur struct {
		ID     int64  `db:"id"`
		Key    string `db:"norm_key"`
		Title  string `db:"title"`
		Author string `db:"author"`
	}
	err := s.DB.Get(&cur, `SELECT b.id, b.norm_key, b.title, b.author FROM books b
		JOIN catalog_books cb ON cb.book_id = b.id WHERE cb.catalog_id = ? AND cb.external_id = ? LIMIT 1`,
		catalogID, extID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // a new entry
	}
	author = strings.TrimSpace(author)
	if err != nil || told[cur.ID] == 2 || (cur.Title == title && cur.Author == author) {
		return err
	}
	key := NormKey(title, author)
	if key != cur.Key {
		var others int
		if err := s.DB.Get(&others, `SELECT (SELECT COUNT(*) FROM catalog_books WHERE book_id = ?
			AND NOT (catalog_id = ? AND external_id = ?)) + (SELECT COUNT(*) FROM books WHERE norm_key = ?)
			+ (SELECT COUNT(*) FROM book_aliases WHERE norm_key = ?)`,
			cur.ID, catalogID, extID, key, key); err != nil || others > 0 {
			return err
		}
	}
	_, err = s.DB.Exec(`UPDATE books SET norm_key = ?, title = ?, author = ? WHERE id = ?`, key, title, author, cur.ID)
	return err
}
