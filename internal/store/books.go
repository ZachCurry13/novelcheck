package store

import (
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/titles"
)

const bookCols = `b.id, b.norm_key, b.title, b.author, b.isbn, b.description, b.blurb, b.status,
	b.classification, b.nudity, b.solo_acts, b.heavy_innuendo, b.playful_fantasy, b.dark_occult,
	b.demonic_presence, b.summary_verdict, b.premise, b.confidence, b.approved, b.approved_by, b.age_level, b.age_set_by, b.spice_level, b.spice_reason, b.analysis_model, b.analysis_error,
	b.narrator, b.duration_sec, b.series, b.series_index, b.title_fix, b.tags, b.genres, b.kind, b.genre_source, b.content_version, b.content_amounts,
	b.analyzed_at, b.created_at, b.updated_at, b.hc_rating, b.hc_ratings, b.hc_warnings, b.hc_moods, b.hc_id, b.rules_version`

// derivedCols adds each book's file formats and number of Calibre entries.
const derivedCols = `, COALESCE((SELECT GROUP_CONCAT(f, ',') FROM (SELECT DISTINCT UPPER(fc.format) AS f
		FROM catalog_books fc WHERE fc.book_id = b.id AND fc.format NOT IN ('', 'list') ORDER BY f)), '') AS formats,
	(SELECT COUNT(DISTINCT dc.external_id) FROM catalog_books dc JOIN catalogs dcat ON dcat.id = dc.catalog_id
		AND dcat.source = 'calibre' WHERE dc.book_id = b.id) AS calibre_copies,
	(SELECT COUNT(*) FROM delete_requests dq WHERE dq.book_id = b.id AND dq.status = 'pending') AS delete_requests,
	COALESCE((SELECT GROUP_CONCAT(cf.key, ',') FROM book_flags bf JOIN custom_flags cf ON cf.id = bf.flag_id
		WHERE bf.book_id = b.id), '') AS custom_flags,
	COALESCE((SELECT GROUP_CONCAT(bc.key || ':' || bc.source, ',') FROM book_content bc
		WHERE bc.book_id = b.id), '') AS content`

// UpsertBook inserts a book or returns the existing one with the same NormKey,
// filling in any metadata the stored row is missing. Returns the book id.
// Series numbering in the title ("01 - Dune") is stored as the series number.
func (s *Store) UpsertBook(title, author, isbn, description string) (int64, error) {
	// "**" is bold marking left over from lists copied out of AI chats.
	title, author = strings.ReplaceAll(title, "**", ""), strings.ReplaceAll(author, "**", "")
	t := titles.Parse(titles.WithoutAuthor(title, author))
	if t.Title == "" {
		return 0, errors.New("title required")
	}
	key := s.aliasKey(NormKey(t.Title, author)) // a title merged into another book joins it
	_, err := s.DB.Exec(`INSERT INTO books (norm_key, title, author, isbn, description, series, series_index)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(norm_key) DO UPDATE SET
			author = CASE WHEN books.author = '' THEN excluded.author ELSE books.author END,
			isbn = CASE WHEN books.isbn = '' THEN excluded.isbn ELSE books.isbn END,
			description = CASE WHEN books.description = '' THEN excluded.description ELSE books.description END,
			series = CASE WHEN books.series = '' THEN excluded.series ELSE books.series END,
			series_index = CASE WHEN books.series_index = 0 THEN excluded.series_index ELSE books.series_index END,
			updated_at = CURRENT_TIMESTAMP`,
		key, t.Title, strings.TrimSpace(author), strings.TrimSpace(isbn), strings.TrimSpace(description), t.Series, t.Index)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.DB.Get(&id, `SELECT id FROM books WHERE norm_key = ?`, key)
	return id, err
}

