package store

import (
	"cmp"
	"slices"
	"strings"
)

// Reading progress: how far someone is in their books, from KOReader's
// progress sync (per device, as they read) and from KOReader's reading
// statistics (every book opened on their devices, synced to NovelCheck).
// The newest word wins.

// Progress is how far someone is in a book.
type Progress struct {
	Percent float64 `json:"percent"` // 0..1
	Device  string  `json:"device"`  // where, when known ("Kindle", "KOReader")
	At      int64   `json:"at"`      // Unix seconds
	Reader  string  `json:"-"`       // the name that reader reports under
	Here    bool    `json:"-"`       // it is the reader that asks (ProgressFor)
}

// KOReaderBook is a book opened on someone's KOReader devices.
type KOReaderBook struct {
	Title       string  `db:"title" json:"title"`
	Authors     string  `db:"authors" json:"authors"`
	MD5         string  `db:"md5" json:"-"`
	BookID      *int64  `db:"book_id" json:"book_id"`
	Pages       int     `db:"pages" json:"pages"`
	Percent     float64 `db:"percent" json:"percent"`
	ReadSeconds int64   `db:"read_seconds" json:"read_seconds"`
	LastOpen    int64   `db:"last_open" json:"last_open"`
	Highlights  int     `db:"highlights" json:"highlights"`
	Notes       int     `db:"notes" json:"notes"`
	Ignored     bool    `db:"ignored" json:"-"` // the person marked it "not a book"
	Owned       bool    `db:"-" json:"owned"`   // in the family's library (not just looked up)
}

// SaveKOReaderBooks replaces someone's KOReader books with a new sync's,
// matching each to the library (by the file's fingerprint, else by title
// and author). Books already in their Nightstand move along: opened since they
// were queued → Reading, and finished → Finished. It says how many were
// matched.
func (s *Store) SaveKOReaderBooks(userID int64, books []KOReaderBook) (int, error) {
	done := make([]bool, len(books))
	for i := range books {
		id := int64(0)
		if o, ok := s.override(userID, koKey(books[i].MD5, books[i].Title, books[i].Authors)); ok { // the person's own choice
			id, books[i].Ignored = o.BookID, o.Ignored
		} else {
			if books[i].MD5 != "" {
				id = s.DocBook(books[i].MD5)
			}
			if id == 0 {
				id = s.MatchNamed(books[i].Title, books[i].Authors)
			}
		}
		if id > 0 {
			books[i].BookID = &id
			done[i] = s.AtEnd(id, books[i].Percent)
		}
	}
	tx, err := s.DB.Beginx()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM koreader_books WHERE user_id = ?`, userID); err != nil {
		return 0, err
	}
	matched := 0
	for i, b := range books {
		if _, err := tx.Exec(`INSERT OR REPLACE INTO koreader_books (user_id, title, authors, md5, book_id, pages, percent, read_seconds, last_open, ignored, highlights, notes)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, userID, b.Title, b.Authors, b.MD5, b.BookID, b.Pages, b.Percent, b.ReadSeconds, b.LastOpen, b.Ignored, b.Highlights, b.Notes); err != nil {
			return 0, err
		}
		if b.BookID == nil {
			continue
		}
		matched++
		status := "reading"
		if done[i] {
			status = "finished"
		}
		// Only books already on your Nightstand, opened after they were queued: a
		// statistics file holds years of reading.
		if _, err := tx.Exec(`UPDATE queue_items SET status = ?, updated_at = CURRENT_TIMESTAMP
			WHERE user_id = ? AND book_id = ? AND CAST(strftime('%s', updated_at) AS INTEGER) < ?
			AND (status = 'queued' OR (status = 'reading' AND ? = 'finished'))`, status, userID, *b.BookID, b.LastOpen, status); err != nil {
			return 0, err
		}
	}
	return matched, tx.Commit()
}

