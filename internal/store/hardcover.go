package store

import (
	"strings"
	"time"
)

// Hardcover sync (pull): what someone is reading and has read on Hardcover
// becomes progress in NovelCheck, and moves books already in their Nightstand.

// KeyHardcoverSynced is when (RFC 3339) a person's Hardcover last synced.
func hardcoverSyncedKey(userID int64) string { return "hardcover_synced_" + itoa64(userID) }

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

// HardcoverToken is someone's saved token ("" = not connected).
func (s *Store) HardcoverToken(userID int64) string {
	var t string
	_ = s.DB.Get(&t, `SELECT hardcover_token FROM users WHERE id = ?`, userID)
	return t
}

// SetHardcoverToken saves ("" removes) the token; removing also forgets what was synced.
func (s *Store) SetHardcoverToken(userID int64, token string) error {
	if _, err := s.DB.Exec(`UPDATE users SET hardcover_token = ? WHERE id = ?`, token, userID); err != nil {
		return err
	}
	if token == "" {
		_, err := s.DB.Exec(`DELETE FROM hardcover_books WHERE user_id = ?`, userID)
		return err
	}
	return nil
}

// HardcoverUsers lists the people with a token.
func (s *Store) HardcoverUsers() []int64 {
	ids := []int64{}
	_ = s.DB.Select(&ids, `SELECT id FROM users WHERE hardcover_token != ''`)
	return ids
}

// HardcoverBook is one book from someone's Hardcover shelves.
type HardcoverBook struct {
	Title, Authors string
	ISBNs          []string
	Status         int
	Percent        float64
	Rating         float64 // their stars on Hardcover (0 = none)
	FinishedAt     string  // the day they finished it ("" = unknown)
	Pages          int
	UpdatedAt      int64
}

// matchHardcover finds the library book for a Hardcover one: by ISBN, else
// by title and author.
func (s *Store) matchHardcover(b HardcoverBook) int64 {
	for _, isbn := range b.ISBNs {
		var id int64
		if isbn != "" && s.DB.Get(&id, `SELECT id FROM books WHERE isbn = ? LIMIT 1`, isbn) == nil {
			return id
		}
	}
	return s.MatchBook(b.Title, b.Authors)
}

// SaveHardcover replaces someone's Hardcover books with a new sync's and
// moves their Nightstand along: a book there that was started (or finished) on
// Hardcover since it was queued becomes Reading (or Finished). It never adds
// books to your Nightstand and says how many matched the library.
func (s *Store) SaveHardcover(userID int64, books []HardcoverBook) (int, error) {
	ids := make([]int64, len(books))
	for i, b := range books {
		ids[i] = s.matchHardcover(b)
	}
	// With two-way sync on, a book that newly shows as Want to read at Hardcover joins the Nightstand (a few at
	// a time, only books that are in the library, never one that was already seen as wanted: removing it from
	// the Nightstand sticks).
	twoWay := s.HardcoverPush(userID)
	wasWanted := map[int64]bool{}
	var prev []int64
	_ = s.DB.Select(&prev, `SELECT book_id FROM hardcover_books WHERE user_id = ? AND status = 1 AND book_id IS NOT NULL`, userID)
	for _, id := range prev {
		wasWanted[id] = true
	}
	owned := map[int64]bool{}
	for i, b := range books {
		if twoWay && b.Status == 1 && ids[i] > 0 && !wasWanted[ids[i]] && s.Owned(ids[i]) {
			owned[ids[i]] = true
		}
	}
	added := 0
	tx, err := s.DB.Beginx()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM hardcover_books WHERE user_id = ?`, userID); err != nil {
		return 0, err
	}
	matched := 0
	type hcRating struct {
		book  int64
		stars float64
	}
	var rated []hcRating // written after the commit: there is one database connection
	for i, b := range books {
		var bookID any
		if ids[i] > 0 {
			bookID = ids[i]
			matched++
		}
		if _, err := tx.Exec(`INSERT OR REPLACE INTO hardcover_books (user_id, title, authors, isbns, book_id, status, percent, updated_at, finished_at, pages, rating)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, userID, b.Title, b.Authors, strings.Join(b.ISBNs, ","), bookID, b.Status, b.Percent, b.UpdatedAt, b.FinishedAt, b.Pages, b.Rating); err != nil {
			return 0, err
		}
		if ids[i] == 0 {
			continue
		}
		if b.Rating > 0 && b.Status == 3 { // a rating given at Hardcover fills a gap here; yours here is never replaced
			rated = append(rated, hcRating{ids[i], b.Rating})
		}
		switch b.Status {
		case 1:
			if owned[ids[i]] && added < 25 {
				added++
				if _, err := tx.Exec(`INSERT OR IGNORE INTO queue_items (user_id, book_id, position, delivery_note)
					SELECT ?, ?, COALESCE(MAX(position) + 1, 0), 'Want to read on Hardcover' FROM queue_items WHERE user_id = ?
					AND NOT EXISTS (SELECT 1 FROM queue_items WHERE user_id = ? AND book_id = ?)`, userID, ids[i], userID, userID, ids[i]); err != nil {
					return 0, err
				}
			}
			continue
		case 4: // paused at Hardcover: a book being read goes back to the Nightstand
			if _, err := tx.Exec(`UPDATE queue_items SET status = 'queued', delivery_note = 'Paused: from Hardcover', updated_at = CURRENT_TIMESTAMP
				WHERE user_id = ? AND book_id = ? AND status = 'reading' AND CAST(strftime('%s', updated_at) AS INTEGER) < ?`, userID, ids[i], b.UpdatedAt); err != nil {
				return 0, err
			}
			continue
		case 5:
			continue
		}
		status := "reading"
		if b.Status == 3 {
			status = "finished"
		}
		if _, err := tx.Exec(`UPDATE queue_items SET status = ?, updated_at = CURRENT_TIMESTAMP, delivery_note = 'Hardcover'
			WHERE user_id = ? AND book_id = ? AND CAST(strftime('%s', updated_at) AS INTEGER) < ?
			AND (status = 'queued' OR (status = 'reading' AND ? = 'finished'))`, status, userID, ids[i], b.UpdatedAt, status); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	for _, r := range rated {
		s.KeepHardcoverRating(userID, r.book, r.stars)
	}
	_ = s.SetSetting(hardcoverSyncedKey(userID), time.Now().UTC().Format(time.RFC3339))
	return matched, nil
}