// AddCopy links a book to a catalog location (idempotent).
func (s *Store) AddCopy(catalogID, bookID int64, path, format, externalID string) error {
	_, err := s.DB.Exec(`INSERT INTO catalog_books (catalog_id, book_id, path, format, external_id)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
		catalogID, bookID, path, strings.ToLower(format), externalID)
	return err
}

// DropEmptyPaths removes catalog links stored without a path (older syncs).
func (s *Store) DropEmptyPaths(catalogID int64) error {
	_, err := s.DB.Exec(`DELETE FROM catalog_books WHERE catalog_id = ? AND path = ''`, catalogID)
	return err
}

// PruneCatalog drops catalog links whose external ids are no longer present
// (e.g. books deleted from Calibre), then deletes orphaned books.
func (s *Store) PruneCatalog(catalogID int64, keepExternalIDs map[string]bool) (int, error) {
	var ids []string
	if err := s.DB.Select(&ids, `SELECT DISTINCT external_id FROM catalog_books WHERE catalog_id = ?`, catalogID); err != nil {
		return 0, err
	}
	removed := 0
	for _, id := range ids {
		if keepExternalIDs[id] {
			continue
		}
		if _, err := s.DB.Exec(`DELETE FROM catalog_books WHERE catalog_id = ? AND external_id = ?`, catalogID, id); err != nil {
			return removed, err
		}
		removed++
	}
	_, err := s.DB.Exec(`DELETE FROM books WHERE ` + looseBooks)
	return removed, err
}

// BookByID returns a book, or ErrNotFound if it doesn't exist or is hidden by
// the viewer's content rules (viewer may be nil for internal callers).
func (s *Store) BookByID(id int64, viewer *User) (*Book, error) {
	where, args := visibility(viewer, true)
	q := `SELECT ` + bookCols + derivedCols + `, '' AS catalogs FROM books b WHERE b.id = ?` + where
	var b Book
	err := s.DB.Get(&b, q, append([]any{id}, args...)...)
	if errors.Is(err, sql.ErrNoRows) && viewer != nil && !viewer.IsFriend() && s.onNightstand(viewer.ID, id) {
		where, args = visibilityFor(viewer, true, true)
		err = s.DB.Get(&b, `SELECT `+bookCols+derivedCols+`, '' AS catalogs FROM books b WHERE b.id = ?`+where, append([]any{id}, args...)...)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	HideFamily(viewer, &b)
	return &b, err
}

func (s *Store) onNightstand(userID, bookID int64) bool {
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(*) FROM queue_items WHERE user_id = ? AND book_id = ? AND hidden = 0`, userID, bookID)
	return n > 0
}

func (s *Store) BookCopies(bookID int64) ([]BookCopy, error) {
	var cs []BookCopy
	err := s.DB.Select(&cs, `SELECT * FROM (SELECT cb.catalog_id, c.name AS catalog_name, c.source, cb.path,
		cb.format, cb.external_id, '' AS from_box FROM catalog_books cb JOIN catalogs c ON c.id = cb.catalog_id
		WHERE cb.book_id = ?
		UNION ALL
		SELECT cb.catalog_id, c.name, c.source, cb.path, cb.format, cb.external_id, bx.title
		FROM box_members m JOIN books bx ON bx.id = m.box_id JOIN catalog_books cb ON cb.book_id = m.box_id
		JOIN catalogs c ON c.id = cb.catalog_id WHERE m.book_id = ?) ORDER BY from_box != '', catalog_name, from_box`, bookID, bookID)
	return cs, err
}

// Originals are a book's own files. The file of a box set that has the book too only counts when there is no other.
func Originals(copies []BookCopy) []BookCopy {
	own := slices.DeleteFunc(slices.Clone(copies), func(c BookCopy) bool { return c.FromBox != "" || c.Source != "calibre" || c.Path == "" })
	if len(own) > 0 {
		return own
	}
	return copies
}

// OwnCopies are a book's own copies, without a box set's: for anything that
// deletes or writes to Calibre (a book of a box set mustn't touch the box).
func (s *Store) OwnCopies(bookID int64) ([]BookCopy, error) {
	all, err := s.BookCopies(bookID)
	own := all[:0]
	for _, c := range all {
		if c.FromBox == "" {
			own = append(own, c)
		}
	}
	return own, err
}

// SetApproved marks a book "OK" (shown despite filters and content rules) or
// clears the mark. by records which parent did it.
func (s *Store) SetApproved(id int64, approved bool, by string) error {
	if !approved {
		by = ""
	}
	_, err := s.DB.Exec(`UPDATE books SET approved = ?, approved_by = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`, approved, by, id)
	return err
}

