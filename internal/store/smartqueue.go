package store

// What the smart library does next, and how far it is.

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

// toCheck are the read books that weren't looked through for heavy scenes, or not all of them.
const toCheck = ` FROM catalog_books cb JOIN catalogs c ON c.id = cb.catalog_id JOIN book_facts f ON f.book_id = cb.book_id
	WHERE c.source = 'calibre' AND lower(cb.format) = 'epub' AND f.error = '' AND f.done_at > 0
		AND EXISTS (SELECT 1 FROM book_parts p WHERE p.book_id = cb.book_id AND p.recap != '' AND p.checked = '')`

// wantedFirst picks the next of the books above: ones on someone's Nightstand (wanted) first, then the newest.
const (
	wanted      = `EXISTS (SELECT 1 FROM queue_items q WHERE q.book_id = cb.book_id AND q.status IN ('reading', 'queued') AND q.hidden = 0)`
	wantedFirst = ` ORDER BY ` + wanted + ` DESC, cb.added_at DESC, cb.book_id DESC LIMIT 1`
)

// NextToRead is the next book for the smart library to read.
func (s *Store) NextToRead() (int64, bool) {
	var id int64
	err := s.DB.Get(&id, `SELECT cb.book_id`+toRead+wantedFirst)
	return id, err == nil
}

// NextToCheck is the next read book to look through for heavy scenes, and whether it is on someone's Nightstand.
func (s *Store) NextToCheck() (id int64, soon, ok bool) {
	var b struct {
		ID   int64 `db:"book_id"`
		Soon bool  `db:"soon"`
	}
	err := s.DB.Get(&b, `SELECT cb.book_id, `+wanted+` AS soon`+toCheck+wantedFirst)
	return b.ID, b.Soon, err == nil
}

// CountToRead is how many books the smart library has not read yet (the same books NextToRead walks through).
func (s *Store) CountToRead() int {
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(DISTINCT cb.book_id)`+toRead)
	return n
}

// CountToCheck is how many books NextToCheck walks through.
func (s *Store) CountToCheck() int {
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(DISTINCT cb.book_id)`+toCheck)
	return n
}
