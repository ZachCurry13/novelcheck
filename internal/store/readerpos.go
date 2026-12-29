package store

// ReaderPosition is where someone is in a book in NovelCheck's reader.
type ReaderPosition struct {
	CFI       string  `db:"cfi" json:"cfi"`
	Fraction  float64 `db:"fraction" json:"fraction"`
	UpdatedAt int64   `db:"updated_at" json:"updated_at"`
}

// SaveReaderPosition keeps someone's place in a book, read at that time (Unix), unless a newer one is there.
func (s *Store) SaveReaderPosition(userID, bookID int64, cfi string, fraction float64, at int64) error {
	_, err := s.DB.Exec(`INSERT INTO reader_positions (user_id, book_id, cfi, fraction, updated_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (user_id, book_id) DO UPDATE SET cfi = excluded.cfi, fraction = excluded.fraction, updated_at = excluded.updated_at
		WHERE excluded.updated_at >= updated_at`, userID, bookID, cfi, fraction, at)
	return err
}

// ReaderPositionOf is someone's place in a book (ok false when they never opened it here).
func (s *Store) ReaderPositionOf(userID, bookID int64) (ReaderPosition, bool) {
	var p ReaderPosition
	err := s.DB.Get(&p, `SELECT cfi, fraction, updated_at FROM reader_positions WHERE user_id = ? AND book_id = ?`, userID, bookID)
	return p, err == nil
}

// ReaderDeviceID is how NovelCheck's own reader signs the progress it writes for KOReader, so the reader never
// offers its own place back as "your e-reader is at…".
const ReaderDeviceID = "novelcheck-reader"