func (s *Store) SetBlurb(id int64, blurb string) error {
	_, err := s.DB.Exec(`UPDATE books SET blurb = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, blurb, id)
	return err
}

func (s *Store) SetStatus(id int64, status, errMsg string) error {
	_, err := s.DB.Exec(`UPDATE books SET status = ?, analysis_error = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`, status, errMsg, id)
	return err
}

// SaveAnalysis persists an LLM verdict and marks the book analyzed.
func (s *Store) SaveAnalysis(id int64, a Analysis) error {
	if a.SpiceLevel != nil {
		a.Classification = ClassificationForSpice(*a.SpiceLevel)
	}
	if a.Confidence == "" && (strings.HasPrefix(a.Model, DeepModelPrefix) || strings.HasPrefix(a.Model, "manual:")) {
		a.Confidence = "high" // the whole book was read, or a parent rated it
	}
	_, err := s.DB.Exec(`UPDATE books SET status = 'analyzed', confidence = ?, spice_level = ?, spice_reason = ?, classification = ?,
		nudity = ?, solo_acts = ?, heavy_innuendo = ?, playful_fantasy = ?, dark_occult = ?, demonic_presence = ?,
		summary_verdict = ?, premise = CASE WHEN ? != '' THEN ? ELSE premise END, analysis_model = ?, analysis_error = '', rules_version = ?,
		flags_version = ?, rated_modified = (SELECT COALESCE(MAX(modified), '') FROM catalog_books WHERE book_id = ?),
		analyzed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		a.Confidence, a.SpiceLevel, strings.TrimSpace(a.SpiceReason), a.Classification, a.Nudity, a.SoloActs, a.HeavyInnuendo,
		a.PlayfulFantasy, a.DarkOccult, a.DemonicPresence, a.SummaryVerdict, a.Premise, a.Premise, a.Model, RulesVersion,
		s.FlagsVersion(), id, id)
	if err != nil {
		return err
	}
	if err := s.setBookFlags(id, a.CustomFlags); err != nil {
		return err
	}
	if a.ContentSource == "" {
		return nil // a rating that didn't check content items keeps the old ones
	}
	return s.setBookContent(id, a.Content, a.ContentSource, a.ContentAmounts)
}

// BooksCreatedSince counts books first added at or after t (e.g. by a sync).
func (s *Store) BooksCreatedSince(t time.Time) int {
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(*) FROM books WHERE created_at >= ?`, sqlTime(t))
	return n
}

// QueueForAnalysis flips up to limit pending books to 'queued' and returns
// their ids: books in someone's Nightstand or wishlist first, then the newest.
func (s *Store) QueueForAnalysis(limit int) ([]int64, error) {
	var ids []int64
	if err := s.DB.Select(&ids, `SELECT id FROM books b WHERE status = 'pending' AND NOT `+discoverOnlyCond+`
		ORDER BY `+rateOrder+` LIMIT ?`, limit); err != nil {
		return nil, err
	}
	for _, id := range ids {
		if err := s.SetStatus(id, "queued", ""); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

// InterruptedRatings lists the books a shutdown left mid-rating (being rated first, then the ones waiting), to be queued again.
func (s *Store) InterruptedRatings() []int64 {
	var ids []int64
	_ = s.DB.Select(&ids, `SELECT id FROM books WHERE status IN ('processing', 'queued') ORDER BY status = 'queued', id`)
	return ids
}

// ResetQueued returns queued/processing books to pending (wipe analysis queue).
func (s *Store) ResetQueued() (int64, error) {
	res, err := s.DB.Exec(`UPDATE books SET status = 'pending' WHERE status IN ('queued', 'processing')`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// StatusCounts returns the number of books per analysis status.
func (s *Store) StatusCounts() (map[string]int, error) {
	var rows []struct {
		Status string `db:"status"`
		N      int    `db:"n"`
	}
	if err := s.DB.Select(&rows, `SELECT status, COUNT(*) AS n FROM books b WHERE NOT `+discoverOnlyCond+` GROUP BY status`); err != nil {
		return nil, err
	}
	out := map[string]int{"pending": 0, "queued": 0, "processing": 0, "analyzed": 0, "error": 0}
	for _, r := range rows {
		out[r.Status] = r.N
	}
	return out, nil
}
