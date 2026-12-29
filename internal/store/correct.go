package store

// What a person confirmed about a book from its own first pages ("Confirm book with AI"): it was filed as another one, or with
// wrong details.

// CorrectBook takes over what was just saved in Calibre for was, and says which book it is now: when the library has it already, the
// two are one, with that one's details. apart: the old name has more copies than this one, so the next read of the library gives it
// a page of its own.
func (s *Store) CorrectBook(was *Book, now Book) (id int64, apart bool, err error) {
	id = was.ID
	if key := NormKey(now.Title, now.Author); key != was.NormKey {
		var entries int
		if err := s.DB.Get(&entries, `SELECT COUNT(DISTINCT catalog_id || ':' || external_id) FROM catalog_books WHERE book_id = ?`, id); err != nil {
			return id, false, err
		}
		if entries > 1 {
			_, err := s.DB.Exec(`UPDATE books SET isbn = '' WHERE id = ? AND isbn = ?`, id, now.ISBN) // the file's, not that of the old name
			return id, true, err
		}
		var other int64
		_ = s.DB.Get(&other, `SELECT id FROM books WHERE norm_key = ? AND id != ?`, s.aliasKey(key), id)
		if other != 0 {
			if id, err = s.MergeKeeping(other, id, other); err != nil {
				return was.ID, false, err
			}
		}
		// A book that really has the old name must not become this one, or get its rating.
		for _, q := range []string{`DELETE FROM book_aliases WHERE norm_key = ?`, `DELETE FROM rating_memory WHERE norm_key = ?`, `DELETE FROM content_memory WHERE norm_key = ?`} {
			if _, err := s.DB.Exec(q, was.NormKey); err != nil {
				return id, false, err
			}
		}
		if other != 0 {
			return id, false, nil
		}
	}
	if _, err := s.DB.Exec(`UPDATE books SET author = ?, isbn = ?, description = ? WHERE id = ?`, now.Author, now.ISBN, now.Description, id); err != nil {
		return id, false, err
	}
	return id, false, s.SavedToCalibre(id, now.Title, now.Series, now.SeriesIndex)
}

// LookAgain forgets what was looked up about a book under a wrong name: its description here, what Hardcover has of it, genres that
// did not come from Calibre, and its rating. A rating a parent gave stays, and one from a Deep Scan too unless scanned is set (it
// read another book's file).
func (s *Store) LookAgain(id int64, scanned bool) error {
	_, err := s.DB.Exec(`UPDATE books SET blurb = '', hc_id = 0, hc_rating = 0, hc_ratings = 0, hc_rated_at = 0, hc_pages = 0, hc_warnings = '', hc_moods = '', hc_genres = '',
		genres = CASE WHEN genre_source IN ('ai', 'hardcover') THEN '' ELSE genres END, genre_source = CASE WHEN genre_source IN ('ai', 'hardcover') THEN '' ELSE genre_source END,
		status = CASE WHEN analysis_model LIKE 'manual:%' OR (NOT ? AND analysis_model LIKE '`+DeepModelPrefix+`%') THEN status ELSE 'pending' END WHERE id = ?`, scanned, id)
	return err
}

// ForgetRating clears an AI's rating of a book that waits for a new one (LookAgain): it was made of another book.
func (s *Store) ForgetRating(id int64) error {
	for _, q := range []string{
		`DELETE FROM book_content WHERE book_id = (SELECT id FROM books WHERE id = ? AND status = 'pending')`,
		`DELETE FROM book_flags WHERE book_id = (SELECT id FROM books WHERE id = ? AND status = 'pending')`,
		`UPDATE books SET classification = NULL, spice_level = NULL, spice_reason = '', summary_verdict = '', premise = '', confidence = '', analysis_model = '',
			nudity = 0, solo_acts = 0, heavy_innuendo = 0, playful_fantasy = 0, dark_occult = 0, demonic_presence = 0, content_version = 0, content_amounts = '', big_rules = 0
			WHERE id = ? AND status = 'pending'`,
	} {
		if _, err := s.DB.Exec(q, id); err != nil {
			return err
		}
	}
	return nil
}
