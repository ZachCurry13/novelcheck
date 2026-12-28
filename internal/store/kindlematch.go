package store

import (
	"path/filepath"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/titles"
)

// What a person decided about a book on their e-reader: this is that library
// book, or this is not a book at all. It is kept by the file's fingerprint
// (else its name), so the choice survives every later report and sync.

type override struct {
	BookID  int64 `db:"book_id"`
	Ignored bool  `db:"ignored"`
}

func (s *Store) override(userID int64, key string) (override, bool) {
	var o override
	if s.DB.Get(&o, `SELECT book_id, ignored FROM kindle_overrides WHERE user_id = ? AND key = ?`, userID, key) != nil {
		return override{}, false
	}
	return o, true
}

func deviceKey(md5, filename string) string {
	if md5 != "" {
		return md5
	}
	return "f:" + strings.ToLower(filename)
}

func koKey(md5, title, authors string) string {
	if md5 != "" {
		return md5
	}
	return "k:" + NormKey(title, authors)
}

// findForDevice is the library book for a file on a device (0 if none) and
// whether the person marked it "not a book". Order: their own choice, the
// file's fingerprint, the book's own title and author (read by the plugin),
// then guesses from the file name and the words in it.
func (s *Store) findForDevice(userID int64, b DeviceBook) (int64, bool) {
	id, ignored, _ := s.matchDevice(userID, b)
	return id, ignored
}

// matchDevice is findForDevice with how the book was found (for the bug link: a wrong match can then be traced):
// "tool", "choice", "fingerprint" (or the Amazon ID), "title and author", "file name", "title only", "words" or "".
func (s *Store) matchDevice(userID int64, b DeviceBook) (int64, bool, string) {
	id, ignored, how := s.matchDeviceRaw(userID, b)
	if id > 0 && how != "choice" && s.wrongFor(userID, deviceKey(b.MD5, b.Filename), id) {
		return 0, false, "" // the person said it isn't this book
	}
	return id, ignored, how
}