// HardcoverStatus is what Profile shows: when it last synced and how many
// books it holds, matched or not.
func (s *Store) HardcoverStatus(userID int64) (synced string, books, matched int) {
	synced = s.Setting(hardcoverSyncedKey(userID))
	_ = s.DB.Get(&books, `SELECT COUNT(*) FROM hardcover_books WHERE user_id = ?`, userID)
	_ = s.DB.Get(&matched, `SELECT COUNT(*) FROM hardcover_books WHERE user_id = ? AND book_id IS NOT NULL`, userID)
	return
}

// LibbyLibrary is the person's library at OverDrive/Libby: its key and name ("" = none).
func (s *Store) LibbyLibrary(userID int64) (key, name string) {
	var row struct {
		Key  string `db:"libby_library"`
		Name string `db:"libby_name"`
	}
	_ = s.DB.Get(&row, `SELECT libby_library, libby_name FROM users WHERE id = ?`, userID)
	return row.Key, row.Name
}

// SetLibbyLibrary saves ("" clears) the person's library.
func (s *Store) SetLibbyLibrary(userID int64, key, name string) error {
	_, err := s.DB.Exec(`UPDATE users SET libby_library = ?, libby_name = ? WHERE id = ?`, key, name, userID)
	return err
}

// HardcoverPush reports whether the person chose to send progress to Hardcover.
func (s *Store) HardcoverPush(userID int64) bool {
	var on bool
	_ = s.DB.Get(&on, `SELECT hardcover_push FROM users WHERE id = ?`, userID)
	return on
}

// SetHardcoverPush turns sending progress on or off.
func (s *Store) SetHardcoverPush(userID int64, on bool) error {
	_, err := s.DB.Exec(`UPDATE users SET hardcover_push = ? WHERE id = ?`, on, userID)
	return err
}

// HardcoverToPush is a book whose state may need sending: reading or finished
// on your Nightstand within the last 14 days, with an ISBN, and not at Hardcover in
// that state already.
type HardcoverToPush struct {
	BookID   int64
	ISBN     string
	Title    string
	Author   string
	Status   int // 1 want to read, 2 reading, 3 read, 4 paused
	Percent  float64
	FromHere bool   // the newest progress isn't from Hardcover itself
	Day      string // read: the day it was finished ("" = unknown)
	NotRead  bool   // it was sent as read, and the person says they haven't read it
}

