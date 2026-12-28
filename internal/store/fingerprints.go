package store

// UnhashedFiles are Calibre files nobody has fingerprinted yet, or that Calibre changed since.
func (s *Store) UnhashedFiles(limit int) []SyncFile {
	out := []SyncFile{}
	_ = s.DB.Select(&out, `SELECT MAX(cb.book_id) AS book_id, cb.path, MAX(cb.modified) AS modified FROM catalog_books cb
		JOIN catalogs c ON c.id = cb.catalog_id AND c.source = 'calibre'
		LEFT JOIN file_fingerprints f ON f.path = cb.path
		WHERE cb.format IN ('epub', 'pdf', 'mobi', 'azw3', 'azw', 'fb2', 'cbz', 'txt', 'djvu') AND cb.path != ''
		GROUP BY cb.path HAVING f.path IS NULL OR f.modified != MAX(cb.modified)
		LIMIT ?`, limit)
	return out
}

// MarkFingerprint records a file as fingerprinted (md5 empty when it can't
// be read, so it isn't tried again and again) and remembers which book it is.
// The fingerprints it had before stay with the book: readers still hold those copies.
func (s *Store) MarkFingerprint(f SyncFile, md5 string) {
	_, _ = s.DB.Exec(`INSERT OR REPLACE INTO file_fingerprints (path, md5, book_id, modified) VALUES (?, ?, ?, ?)`, f.Path, md5, f.BookID, f.Modified)
	if md5 != "" {
		s.SetDocBook(md5, f.BookID)
	}
}

// FingerprintFiles are the library files with this fingerprint.
func (s *Store) FingerprintFiles(md5 string) []string {
	var out []string
	_ = s.DB.Select(&out, `SELECT path FROM file_fingerprints WHERE md5 = ? AND md5 != '' ORDER BY path`, md5)
	return out
}

// FingerprintCounts says how many library files are fingerprinted, of how many.
func (s *Store) FingerprintCounts() (done, total int) {
	_ = s.DB.Get(&done, `SELECT COUNT(*) FROM file_fingerprints WHERE md5 != ''`)
	_ = s.DB.Get(&total, `SELECT COUNT(*) FROM catalog_books cb JOIN catalogs c ON c.id = cb.catalog_id AND c.source = 'calibre'
		WHERE cb.format IN ('epub', 'pdf', 'mobi', 'azw3', 'azw', 'fb2', 'cbz', 'txt', 'djvu') AND cb.path != ''`)
	return done, total
}

// FingerprintOf is a library file's KOReader fingerprint ("" when it hasn't been worked out yet).
func (s *Store) FingerprintOf(path string) string {
	var md5 string
	_ = s.DB.Get(&md5, `SELECT md5 FROM file_fingerprints WHERE path = ?`, path)
	return md5
}
