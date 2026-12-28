package store

import (
	"strings"
	"time"
)

// What's on a reader's e-readers, from the KOReader plugin's reports.

// DeviceBook is one file on a device.
type DeviceBook struct {
	MD5      string `json:"md5"`
	Filename string `json:"filename"`
	Title    string `json:"title"`
	Format   string `json:"format"`
	Size     int64  `json:"size"`
	Author   string `json:"author"` // from the book's own metadata, when the plugin could read it
	// KOReader's own "finished" mark for the book, and the day it was made ("2026-11-09").
	Finished   bool    `json:"finished"`
	FinishedOn string  `json:"finished_on"`
	Percent    float64 `json:"percent"`   // how far KOReader (or, from the Kindle app, Amazon's reader) is in it (0 to 1)
	OpenedAt   int64   `json:"opened_at"` // the Kindle app: when Amazon's reader last opened it (Unix seconds)
	OpenedOn   string  `json:"opened_on"` // an Xteink knows only the day a book was last read ("2026-12-25"): readAt works out a time
	Seconds    int64   `json:"seconds"`   // how long an Xteink had it open in all
}

// readAt gives each book of an Xteink's report a time, as the newest place counts when a book is read on two readers: now
// when its place moved since the last report, the same time as before when it didn't, and for a book new to the list the end
// of the day it was last read (now when it is the one being read). It returns the books whose place moved.
func (s *Store) readAt(userID int64, device string, books []DeviceBook, reading bool) (moved []int) {
	var was []struct {
		File    string  `db:"filename"`
		Title   string  `db:"title"`
		MD5     string  `db:"md5"`
		Percent float64 `db:"percent"`
		At      int64   `db:"opened_at"`
	}
	_ = s.DB.Select(&was, `SELECT filename, title, md5, percent, opened_at FROM device_books WHERE user_id = ? AND device = ?`, userID, device)
	before, titled := map[string]int{}, map[string]int{} // titled: the ones reported by the title in the file only
	for i, w := range was {
		before[w.File] = i
		if w.MD5 == "" {
			titled[w.Title] = i
		}
	}
	now := time.Now().Unix()
	for i := range books {
		b := &books[i]
		day, err := time.ParseInLocation("2006-01-02", b.OpenedOn, time.Local)
		if b.OpenedAt != 0 || err != nil {
			continue
		}
		at, known := before[b.Filename]
		if i, ok := titled[b.Title]; ok && was[i].Percent == b.Percent { // the app now says which download that is
			at, known = i, true
		}
		switch {
		case known && was[at].Percent != b.Percent, !known && reading:
			b.OpenedAt = now
			moved = append(moved, i)
		case known && was[at].At > 0: // 0: kept by a NovelCheck that didn't know the day yet
			b.OpenedAt = was[at].At
		default:
			b.OpenedAt = min(now, day.AddDate(0, 0, 1).Unix()-1)
		}
	}
	return moved
}

// finished says whether a book is finished by what a device tells about it, and since which day ("" when it doesn't say). An
// Xteink's own mark, which comes as 100 percent, counts only with real reading.
func (s *Store) finished(userID, bookID int64, b DeviceBook) (day string, ok bool) {
	xteink := b.OpenedOn != ""
	if xteink && b.Finished && !s.ReallyRead(userID, bookID, b.Seconds) {
		return "", false
	}
	switch day = b.FinishedOn; {
	case day != "":
	case xteink:
		day = b.OpenedOn
	case b.OpenedAt > 0: // the Kindle app
		day = time.Unix(b.OpenedAt, 0).Format("2006-01-02")
	}
	return day, b.Finished || b.OpenedAt > 0 && s.AtEnd(bookID, b.Percent)
}

// Device is an e-reader that has reported.
type Device struct {
	Name       string `db:"device" json:"name"`
	Books      int    `db:"books" json:"books"`
	InLibrary  int    `db:"in_library" json:"in_library"`
	ReportedAt int64  `db:"reported_at" json:"reported_at"`
	Plugin     string `db:"plugin_version" json:"plugin_version"`
}

// SaveDeviceInfo notes which plugin version a device runs.
func (s *Store) SaveDeviceInfo(userID int64, device, version string) {
	now := time.Now().Unix()
	_, _ = s.DB.Exec(`INSERT INTO device_info (user_id, device, plugin_version, reported_at, version_since) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(user_id, device) DO UPDATE SET
			version_since = CASE WHEN plugin_version != excluded.plugin_version THEN excluded.reported_at ELSE version_since END,
			plugin_version = excluded.plugin_version, reported_at = excluded.reported_at`, userID, device, version, now, now)
}

// SaveDeviceBooks replaces a device's list with a new report, matching each
// file to the library by its fingerprint (known from downloads) or its title.
// It returns how many matched.
func (s *Store) SaveDeviceBooks(userID int64, device string, books []DeviceBook) (int, error) {
	return s.saveDeviceBooks(userID, device, books, false)
}