// HardcoverPending lists up to limit books to send, newest first.
func (s *Store) HardcoverPending(userID int64, limit int) []HardcoverToPush {
	var rows []struct {
		BookID int64  `db:"book_id"`
		ISBN   string `db:"isbn"`
		Title  string `db:"title"`
		Author string `db:"author"`
		Status string `db:"status"`
		Note   string `db:"delivery_note"`
		Sent   int    `db:"sent_status"`
		Pages  int    `db:"sent_pages"`
		Day    string `db:"sent_day"`
		There  string `db:"there"` // the finish day at Hardcover, as of the last sync
		Not    bool   `db:"not_read"`
	}
	_ = s.DB.Select(&rows, `SELECT q.book_id, b.isbn, b.title, b.author, q.status, q.delivery_note, COALESCE(p.status, 0) AS sent_status, COALESCE(p.pages, 0) AS sent_pages,
			COALESCE(p.day, '') AS sent_day, COALESCE((SELECT MAX(h.finished_at) FROM hardcover_books h WHERE h.user_id = q.user_id AND h.book_id = q.book_id AND h.status = 3), '') AS there,
			EXISTS (SELECT 1 FROM not_read n WHERE n.user_id = q.user_id AND n.book_id = q.book_id) AS not_read
		FROM queue_items q JOIN books b ON b.id = q.book_id LEFT JOIN hardcover_pushed p ON p.user_id = q.user_id AND p.book_id = q.book_id
		WHERE q.user_id = ? AND ((q.status IN ('reading', 'finished') AND q.updated_at >= datetime('now', '-14 days')) OR q.status = 'queued')
		AND (b.isbn != '' OR (b.title != '' AND b.author != '')) ORDER BY CASE q.status WHEN 'queued' THEN 1 ELSE 0 END, q.updated_at DESC LIMIT ?`, userID, limit*3)
	progress, read := s.ReadingProgress(userID), s.BooksRead(userID)
	var out []HardcoverToPush
	for _, r := range rows {
		status, pct := 2, 0.0
		pr, ok := progress[r.BookID]
		switch {
		case r.Status == "finished":
			status, pct = 3, 1
		case r.Status == "queued": // on the Nightstand, not started: Want to read; or put aside (see PauseQueueItem): Paused
			status = 1
			if strings.HasPrefix(r.Note, "Paused") {
				status = 4
			}
		case ok:
			pct = pr.Percent
		}
		if ok && pr.Device == "Hardcover" && status == 2 {
			continue // Hardcover is already where the reader is
		}
		day := ""
		if status == 3 {
			day = read[r.BookID]
			late := day != "" && day < r.There && day != r.Day // NovelCheck sent the day of its sync, and it was finished before that
			if r.Sent == 3 && !late || r.Sent != 3 && r.There != "" {
				continue
			}
		} else if r.Sent == status && (status != 2 || int(pct*100) == r.Pages) {
			continue
		}
		out = append(out, HardcoverToPush{BookID: r.BookID, ISBN: r.ISBN, Title: r.Title, Author: r.Author, Status: status, Percent: pct, FromHere: true,
			Day: day, NotRead: r.Sent == 3 && r.Not})
		if len(out) >= limit {
			break
		}
	}
	return out
}

// MarkHardcoverPushed remembers what was sent for a book (pages holds the percent sent).
func (s *Store) MarkHardcoverPushed(userID int64, p HardcoverToPush) {
	_, _ = s.DB.Exec(`INSERT INTO hardcover_pushed (user_id, book_id, status, pages, day) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (user_id, book_id) DO UPDATE SET status = excluded.status, pages = excluded.pages, day = excluded.day`,
		userID, p.BookID, p.Status, int(p.Percent*100), p.Day)
}

func hardcoverGoalsKey(userID int64) string { return "hardcover_goals_" + itoa64(userID) }

// SetHardcoverGoals keeps the person's reading goals from Hardcover (JSON, as received).
func (s *Store) SetHardcoverGoals(userID int64, jsonText string) error {
	return s.SetSetting(hardcoverGoalsKey(userID), jsonText)
}

// HardcoverGoals returns the kept reading goals (JSON; "" when there are none).
func (s *Store) HardcoverGoals(userID int64) string { return s.Setting(hardcoverGoalsKey(userID)) }

// HardcoverRead is a book the person finished according to Hardcover, with the day.
type HardcoverRead struct {
	Title    string  `db:"title" json:"title"`
	Author   string  `db:"authors" json:"author"`
	BookID   *int64  `db:"book_id" json:"book_id"`
	Finished string  `db:"finished_at" json:"finished"`
	Pages    int     `db:"pages" json:"pages"`
	Rating   float64 `db:"rating" json:"rating,omitempty"`
}

// HardcoverFinished lists the books Hardcover says the person finished, on a known day: for a book of the library the day
// every page shows (books_read), as Hardcover often hears of it later.
func (s *Store) HardcoverFinished(userID int64) []HardcoverRead {
	out := []HardcoverRead{}
	_ = s.DB.Select(&out, `SELECT * FROM (SELECT h.title, h.authors, h.book_id,
			IIF(h.book_id IS NULL, h.finished_at, COALESCE((SELECT MAX(r.day) FROM books_read r WHERE r.user_id = h.user_id AND r.book_id = h.book_id), '')) AS finished_at,
			CASE WHEN h.pages > 0 THEN h.pages ELSE COALESCE((SELECT b.hc_pages FROM books b WHERE b.id = h.book_id), 0) END AS pages, h.rating
			FROM hardcover_books h WHERE h.user_id = ? AND h.status = 3)
		WHERE finished_at != '' ORDER BY finished_at DESC`, userID)
	return out
}