// KOReaderBooks lists someone's KOReader books, last opened first.
func (s *Store) KOReaderBooks(userID int64, limit int) ([]KOReaderBook, error) {
	out := []KOReaderBook{}
	err := s.DB.Select(&out, `SELECT title, authors, md5, book_id, pages, percent, read_seconds, last_open, highlights, notes
		FROM koreader_books WHERE user_id = ? AND ignored = 0 ORDER BY last_open DESC, title LIMIT ?`, userID, limit)
	return out, err
}

// ReadingProgress is how far someone is in each book they've opened on a
// synced device, by book.
func (s *Store) ReadingProgress(userID int64) map[int64]Progress { return s.progress(userID, nil) }

// ProgressFor is ReadingProgress for a reader that asks. An Xteink knows its own places and gets those of the others; the Kindle
// app and the plugin get the newest of all, with Here when it is from their own Kindle. Hardcover may only repeat what NovelCheck
// sent there.
func (s *Store) ProgressFor(userID int64, device string) map[int64]Progress {
	but := map[string]bool{}
	if !s.HasDevice(userID, device) || s.KindOfDevice(userID, device) == XteinkSource {
		but = s.XteinkNames(userID)
	}
	but["hardcover"] = true
	out, own := s.progress(userID, but), s.SameReader(userID, device)
	for id, p := range out {
		p.Here = slices.Contains(own, p.Reader)
		out[id] = p
	}
	return out
}

func (s *Store) progress(userID int64, but map[string]bool) map[int64]Progress {
	var rows []struct {
		BookID  int64   `db:"book_id"`
		Percent float64 `db:"percent"`
		Device  string  `db:"device"`
		Reader  string  `db:"reader"`
		At      int64   `db:"at"`
		Stats   bool    `db:"stats"`
	}
	_ = s.DB.Select(&rows, `SELECT d.book_id, p.percentage AS percent, p.device, '' AS reader, p.updated_at AS at, 0 AS stats
		FROM kosync_progress p JOIN `+docsSQL+` d ON d.document = p.document WHERE p.user_id = ?
		UNION ALL
		SELECT k.book_id, k.percent, 'KOReader' AS device, '', k.last_open AS at, 1
		FROM koreader_books k WHERE k.user_id = ? AND k.book_id IS NOT NULL AND k.ignored = 0
		UNION ALL
		SELECT h.book_id, h.percent, 'Hardcover' AS device, '', h.updated_at AS at, 0
		FROM hardcover_books h WHERE h.user_id = ? AND h.book_id IS NOT NULL AND h.percent > 0
		UNION ALL
		SELECT d.book_id, d.percent, IIF(i.plugin_version LIKE 'app %', 'Kindle', d.device) AS device, d.device, d.opened_at AS at, 0
		FROM device_books d JOIN device_info i ON i.user_id = d.user_id AND i.device = d.device AND (i.plugin_version LIKE 'app %' OR i.plugin_version LIKE 'xteink %')
		WHERE d.user_id = ? AND d.book_id IS NOT NULL AND d.ignored = 0 AND d.percent > 0 AND d.opened_at > 0`, userID, userID, userID, userID, userID)
	out, name := map[int64]Progress{}, s.deviceNames(userID)
	for _, r := range rows {
		if but[strings.ToLower(strings.TrimSpace(r.Device))] {
			continue
		}
		cur, ok := out[r.BookID]
		if r.Stats && ok && r.Percent < cur.Percent { // opening a book at an old place makes its statistics new
			continue
		}
		if !ok || takesOver(r.Percent, r.At, cur.Percent, cur.At) {
			d := name(r.Device)
			out[r.BookID] = Progress{Percent: r.Percent, Device: d, At: r.At, Reader: cmp.Or(r.Reader, d)}
		}
	}
	return out
}

// LastKosync is when (Unix seconds) and from which device someone's KOReader
// last reported progress; at 0 means never.
func (s *Store) LastKosync(userID int64) (at int64, device string) {
	var row struct {
		At     int64  `db:"at"`
		Device string `db:"device"`
	}
	if s.DB.Get(&row, `SELECT at, device FROM reader_places WHERE user_id = ? ORDER BY at DESC LIMIT 1`, userID) == nil {
		return row.At, s.DeviceName(userID, row.Device)
	}
	return 0, ""
}
