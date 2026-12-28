package store

// ImportedRead is a book the person finished according to a list they imported: Hardcover's shape plus how it
// was read and how many times.
type ImportedRead struct {
	HardcoverRead
	Format string `db:"format" json:"format,omitempty"` // paper, ebook or audio
	Reads  int    `db:"reads" json:"reads,omitempty"`
}

// SaveImportedRead keeps what a list (Goodreads, StoryGraph…) says about a book the person finished: the day
// (YYYY-MM-DD, or ""), its pages, their stars, the format and the times read. Importing the list again updates
// it; an empty value never wipes one that was there.
func (s *Store) SaveImportedRead(userID, bookID int64, r ImportedRead) error {
	_, err := s.DB.Exec(`INSERT INTO imported_reads (user_id, book_id, finished, pages, rating, format, reads) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id, book_id) DO UPDATE SET
			finished = CASE WHEN excluded.finished != '' THEN excluded.finished ELSE finished END,
			by_device = CASE WHEN excluded.finished != '' THEN 0 ELSE by_device END,
			set_at = CASE WHEN excluded.finished != '' THEN 0 ELSE set_at END,
			pages = CASE WHEN excluded.pages > 0 THEN excluded.pages ELSE pages END,
			rating = CASE WHEN excluded.rating > 0 THEN excluded.rating ELSE rating END,
			format = CASE WHEN excluded.format != '' THEN excluded.format ELSE format END,
			reads = CASE WHEN excluded.reads > 0 THEN excluded.reads ELSE reads END`,
		userID, bookID, r.Finished, r.Pages, r.Rating, r.Format, r.Reads)
	return err
}

// ReadOnADay lists the books of the library someone has read on a known day, newest first, with what an imported list knows
// about them.
func (s *Store) ReadOnADay(userID int64) []ImportedRead {
	out := []ImportedRead{}
	_ = s.DB.Select(&out, `SELECT b.title, b.author AS authors, r.book_id, r.day AS finished_at,
		CASE WHEN COALESCE(i.pages, 0) > 0 THEN i.pages ELSE b.hc_pages END AS pages, COALESCE(i.rating, 0) AS rating,
		COALESCE(i.format, '') AS format, COALESCE(i.reads, 0) AS reads
		FROM (SELECT book_id, MAX(day) AS day FROM books_read WHERE user_id = ? GROUP BY book_id) r JOIN books b ON b.id = r.book_id
		LEFT JOIN imported_reads i ON i.user_id = ? AND i.book_id = r.book_id
		WHERE r.day != '' ORDER BY r.day DESC`, userID, userID)
	return out
}

// ImportedUndated lists the books a list put on the person's "read" shelf without a day, so they can give one.
func (s *Store) ImportedUndated(userID int64) []ImportedRead {
	out := []ImportedRead{}
	_ = s.DB.Select(&out, `SELECT b.title, b.author AS authors, r.book_id, r.finished AS finished_at, r.pages, r.rating, r.format, r.reads
		FROM imported_reads r JOIN books b ON b.id = r.book_id
		WHERE r.user_id = ? AND r.finished = '' AND NOT EXISTS (SELECT 1 FROM books_read d WHERE d.user_id = r.user_id AND d.book_id = r.book_id AND d.day != '')
			AND NOT EXISTS (SELECT 1 FROM not_read n WHERE n.user_id = r.user_id AND n.book_id = r.book_id) ORDER BY b.title`, userID)
	return out
}
