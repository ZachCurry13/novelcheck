package store

import "strings"

// BackupBook is a library book that was on an e-reader at its last backup. The library has the file, so the backup holds only
// this note of it. BookID is 0 when the book has left the library since.
type BackupBook struct {
	Path   string `db:"path"`
	Size   int64  `db:"size"`
	BookID int64  `db:"book_id"`
}

// BackupFolder is the name of the folder with an e-reader's backup, which its notes go by as well.
func BackupFolder(device string) string {
	d := strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == 0 || r == ':' {
			return '_'
		}
		return r
	}, strings.TrimSpace(device))
	if d == "" || d == "." || d == ".." { // ".." would be every person's backups
		return "kindle"
	}
	return d
}

// BackupBooks are the library books noted for a person's e-reader.
func (s *Store) BackupBooks(userID int64, device string) []BackupBook {
	var out []BackupBook
	_ = s.DB.Select(&out, `SELECT path, size, COALESCE(book_id, 0) AS book_id FROM backup_books WHERE user_id = ? AND device = ? ORDER BY path`, userID, BackupFolder(device))
	return out
}

// BackupBookCounts is how many library books are noted for each of a person's e-readers, by its folder.
func (s *Store) BackupBookCounts(userID int64) map[string]int {
	var rows []struct {
		Device string `db:"device"`
		N      int    `db:"n"`
	}
	_ = s.DB.Select(&rows, `SELECT device, COUNT(*) AS n FROM backup_books WHERE user_id = ? GROUP BY device`, userID)
	out := map[string]int{}
	for _, r := range rows {
		out[r.Device] = r.N
	}
	return out
}

// NoteBackupBooks keeps which library books are on an e-reader. One that leaves it stays noted, as a copy would stay in the backup.
func (s *Store) NoteBackupBooks(userID int64, device string, here []BackupBook) error {
	if len(here) == 0 {
		return nil
	}
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, b := range here {
		if _, err := tx.Exec(`INSERT OR REPLACE INTO backup_books (user_id, device, path, size, book_id) VALUES (?, ?, ?, ?, ?)`,
			userID, BackupFolder(device), b.Path, b.Size, b.BookID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DropBackupBook forgets the note for a file the backup has a copy of now. It says whether there was one: the library had this
// book at an earlier backup.
func (s *Store) DropBackupBook(userID int64, device, path string) bool {
	return s.changed(`DELETE FROM backup_books WHERE user_id = ? AND device = ? AND path = ?`, userID, BackupFolder(device), path)
}

// MoveBackupBook follows a file that was moved on the e-reader.
func (s *Store) MoveBackupBook(userID int64, device, from, to string) bool {
	return s.changed(`UPDATE OR IGNORE backup_books SET path = ? WHERE user_id = ? AND device = ? AND path = ?`, to, userID, BackupFolder(device), from)
}

func (s *Store) changed(query string, args ...any) bool {
	r, err := s.DB.Exec(query, args...)
	if err != nil {
		return false
	}
	n, _ := r.RowsAffected()
	return n > 0
}

// ReaderFileBook is the book that a file on a person's e-reader is, found the way its report is and with what the person said of
// it: how it was found, and the author the e-reader gives. ignored: they set the file aside, or it is a tool and no book.
func (s *Store) ReaderFileBook(userID int64, device, filename string) (id int64, ignored bool, how, author string) {
	b := DeviceBook{Filename: filename}
	_ = s.DB.Get(&b, `SELECT md5, filename, title, author FROM device_books WHERE user_id = ? AND device = ? AND filename = ? LIMIT 1`, userID, strings.TrimSpace(device), filename)
	id, ignored, how = s.matchDevice(userID, b)
	return id, ignored, how, b.Author
}

// Resembling is a library book that a title and author may mean without it being sure: the same title by someone else, or one
// whose words fit only in part ("The Glass Harbor Trilogy"). 0 when there is none.
func (s *Store) Resembling(title, author string) int64 {
	id, perhaps := byWords(s.wordLibrary(), title, author)
	if id > 0 || perhaps > 0 {
		return max(id, perhaps)
	}
	if key, _, _ := strings.Cut(NormKey(title, ""), "|"); key != "" {
		_ = s.DB.Get(&id, `SELECT b.id FROM books b WHERE b.norm_key >= ? AND b.norm_key < ? AND `+ownedCond+` ORDER BY b.id LIMIT 1`, key+"|", key+"}")
	}
	return id
}

// RemovedTitle says whether a book with this title was taken out of Calibre through NovelCheck in the last year.
func (s *Store) RemovedTitle(title string) bool {
	key, _, _ := strings.Cut(NormKey(title, ""), "|")
	var titles []string
	_ = s.DB.Select(&titles, `SELECT title FROM calibre_removals`)
	for _, t := range titles {
		if k, _, _ := strings.Cut(NormKey(t, ""), "|"); k == key && k != "" {
			return true
		}
	}
	return false
}
