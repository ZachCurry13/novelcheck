package store

// "Same book as…": a parent says two books are one (a TV tie-in edition,
// a renamed reissue). Everything that points at either moves to the one with
// the better rating, the other's title is remembered as an alias so it never
// comes back as a separate book, and the other goes.

import (
	"errors"
	"strings"
)

// bookMoves are the links that follow a merged book (?1 is the kept book, ?2
// the other). OR IGNORE: where the kept book already has the same link, its
// own stays (the other's goes with the other book). A test keeps this list
// complete: a table left out loses its rows for the book that goes.
var bookMoves = []string{
	// first, as it asks whether the kept book was read: what someone said of the other doesn't undo that
	`UPDATE OR IGNORE not_read SET book_id = ?1 WHERE book_id = ?2 AND user_id NOT IN (SELECT user_id FROM books_read WHERE book_id = ?1)`,
	`UPDATE OR IGNORE catalog_books SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE queue_items SET book_id = ? WHERE book_id = ?`,
	`UPDATE book_notes SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE event_books SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE collection_books SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE wishlist SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE delete_requests SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE cover_reports SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE discover_items SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE deep_reads SET book_id = ? WHERE book_id = ?`,
	`UPDATE token_usage SET book_id = ? WHERE book_id = ?`,
	`UPDATE book_aliases SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE shelf_rejects SET book_id = ? WHERE book_id = ?`,
	`UPDATE kindle_overrides SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE kosync_docs SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE friend_checks SET book_id = ? WHERE book_id = ?`,
	// what people read, rated, marked and asked for
	`UPDATE OR IGNORE user_ratings SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE imported_reads SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE rating_feedback SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE field_values SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE reader_positions SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE reader_bookmarks SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE book_highlights SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE readwise_sent SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE kindle_words SET book_id = ? WHERE book_id = ?`,
	`UPDATE reading_marks SET book_id = ? WHERE book_id = ?`,
	`UPDATE reading_sessions SET book_id = ? WHERE book_id = ?`,
	`UPDATE challenge_marks SET book_id = ? WHERE book_id = ?`,
	`UPDATE book_requests SET book_id = ? WHERE book_id = ?`,
	`UPDATE gift_ideas SET book_id = ? WHERE book_id = ?`,
	// its files, and the copies on e-readers and other services
	`UPDATE file_fingerprints SET book_id = ? WHERE book_id = ?`,
	`UPDATE format_removals SET book_id = ? WHERE book_id = ?`,
	`UPDATE device_books SET book_id = ? WHERE book_id = ?`,
	`UPDATE backup_books SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE device_wrong SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE kindle_left SET book_id = ? WHERE book_id = ?`,
	`UPDATE koreader_books SET book_id = ? WHERE book_id = ?`,
	`UPDATE hardcover_books SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE hardcover_pushed SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE hardcover_rated SET book_id = ? WHERE book_id = ?`,
	`UPDATE hc_suggestions SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE box_sets SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE box_members SET box_id = ? WHERE box_id = ?`,
	`UPDATE OR IGNORE box_members SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE series_places SET book_id = ? WHERE book_id = ?`,
	// what the AI read in it: all of it, and only when the kept book has none of its own
	`UPDATE OR IGNORE book_digests SET book_id = ? WHERE book_id = ?`,
	`UPDATE OR IGNORE book_facts SET book_id = ? WHERE book_id = ?`,
	`UPDATE book_themes SET book_id = ?1 WHERE book_id = ?2 AND NOT EXISTS (SELECT 1 FROM book_themes WHERE book_id = ?1)`,
	`UPDATE book_parts SET book_id = ?1 WHERE book_id = ?2 AND NOT EXISTS (SELECT 1 FROM book_parts WHERE book_id = ?1)`,
}

// ratingRank puts a parent's rating first, then a Deep Scan, then any AI
// rating, then none.
func ratingRank(b *Book) int {
	switch {
	case strings.HasPrefix(b.AnalysisModel, "manual:"):
		return 3
	case strings.HasPrefix(b.AnalysisModel, DeepModelPrefix):
		return 2
	case b.Status == "analyzed":
		return 1
	}
	return 0
}

// MergeBooks makes a and b one book and returns the one kept: the better
// rated, then the one in more libraries, then a.
func (s *Store) MergeBooks(a, b int64) (int64, error) { return s.MergeKeeping(a, b, 0) }

