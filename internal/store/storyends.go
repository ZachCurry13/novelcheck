package store

// Where a book's own story ends in its file (the table story_ends): a novella often ends with chapters of the next book, so
// whoever finished it stops well before 97 percent.

// StoryEndToFind is a book whose file hasn't been looked at, or changed since.
type StoryEndToFind struct {
	BookID   int64  `db:"book_id"`
	Modified string `db:"modified"`
}

// StoryEndsToFind lists the books someone got past half of without reaching the last pages.
func (s *Store) StoryEndsToFind() []StoryEndToFind {
	out := []StoryEndToFind{}
	_ = s.DB.Select(&out, `SELECT p.book_id, (SELECT COALESCE(MAX(c.modified), '') FROM catalog_books c WHERE c.book_id = p.book_id AND lower(c.format) = 'epub') AS modified
		FROM (SELECT book_id, percent FROM koreader_books WHERE ignored = 0
			UNION ALL SELECT d.book_id, k.percentage FROM kosync_progress k JOIN kosync_docs d ON d.document = k.document
			UNION ALL SELECT book_id, percent FROM device_books WHERE ignored = 0
			UNION ALL SELECT book_id, MAX(to_pct) FROM reading_sessions GROUP BY user_id, book_id) p
		WHERE p.book_id IS NOT NULL AND p.percent >= 0.5 AND p.percent < ? GROUP BY p.book_id
		HAVING modified IS NOT (SELECT e.modified FROM story_ends e WHERE e.book_id = p.book_id)`, FinishedAt)
	return out
}

// SaveStoryEnd keeps where a book's story ends (part of its text, 1 when nothing follows it).
func (s *Store) SaveStoryEnd(b StoryEndToFind, part float64) {
	_, _ = s.DB.Exec(`INSERT OR REPLACE INTO story_ends (book_id, modified, part) VALUES (?, ?, ?)`, b.BookID, b.Modified, part)
}

// DeviceStoryEnds gives, for each file on a device that goes on after its story, the part of it where the story ends. The device
// then asks for stars there; a book that has some is left out.
func (s *Store) DeviceStoryEnds(userID int64, device string) map[string]float64 {
	var rows []struct {
		Filename string  `db:"filename"`
		Part     float64 `db:"part"`
	}
	_ = s.DB.Select(&rows, `SELECT d.filename, e.part FROM device_books d JOIN story_ends e ON e.book_id = d.book_id WHERE d.user_id = ? AND d.device = ? AND e.part < ?
		AND NOT EXISTS (SELECT 1 FROM user_ratings r WHERE r.user_id = d.user_id AND r.book_id = d.book_id)`, userID, device, FinishedAt)
	out := map[string]float64{}
	for _, r := range rows {
		out[r.Filename] = r.Part
	}
	return out
}

// FinishAtStoryEnds moves the books on Nightstands that a reader has read to the end of the story since they were put there to
// finished, for ends found after the place came in, and says how many.
func (s *Store) FinishAtStoryEnds() int64 {
	res, err := s.DB.Exec(`UPDATE queue_items SET status = 'finished', updated_at = CURRENT_TIMESTAMP WHERE status != 'finished' AND EXISTS (
		SELECT 1 FROM reader_ends e WHERE e.user_id = queue_items.user_id AND e.book_id = queue_items.book_id AND e.at >= CAST(strftime('%s', queue_items.updated_at) AS INTEGER))`)
	if err != nil {
		return 0
	}
	n, _ := res.RowsAffected()
	return n
}
