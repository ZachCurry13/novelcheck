package store

import (
	"encoding/json"
	"fmt"
	"time"
)

// Highlights ("clippings") and bookmarks that an e-reader keeps in step through its own sync. They are kept as the reader
// sent them, so a second reader gets back exactly what the first one wrote.

// The two kinds of ReaderItem.
const (
	ReaderClippings = "clippings"
	ReaderBookmarks = "bookmarks"
)

// ReaderItem is one of them. Body holds the reader's own fields (never id, revision, deleted or updated_at).
type ReaderItem struct {
	ID        string `db:"id"`
	Revision  int64  `db:"revision"`
	Deleted   bool   `db:"deleted"`
	Body      string `db:"body"`
	UpdatedAt int64  `db:"updated_at"`
}

// SaveReaderItems stores what a reader sent for one book file. A field left out keeps its stored value (items then hold the
// whole of it), and a deleted highlight stays deleted when an old copy arrives late; a bookmark can be set again (its id is
// its place).
func (s *Store) SaveReaderItems(userID int64, kind, document string, items []ReaderItem) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var rev int64
	if err := tx.Get(&rev, `SELECT COALESCE(MAX(revision), 0) FROM reader_items WHERE user_id = ? AND kind = ? AND document = ?`, userID, kind, document); err != nil {
		return err
	}
	now := time.Now().Unix()
	for i := range items {
		it := &items[i]
		var had []ReaderItem
		if err := tx.Select(&had, `SELECT id, revision, deleted, body, updated_at FROM reader_items
			WHERE user_id = ? AND kind = ? AND document = ? AND id = ?`, userID, kind, document, it.ID); err != nil {
			return err
		}
		if len(had) > 0 && had[0].Deleted && kind == ReaderClippings {
			continue
		}
		if len(had) > 0 {
			if it.Body, err = mergeJSON(had[0].Body, it.Body); err != nil {
				return err
			}
		}
		rev++
		if _, err := tx.Exec(`INSERT OR REPLACE INTO reader_items (user_id, kind, document, id, revision, deleted, body, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, userID, kind, document, it.ID, rev, it.Deleted, it.Body, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// mergeJSON puts the fields of the object newer over the ones of older.
func mergeJSON(older, newer string) (string, error) {
	out := map[string]json.RawMessage{}
	for _, src := range []string{older, newer} {
		if src == "" {
			continue
		}
		if err := json.Unmarshal([]byte(src), &out); err != nil {
			return "", fmt.Errorf("a reader's highlight or bookmark: %w", err)
		}
	}
	b, err := json.Marshal(out)
	return string(b), err
}

// ReaderItems lists a book file's items after a revision (or, for older readers, after a time), oldest change first, and
// says whether there are more than limit.
func (s *Store) ReaderItems(userID int64, kind, document string, after int64, byTime bool, limit int) ([]ReaderItem, bool, error) {
	col := "revision"
	if byTime {
		col = "updated_at"
	}
	out := []ReaderItem{}
	err := s.DB.Select(&out, `SELECT id, revision, deleted, body, updated_at FROM reader_items
		WHERE user_id = ? AND kind = ? AND document = ? AND `+col+` > ? ORDER BY `+col+`, id LIMIT ?`, userID, kind, document, after, limit+1)
	if len(out) > limit {
		return out[:limit], true, err
	}
	return out, false, err
}