// MergeKeeping is MergeBooks where the title, author and details of prefer (a or b) are what the
// joined book shows. The rating always stays with the better rated of the two: the book
// that survives takes prefer's name and details, so nothing rated is lost by choosing the other.
// Rated equally well, prefer is the one that survives.
func (s *Store) MergeKeeping(a, b, prefer int64) (int64, error) {
	if a == b {
		return 0, errors.New("that's the same book")
	}
	if prefer != 0 && prefer != a && prefer != b {
		return 0, errors.New("keep one of the two books")
	}
	ba, err := s.BookByID(a, nil)
	if err != nil {
		return 0, err
	}
	bb, err := s.BookByID(b, nil)
	if err != nil {
		return 0, err
	}
	keep, other := ba, bb
	copies := func(id int64) int {
		var n int
		_ = s.DB.Get(&n, `SELECT COUNT(*) FROM catalog_books WHERE book_id = ?`, id)
		return n
	}
	if r1, r2 := ratingRank(ba), ratingRank(bb); r2 > r1 || (r2 == r1 && (prefer == b || prefer == 0 && copies(b) > copies(a))) {
		keep, other = bb, ba
	}
	var otherKey, keepKey string
	if err := s.DB.Get(&otherKey, `SELECT norm_key FROM books WHERE id = ?`, other.ID); err != nil {
		return 0, err
	}
	if err := s.DB.Get(&keepKey, `SELECT norm_key FROM books WHERE id = ?`, keep.ID); err != nil {
		return 0, err
	}
	adopt := prefer != 0 && prefer == other.ID // the entry that goes away is the one to be kept as the face of the book
	tx, err := s.DB.Beginx()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	for _, q := range bookMoves {
		if _, err := tx.Exec(q, keep.ID, other.ID); err != nil {
			return 0, err
		}
	}
	// What the kept book lacks, it takes from the other.
	if _, err := tx.Exec(`UPDATE books SET
		isbn = CASE WHEN isbn = '' THEN (SELECT isbn FROM books WHERE id = ?) ELSE isbn END,
		description = CASE WHEN description = '' THEN (SELECT description FROM books WHERE id = ?) ELSE description END,
		series = CASE WHEN series = '' THEN (SELECT series FROM books WHERE id = ?) ELSE series END,
		series_index = CASE WHEN series_index = 0 THEN (SELECT series_index FROM books WHERE id = ?) ELSE series_index END,
		narrator = CASE WHEN narrator = '' THEN (SELECT narrator FROM books WHERE id = ?) ELSE narrator END,
		duration_sec = CASE WHEN duration_sec = 0 THEN (SELECT duration_sec FROM books WHERE id = ?) ELSE duration_sec END,
		calibre_added = CASE WHEN (SELECT calibre_added FROM books WHERE id = ?) != '' AND (calibre_added = '' OR (SELECT calibre_added FROM books WHERE id = ?) < calibre_added)
			THEN (SELECT calibre_added FROM books WHERE id = ?) ELSE calibre_added END
		WHERE id = ?`, other.ID, other.ID, other.ID, other.ID, other.ID, other.ID, other.ID, other.ID, other.ID, keep.ID); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(`DELETE FROM books WHERE id = ?`, other.ID); err != nil {
		return 0, err
	}
	oldKey := otherKey // the name that no longer belongs to a book, remembered as an alias
	if adopt {
		if _, err := tx.Exec(`UPDATE books SET norm_key = ?, title = ?, author = ?,
			isbn = CASE WHEN ? != '' THEN ? ELSE isbn END, description = CASE WHEN ? != '' THEN ? ELSE description END,
			series = CASE WHEN ? != '' THEN ? ELSE series END, series_index = CASE WHEN ? > 0 THEN ? ELSE series_index END
			WHERE id = ?`, otherKey, other.Title, other.Author, other.ISBN, other.ISBN, other.Description, other.Description,
			other.Series, other.Series, other.SeriesIndex, other.SeriesIndex, keep.ID); err != nil {
			return 0, err
		}
		oldKey = keepKey
	}
	if _, err := tx.Exec(`INSERT OR REPLACE INTO book_aliases (norm_key, book_id) VALUES (?, ?)`, oldKey, keep.ID); err != nil {
		return 0, err
	}
	return keep.ID, tx.Commit()
}

// aliasKey is the key of the book a title was merged into, or key itself.
func (s *Store) aliasKey(key string) string {
	var target string
	if s.DB.Get(&target, `SELECT b.norm_key FROM book_aliases a JOIN books b ON b.id = a.book_id WHERE a.norm_key = ?`, key) == nil {
		return target
	}
	return key
}
