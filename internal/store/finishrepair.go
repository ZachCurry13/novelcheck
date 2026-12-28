package store

import (
	"log"
	"time"
)

// RepairXteinkFinishes corrects, once, what the first NovelCheck apps for the Xteink did, from December 25, 2026 on: a book
// marked finished on the reader counted as read on the day of the mark, though it had been read long before, or never. Such a
// day becomes a reader's mark, so the last day the book was read on counts (see the view books_read); a book the reader itself
// has at its first page, that nobody spent a minute with or gave stars, is not read.
func (s *Store) RepairXteinkFinishes() {
	const done = "xteink_finishes_repaired"
	if s.Setting(done) != "" {
		return
	}
	const xteinks = `SELECT user_id, device FROM device_info WHERE plugin_version LIKE 'xteink %'`
	res, err := s.DB.Exec(`UPDATE imported_reads SET by_device = 1 WHERE by_device = 0 AND set_at = 0 AND finished >= '2026-12-25'
		AND pages = 0 AND rating = 0 AND format = '' AND reads = 0 AND user_id IN (SELECT user_id FROM (` + xteinks + `))`)
	if err != nil {
		return
	}
	var never []struct {
		User int64 `db:"user_id"`
		Book int64 `db:"book_id"`
	}
	_ = s.DB.Select(&never, `SELECT i.user_id, i.book_id FROM imported_reads i WHERE i.by_device = 1
		AND EXISTS (SELECT 1 FROM device_books d WHERE d.user_id = i.user_id AND d.book_id = i.book_id AND d.percent < ? AND (d.user_id, d.device) IN (`+xteinks+`))
		AND NOT EXISTS (SELECT 1 FROM reading_sessions r WHERE r.user_id = i.user_id AND r.book_id = i.book_id AND r.seconds >= 60)
		AND NOT EXISTS (SELECT 1 FROM koreader_books k WHERE k.user_id = i.user_id AND k.book_id = i.book_id AND k.read_seconds >= 60)
		AND NOT EXISTS (SELECT 1 FROM user_ratings u WHERE u.user_id = i.user_id AND u.book_id = i.book_id)`, Started)
	for _, n := range never {
		_ = s.SetFinishedOn(n.User, n.Book, "")
	}
	if n, _ := res.RowsAffected(); n > 0 {
		log.Printf("finish days: %d books marked finished on an Xteink take the last day they were read, %d nobody read count as not read", n, len(never))
	}
	_ = s.SetSetting(done, time.Now().UTC().Format(time.RFC3339))
}