// SaveDevicePlace updates the book being read in a device's list and leaves the others alone: what an Xteink says when it goes
// to sleep. It reports whether the book is in the library.
func (s *Store) SaveDevicePlace(userID int64, device string, book DeviceBook) (bool, error) {
	n, err := s.saveDeviceBooks(userID, device, []DeviceBook{book}, true)
	return n > 0, err
}

func (s *Store) saveDeviceBooks(userID int64, device string, books []DeviceBook, reading bool) (int, error) {
	ids := make([]int64, len(books))
	ignored := make([]bool, len(books))
	how := make([]string, len(books))
	for i, b := range books {
		ids[i], ignored[i], how[i] = s.matchDevice(userID, b)
	}
	moved := s.readAt(userID, device, books, reading)
	tx, err := s.DB.Beginx()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if !reading {
		if _, err := tx.Exec(`DELETE FROM device_books WHERE user_id = ? AND device = ?`, userID, device); err != nil {
			return 0, err
		}
	}
	now, matched := time.Now().Unix(), 0
	for i, b := range books {
		var bookID any
		if ids[i] > 0 {
			bookID = ids[i]
			matched++
		}
		if _, err := tx.Exec(`INSERT OR REPLACE INTO device_books (user_id, device, md5, filename, title, author, format, size, book_id, ignored, reported_at, percent, opened_at, matched_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, userID, device, b.MD5, b.Filename, b.Title, b.Author, b.Format, b.Size, bookID, ignored[i], now, b.Percent, b.OpenedAt, how[i]); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	ended := map[int]bool{}
	for i, b := range books {
		if ids[i] > 0 && !ignored[i] {
			if day, ok := s.finished(userID, ids[i], b); ok {
				ended[i] = true
				s.FinishOnDevice(userID, ids[i], day)
			}
		}
	}
	if len(moved) > 0 {
		s.LinkXteinkFiles(userID)
	}
	for _, i := range moved { // being read on the Xteink now
		if ids[i] > 0 && !ignored[i] && books[i].Percent > 0 && !books[i].Finished && !ended[i] {
			_, _ = s.SyncReading(userID, ids[i], false)
		}
	}
	for i, b := range books { // the Kindle app says how far each book is and when Amazon's reader last opened it: the reading log's estimates
		if ids[i] > 0 && !ignored[i] && b.Percent > 0 && b.OpenedAt > 0 {
			s.AddReadingMark(userID, ReadingMark{BookID: ids[i], Device: device, Pct: min(b.Percent, 1), At: b.OpenedAt})
		}
	}
	return matched, nil
}

// Devices lists someone's e-readers, most recently reported first.
func (s *Store) Devices(userID int64) []Device {
	out := []Device{}
	_ = s.DB.Select(&out, `SELECT b.device, COUNT(*) AS books, SUM(b.book_id IS NOT NULL) AS in_library, MAX(b.reported_at) AS reported_at,
		COALESCE((SELECT i.plugin_version FROM device_info i WHERE i.user_id = b.user_id AND i.device = b.device), '') AS plugin_version
		FROM device_books b WHERE b.user_id = ? AND b.ignored = 0 GROUP BY b.device ORDER BY MAX(b.reported_at) DESC`, userID)
	return out
}

// DeviceBookIDs is the library books on a device (the ones its report matched).
func (s *Store) DeviceBookIDs(userID int64, device string) []int64 {
	var ids []int64
	_ = s.DB.Select(&ids, `SELECT DISTINCT book_id FROM device_books WHERE user_id = ? AND device = ? AND book_id IS NOT NULL ORDER BY book_id`, userID, device)
	return ids
}

// DeviceFile is the file of a library book on a device ("" when it isn't there).
func (s *Store) DeviceFile(userID int64, device string, bookID int64) string {
	var name string
	_ = s.DB.Get(&name, `SELECT filename FROM device_books WHERE user_id = ? AND device = ? AND book_id = ? LIMIT 1`, userID, device, bookID)
	return name
}

// DeviceName is a title and author for a book on a device: the library's (DeviceNames) or its own (OwnTitles).
type DeviceName struct {
	MD5      string `db:"md5" json:"md5"`
	Filename string `db:"filename" json:"filename"`
	Title    string `db:"title" json:"title"`
	Author   string `db:"author" json:"author"`
}

// OwnTitles are the books a device has under another title than NovelCheck's, by book. An app that knows the device's books by
// their titles finds them that way.
func (s *Store) OwnTitles(userID int64, device string) map[int64]DeviceName {
	var rows []struct {
		BookID int64 `db:"book_id"`
		DeviceName
	}
	_ = s.DB.Select(&rows, `SELECT d.book_id, d.md5, d.filename, d.title, d.author FROM device_books d JOIN books b ON b.id = d.book_id
		WHERE d.user_id = ? AND d.device = ? AND d.ignored = 0 AND d.title NOT IN ('', b.title) ORDER BY d.percent, d.filename`, userID, device)
	out := map[int64]DeviceName{}
	for _, r := range rows {
		out[r.BookID] = r.DeviceName
	}
	return out
}

// DeviceNames are the device's files that are library books (not just looked
// up), with the library's title and author, for tidying the names on the device.
func (s *Store) DeviceNames(userID int64, device string) []DeviceName {
	out := []DeviceName{}
	_ = s.DB.Select(&out, `SELECT d.md5, d.filename, b.title, b.author FROM device_books d JOIN books b ON b.id = d.book_id
		WHERE d.user_id = ? AND (? = '' OR d.device = ?) AND d.ignored = 0 AND `+ownedCond+` ORDER BY d.filename`, userID, device, device)
	return out
}

// DeviceLinks maps each of a person's linked e-reader names to the Kindle they are part of.
func (s *Store) DeviceLinks(userID int64) map[string]string {
	var rows []struct {
		Device string `db:"device"`
		Kindle string `db:"kindle"`
	}
	_ = s.DB.Select(&rows, `SELECT device, kindle FROM device_links WHERE user_id = ?`, userID)
	out := map[string]string{}
	for _, r := range rows {
		out[r.Device] = r.Kindle
	}
	return out
}

// LinkDevice says an e-reader report is part of the Kindle called kindle ("" unlinks it).
func (s *Store) LinkDevice(userID int64, device, kindle string) error {
	if strings.TrimSpace(kindle) == "" {
		_, err := s.DB.Exec(`DELETE FROM device_links WHERE user_id = ? AND device = ?`, userID, device)
		return err
	}
	_, err := s.DB.Exec(`INSERT INTO device_links (user_id, device, kindle) VALUES (?, ?, ?)
		ON CONFLICT(user_id, device) DO UPDATE SET kindle = excluded.kindle`, userID, device, strings.TrimSpace(kindle))
	return err
}

// AppDeviceSuffix is what the Kindle app adds to the Kindle's name, so its reports never replace the plugin's.
const AppDeviceSuffix = " (Amazon reader)"

// AutoLink links the Kindle app's report and the plugin's when their names say it: "Sam Paperwhite" (plugin) and
// "Sam Paperwhite (Amazon reader)" (app, named when it was downloaded).
func (s *Store) AutoLink(userID int64, device string) {
	s.linkTheOnlyPair(userID)
	base := strings.TrimSuffix(device, AppDeviceSuffix)
	if base == "" {
		return
	}
	var n int
	for _, d := range []string{base, base + AppDeviceSuffix} {
		if d != device {
			_ = s.DB.Get(&n, `SELECT COUNT(*) FROM device_info WHERE user_id = ? AND device = ?`, userID, d)
			if n == 0 {
				return
			}
		}
	}
	_ = s.LinkDevice(userID, base, base)
	_ = s.LinkDevice(userID, base+AppDeviceSuffix, base)
}

// DeviceKind says what a device's reports come from: "app" (the Kindle app), "xteink" (the Xteink app) or "plugin" (KOReader's).
func DeviceKind(version string) string {
	for _, k := range []string{"app", XteinkSource} {
		if strings.HasPrefix(version, k+" ") {
			return k
		}
	}
	return "plugin"
}

// linkTheOnlyPair joins an app and a plugin report that no name ties together ("Kindle (Amazon reader)", from an app
// installed without a name, and "Sam Paperwhite") when the person has exactly one of each that is not linked yet: one
// person with one app and one plugin has one Kindle. With more than one of either it is a guess, so nothing is joined.
func (s *Store) linkTheOnlyPair(userID int64) {
	var rows []struct {
		Device  string `db:"device"`
		Version string `db:"plugin_version"`
	}
	_ = s.DB.Select(&rows, `SELECT device, plugin_version FROM device_info WHERE user_id = ?`, userID)
	links := s.DeviceLinks(userID)
	var apps, plugins []string
	for _, r := range rows {
		if links[r.Device] != "" {
			continue
		}
		switch DeviceKind(r.Version) { // an Xteink is a reader of its own
		case "app":
			apps = append(apps, r.Device)
		case "plugin":
			plugins = append(plugins, r.Device)
		}
	}
	if len(apps) == 1 && len(plugins) == 1 {
		_ = s.LinkDevice(userID, plugins[0], plugins[0])
		_ = s.LinkDevice(userID, apps[0], plugins[0])
	}
}

// HasDevice says whether the person has an e-reader report with this name (the plugin's or the app's).
func (s *Store) HasDevice(userID int64, device string) bool {
	var n int
	_ = s.DB.Get(&n, `SELECT (SELECT COUNT(*) FROM device_info WHERE user_id = ? AND device = ?) + (SELECT COUNT(*) FROM device_books WHERE user_id = ? AND device = ?)`, userID, device, userID, device)
	return n > 0
}