func (s *Store) wrongFor(userID int64, key string, bookID int64) bool {
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(*) FROM device_wrong WHERE user_id = ? AND key = ? AND book_id = ?`, userID, key, bookID)
	return n > 0
}

func (s *Store) matchDeviceRaw(userID int64, b DeviceBook) (int64, bool, string) {
	if kindleTool(b) { // KUAL, KOReader and the like sit among the documents but are not books
		return 0, true, "tool"
	}
	if o, ok := s.override(userID, deviceKey(b.MD5, b.Filename)); ok {
		if o.Ignored || o.BookID == 0 || s.bookExists(o.BookID) { // a choice about a book since merged away or deleted is no choice
			return o.BookID, o.Ignored, "choice"
		}
	}
	if b.MD5 != "" {
		if id := s.DocBook(b.MD5); id > 0 && s.bookExists(id) {
			return id, false, "fingerprint"
		}
	}
	if b.Author != "" && b.Title != "" {
		if id := s.MatchBook(b.Title, b.Author); id > 0 {
			return id, false, "title and author"
		}
	}
	guesses := titles.FromFilename(b.Filename)
	if b.Title != "" {
		guesses = append(guesses, titles.Guess{Title: b.Title})
	}
	for _, g := range guesses { // readings with an author first: the library must agree on the author too
		if g.Author != "" {
			if id := s.MatchBook(g.Title, g.Author); id > 0 {
				return id, false, "file name"
			}
		}
	}
	for _, g := range guesses {
		if g.Author == "" {
			if id := s.MatchBook(g.Title, ""); id > 0 {
				return id, false, "title only"
			}
		}
	}
	if id := s.matchWords([2]string{b.Title, b.Author}, [2]string{wholeName(b.Filename)}); id > 0 {
		return id, false, "words"
	}
	return 0, false, ""
}

// UnlinkDevice is "Wrong book?": the e-reader's book is not the library book wrong. That is kept (later reports never
// link them again, but may find the right book), and a fingerprint or Amazon ID that led to the wrong book is
// forgotten, for everyone.
func (s *Store) UnlinkDevice(userID int64, ref MatchRef, wrong int64) error {
	key := deviceKey(ref.MD5, ref.Filename)
	if _, err := s.DB.Exec(`INSERT OR IGNORE INTO device_wrong (user_id, key, book_id) VALUES (?, ?, ?)`, userID, key, wrong); err != nil {
		return err
	}
	_, _ = s.DB.Exec(`DELETE FROM kindle_overrides WHERE user_id = ? AND key = ? AND book_id = ?`, userID, key, wrong) // a choice of it is undone
	if ref.MD5 != "" {
		_, _ = s.DB.Exec(`DELETE FROM kosync_docs WHERE document = ? AND book_id = ?`, ref.MD5, wrong)
		_, err := s.DB.Exec(`UPDATE device_books SET book_id = NULL, matched_by = 'choice' WHERE user_id = ? AND md5 = ? AND book_id = ?`, userID, ref.MD5, wrong)
		return err
	}
	_, err := s.DB.Exec(`UPDATE device_books SET book_id = NULL, matched_by = 'choice' WHERE user_id = ? AND device = ? AND filename = ? AND book_id = ?`,
		userID, ref.Device, ref.Filename, wrong)
	return err
}

// MatchRef names one book on an e-reader.
type MatchRef struct {
	Kind     string `json:"kind"` // "device" (a file the plugin reported) or "koreader" (from the statistics)
	Device   string `json:"device"`
	Filename string `json:"filename"`
	Title    string `json:"title"`
	Authors  string `json:"authors"`
	MD5      string `json:"md5"`
}

// ApplyMatch records the person's choice for a book (bookID, or ignored for
// "not a book"; neither forgets an earlier choice) and applies it now.
func (s *Store) ApplyMatch(userID int64, ref MatchRef, bookID int64, ignored bool) error {
	key := deviceKey(ref.MD5, ref.Filename)
	if ref.Kind == "koreader" {
		key = koKey(ref.MD5, ref.Title, ref.Authors)
	}
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if bookID == 0 && !ignored {
		if _, err := tx.Exec(`DELETE FROM kindle_overrides WHERE user_id = ? AND key = ?`, userID, key); err != nil {
			return err
		}
	} else if _, err := tx.Exec(`INSERT OR REPLACE INTO kindle_overrides (user_id, key, book_id, ignored) VALUES (?, ?, ?, ?)`, userID, key, bookID, ignored); err != nil {
		return err
	}
	var id any
	if bookID > 0 {
		id = bookID
	}
	if ref.MD5 != "" { // the same file wherever it shows up
		if _, err := tx.Exec(`UPDATE device_books SET book_id = ?, ignored = ? WHERE user_id = ? AND md5 = ?`, id, ignored, userID, ref.MD5); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE koreader_books SET book_id = ?, ignored = ? WHERE user_id = ? AND md5 = ?`, id, ignored, userID, ref.MD5); err != nil {
			return err
		}
	} else if ref.Kind == "koreader" {
		if _, err := tx.Exec(`UPDATE koreader_books SET book_id = ?, ignored = ? WHERE user_id = ? AND title = ? AND authors = ?`, id, ignored, userID, ref.Title, ref.Authors); err != nil {
			return err
		}
	} else if _, err := tx.Exec(`UPDATE device_books SET book_id = ?, ignored = ? WHERE user_id = ? AND device = ? AND filename = ?`, id, ignored, userID, ref.Device, ref.Filename); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if bookID > 0 && ref.MD5 != "" {
		s.SetDocBook(ref.MD5, bookID) // progress sync finds the book by its file too
	}
	return nil
}

func (s *Store) bookExists(id int64) bool {
	var n int
	return s.DB.Get(&n, `SELECT COUNT(*) FROM books WHERE id = ?`, id) == nil && n > 0
}

// kindleTool says whether a "book" on a Kindle is really a tool's launcher (KUAL, KindleForge, KOReader, NovelCheck's own).
func kindleTool(b DeviceBook) bool {
	name := strings.ToLower(strings.TrimSuffix(b.Filename, filepath.Ext(b.Filename)))
	for _, t := range []string{"kual", "koreader", "kindleforge", "novelcheck"} {
		if name == t || strings.HasPrefix(name, t+"-") || strings.HasPrefix(name, t+"_") || (b.Author == "" && strings.ToLower(strings.TrimSpace(b.Title)) == t) {
			return true
		}
	}
	return false
}
