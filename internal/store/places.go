package store

import "strings"

// Where someone is in a book, whichever copy of it they read on whichever reader. Progress sync keeps a place by the file's
// fingerprint, so by itself it only joins readers that hold the very same file.

// docsSQL is which book a fingerprint belongs to: the library's files and what was sent to a reader, and the files a person's
// readers list. It takes the person's id.
const docsSQL = `(SELECT document, book_id FROM kosync_docs
	UNION SELECT b.md5, b.book_id FROM device_books b WHERE b.user_id = ? AND b.md5 != '' AND b.book_id IS NOT NULL AND b.ignored = 0
		AND NOT EXISTS (SELECT 1 FROM kosync_docs k WHERE k.document = b.md5))`

// DocBookFor is DocBook with what the person's readers list too.
func (s *Store) DocBookFor(userID int64, document string) int64 {
	var id int64
	_ = s.DB.Get(&id, `SELECT book_id FROM `+docsSQL+` WHERE document = ?`, userID, document)
	return id
}

// SyncedPlace is a file whose place was synced, the reader that did it last, and its book.
type SyncedPlace struct {
	Document string `db:"document"`
	Device   string `db:"device"`
	BookID   int64  `db:"book_id"`
	Title    string `db:"title"`
}

// PlacesSince lists the files a person synced a place in since a time (Unix), the newest first.
func (s *Store) PlacesSince(userID, since int64) (out []SyncedPlace) {
	_ = s.DB.Select(&out, `SELECT p.document, p.device, d.book_id, b.title FROM kosync_progress p JOIN `+docsSQL+` d ON d.document = p.document
		JOIN books b ON b.id = d.book_id WHERE p.user_id = ? AND p.updated_at >= ? ORDER BY p.updated_at DESC`, userID, userID, since)
	return out
}

// ReaderFile is what one of a person's readers calls the file with a fingerprint ("" when none lists it).
func (s *Store) ReaderFile(userID int64, document string) string {
	var name string
	_ = s.DB.Get(&name, `SELECT filename FROM device_books WHERE user_id = ? AND md5 = ? LIMIT 1`, userID, document)
	return name
}

// AppDeviceID signs a place from a reader app's list of books: a whole percentage, without a place in the file.
const AppDeviceID = "novelcheck-app"

// NewestPlace is own (the place kept for one copy of a book, or none) or the newer place someone has in another copy, leaving
// out what a device signed (deviceID, "" for none). The Kindle app's list counts too and, with xteink, the Xteink app's. When a
// list came is known better than when the book was read, so a list never takes anyone back.
func (s *Store) NewestPlace(userID, bookID int64, own KosyncProgress, deviceID string, xteink bool) KosyncProgress {
	var rows []KosyncProgress
	_ = s.DB.Select(&rows, `SELECT p.document, p.progress, p.percentage, p.device, p.device_id, p.updated_at
		FROM kosync_progress p JOIN `+docsSQL+` d ON d.document = p.document
		WHERE p.user_id = ? AND d.book_id = ? AND p.document != ? AND (? = '' OR p.device_id != ?)
		UNION ALL
		SELECT '', '', b.percent, IIF(i.plugin_version LIKE 'app %', 'Kindle', b.device), ?, b.opened_at
		FROM device_books b JOIN device_info i ON i.user_id = b.user_id AND i.device = b.device
			AND (i.plugin_version LIKE 'app %' OR ? AND i.plugin_version LIKE 'xteink %')
		WHERE b.user_id = ? AND b.book_id = ? AND b.ignored = 0 AND b.percent > 0 AND b.opened_at > 0
		ORDER BY updated_at`, userID, userID, bookID, own.Document, deviceID, deviceID, AppDeviceID, xteink, userID, bookID)
	for _, p := range rows {
		if takesOver(p.Percentage, p.Timestamp, own.Percentage, own.Timestamp) && (p.DeviceID != AppDeviceID || p.Percentage > own.Percentage) {
			own = p
		}
	}
	return own
}

// IsXteinkSync says whether a place is signed by an Xteink's own progress sync: by the name of its firmware.
func IsXteinkSync(device string) bool { return strings.EqualFold(strings.TrimSpace(device), "GanCao") }

// DeviceName is what a reader is called: the name it signs with ("KindlePaperWhite5"), and for an Xteink's own sync the name
// given in its app.
func (s *Store) DeviceName(userID int64, d string) string {
	d = strings.TrimSpace(d)
	if d == "" {
		return "KOReader"
	}
	if !IsXteinkSync(d) {
		return d
	}
	if names := s.xteinks(userID); len(names) == 1 {
		return names[0]
	}
	return "Xteink"
}

func (s *Store) xteinks(userID int64) (names []string) {
	_ = s.DB.Select(&names, `SELECT device FROM device_info WHERE user_id = ? AND plugin_version LIKE 'xteink %'`, userID)
	return names
}

// XteinkNames is every name, in small letters, that a synced place of a person's Xteinks may have.
func (s *Store) XteinkNames(userID int64) map[string]bool {
	out := map[string]bool{"gancao": true, "xteink": true}
	for _, n := range s.xteinks(userID) {
		out[strings.ToLower(n)] = true
	}
	return out
}

// LinkXteinkFiles finds the book of a file that an Xteink's own sync knows and NovelCheck doesn't (it wasn't downloaded from
// here, and that sync sends no title). The app on the reader says how far the book being read is: when exactly one of its books
// moved to that percentage since, the file is that book.
func (s *Store) LinkXteinkFiles(userID int64) {
	var rows []struct {
		Document string `db:"document"`
		Book     int64  `db:"book"`
	}
	_ = s.DB.Select(&rows, `SELECT p.document, MIN(b.book_id) AS book FROM kosync_progress p
		JOIN device_books b ON b.user_id = p.user_id AND b.md5 = '' AND b.book_id IS NOT NULL AND b.ignored = 0
			AND ABS(b.percent - p.percentage) < 0.011 AND b.opened_at BETWEEN p.updated_at - 900 AND p.updated_at + 86400
		JOIN device_info i ON i.user_id = b.user_id AND i.device = b.device AND i.plugin_version LIKE 'xteink %'
		WHERE p.user_id = ? AND LOWER(p.device) = 'gancao' AND p.percentage > 0.02
			AND NOT EXISTS (SELECT 1 FROM kosync_docs k WHERE k.document = p.document)
		GROUP BY p.document HAVING COUNT(DISTINCT b.book_id) = 1`, userID)
	for _, r := range rows {
		s.SetDocBook(r.Document, r.Book)
	}
}
