package store

import (
	"database/sql"
	"errors"
	"fmt"
)

// ListQueue returns a user's reading queue: currently-reading first, then the
// "Nightstand" items by position. Finished items are included when all is true.
func (s *Store) ListQueue(userID int64, all bool) ([]QueueItem, error) {
	filter := "AND q.hidden = 0 AND q.status != 'finished'"
	if all {
		filter = "AND q.hidden = 0"
	}
	return s.queueItems(userID, filter)
}

// HiddenQueue is the books someone hid from your Nightstand.
func (s *Store) HiddenQueue(userID int64) ([]QueueItem, error) {
	return s.queueItems(userID, "AND q.hidden = 1")
}

// SetQueueHidden hides a book from your Nightstand (or brings it back). A hidden
// book is not added again by the e-reader.
func (s *Store) SetQueueHidden(userID, itemID int64, hidden bool) error {
	_, err := s.DB.Exec(`UPDATE queue_items SET hidden = ? WHERE user_id = ? AND id = ?`, hidden, userID, itemID)
	return err
}

func (s *Store) queueItems(userID int64, filter string) ([]QueueItem, error) {
	var items []QueueItem
	err := s.DB.Select(&items, `SELECT q.id, q.book_id, q.position, q.status, q.delivery_note,
		q.updated_at, b.title, b.author, b.classification, b.status AS book_status, b.spice_level, `+deepChangeCol+`, `+ownedCond+` AS owned
		FROM queue_items q JOIN books b ON b.id = q.book_id
		WHERE q.user_id = ? AND NOT EXISTS (SELECT 1 FROM hidden_books hh WHERE hh.book_id = q.book_id AND hh.user_id = q.user_id) `+filter+`
		ORDER BY CASE q.status WHEN 'reading' THEN 0 WHEN 'queued' THEN 1 ELSE 2 END,
			q.position, q.id`, userID)
	return items, err
}

// Enqueue appends a book to the end of the user's queue (no-op if present).
func (s *Store) Enqueue(userID, bookID int64) error {
	_, err := s.DB.Exec(`INSERT INTO queue_items (user_id, book_id, position)
		VALUES (?, ?, COALESCE((SELECT MAX(position) + 1 FROM queue_items WHERE user_id = ?), 0))
		ON CONFLICT(user_id, book_id) DO UPDATE SET
			status = CASE WHEN queue_items.status = 'finished' THEN 'queued' ELSE queue_items.status END,
			hidden = 0, updated_at = CURRENT_TIMESTAMP`, userID, bookID, userID)
	return err
}

// HideQueuedBook takes a book off someone's Nightstand the way Hide does: it stays in the table, hidden, so the
// e-reader does not put it back by itself (Enqueue shows it again). It says whether the book was on the list.
func (s *Store) HideQueuedBook(userID, bookID int64) bool {
	res, err := s.DB.Exec(`UPDATE queue_items SET hidden = 1, updated_at = CURRENT_TIMESTAMP WHERE user_id = ? AND book_id = ?`, userID, bookID)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// EnqueueAuto adds a book the e-reader has (status "queued", or "reading" when
// it has been started) unless it is already in the list, hidden or not.
// It says whether it was added.
func (s *Store) EnqueueAuto(userID, bookID int64, status string) bool {
	res, err := s.DB.Exec(`INSERT INTO queue_items (user_id, book_id, position, status)
		VALUES (?, ?, COALESCE((SELECT MAX(position) + 1 FROM queue_items WHERE user_id = ?), 0), ?)
		ON CONFLICT(user_id, book_id) DO NOTHING`, userID, bookID, userID, status)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// EnqueueDownload is EnqueueAuto for a book someone downloads to a reader: one they had taken off their Nightstand shows there
// again. A finished one stays finished.
func (s *Store) EnqueueDownload(userID, bookID int64, status string) {
	if !s.EnqueueAuto(userID, bookID, status) {
		_, _ = s.DB.Exec(`UPDATE queue_items SET hidden = 0, updated_at = CURRENT_TIMESTAMP
			WHERE user_id = ? AND book_id = ? AND hidden = 1 AND status != 'finished'`, userID, bookID)
	}
}

// KindleAutoAdd says whether books on someone's e-reader go onto your Nightstand.
func (s *Store) KindleAutoAdd(userID int64) bool {
	var on bool
	_ = s.DB.Get(&on, `SELECT kindle_autoadd FROM users WHERE id = ?`, userID)
	return on
}

func (s *Store) SetKindleAutoAdd(userID int64, on bool) error {
	_, err := s.DB.Exec(`UPDATE users SET kindle_autoadd = ? WHERE id = ?`, on, userID)
	return err
}

func (s *Store) QueueItem(userID, itemID int64) (*QueueItem, error) {
	var it QueueItem
	err := s.DB.Get(&it, `SELECT q.id, q.book_id, q.position, q.status, q.delivery_note,
		q.updated_at, b.title, b.author, b.classification, b.status AS book_status, b.spice_level, `+deepChangeCol+`, `+ownedCond+` AS owned
		FROM queue_items q JOIN books b ON b.id = q.book_id
		WHERE q.user_id = ? AND q.id = ?`, userID, itemID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &it, err
}

func (s *Store) RemoveFromQueue(userID, itemID int64) error {
	_, err := s.DB.Exec(`DELETE FROM queue_items WHERE user_id = ? AND id = ?`, userID, itemID)
	return err
}

// ReorderQueue persists a drag-and-drop ordering. ids lists the user's queue
// item ids in their new order; each gets position = index.
func (s *Store) ReorderQueue(userID int64, ids []int64) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for pos, id := range ids {
		res, err := tx.Exec(`UPDATE queue_items SET position = ?, updated_at = CURRENT_TIMESTAMP
			WHERE user_id = ? AND id = ?`, pos, userID, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("queue item %d: %w", id, ErrNotFound)
		}
	}
	return tx.Commit()
}

// SetQueueStatus moves an item between queued / reading / finished (which takes back an earlier "I haven't read it").
func (s *Store) SetQueueStatus(userID, itemID int64, status, note string) error {
	if status != "queued" && status != "reading" && status != "finished" {
		return fmt.Errorf("invalid status %q", status)
	}
	if status == "finished" {
		if _, err := s.DB.Exec(`DELETE FROM not_read WHERE user_id = ? AND book_id = (SELECT book_id FROM queue_items WHERE id = ?)`, userID, itemID); err != nil {
			return err
		}
	}
	_, err := s.DB.Exec(`UPDATE queue_items SET status = ?, delivery_note = ?,
		updated_at = CURRENT_TIMESTAMP WHERE user_id = ? AND id = ?`, status, note, userID, itemID)
	return err
}

// PauseQueueItem puts a book being read back on the Nightstand, at the top of the want-to-read list. Its
// reading progress (from the e-reader) is kept, so starting it again carries on.
func (s *Store) PauseQueueItem(userID, itemID int64) error {
	_, err := s.DB.Exec(`UPDATE queue_items SET status = 'queued', delivery_note = 'Paused: back on your Nightstand',
		position = COALESCE((SELECT MIN(position) - 1 FROM queue_items WHERE user_id = ?), 0), updated_at = CURRENT_TIMESTAMP
		WHERE user_id = ? AND id = ?`, userID, userID, itemID)
	return err
}
