package store

import (
	"cmp"
	"math"
	"time"
)

// Which place in a book counts when several readers say where they are. An e-reader doesn't say when somebody was there: KOReader
// first sends what it saved while offline, only then asks where the others are, and sends its place again although nobody turned
// a page. So a place behind the newest one is an old one, unless its reader knows of the newest: it is there, or was told and is
// read on.

// readOn is how much is read where a reader is, instead of where it was sent, before that place takes over.
const readOn = 0.02

// TakePlace remembers what a reader says and, when that is where the person is now, keeps it as the place to go by. book is 0
// for a file nobody knows. newest is the place to go by until then; taken false says that it stays.
func (s *Store) TakePlace(userID, book int64, p KosyncProgress, xteink bool) (newest KosyncProgress, taken bool, err error) {
	own, _ := s.Kosync(userID, p.Document)
	own.Document = p.Document
	newest = s.NewestPlace(userID, book, own, "", !xteink)
	reader := cmp.Or(p.DeviceID, p.Device)
	var last struct {
		Progress   string  `db:"progress"`
		Percentage float64 `db:"percentage"`
		Base       float64 `db:"base"`
	}
	heard := s.DB.Get(&last, `SELECT progress, percentage, base FROM reader_places WHERE user_id = ? AND document = ? AND reader = ?`, userID, p.Document, reader) == nil
	var asked int64
	_ = s.DB.Get(&asked, `SELECT at FROM place_asks WHERE user_id = ? AND document = ? AND xteink = ?`, userID, p.Document, xteink)
	knows := asked >= newest.Timestamp || p.DeviceID == ReaderDeviceID // NovelCheck's own reader opens at the newest place
	base := p.Percentage                                               // where it was before it knew
	if knows && heard {
		base = last.Base
	}
	switch {
	case newest.Timestamp == 0:
		taken = true
	case p.Timestamp < newest.Timestamp: // NovelCheck's reader says when a place read offline is from
	case newest.Document == p.Document && cmp.Or(newest.DeviceID, newest.Device) == reader:
		taken = !heard || last.Progress != p.Progress
	case heard && (last.Progress == p.Progress || last.Percentage == p.Percentage):
	case p.Percentage >= newest.Percentage:
		taken = true
	case knows && s.AtEnd(book, newest.Percentage): // read again, or looked up
		taken = true
	case knows && p.Percentage >= Started: // a look at the cover or the map takes nobody there
		taken = p.Percentage >= newest.Percentage-0.01 || math.Abs(p.Percentage-base) >= readOn
	}
	if taken {
		base, err = p.Percentage, s.SaveKosync(userID, p)
	} else if newest.Document != p.Document { // its place in this file is good to know, but never the newest
		_, err = s.DB.Exec(`INSERT INTO kosync_progress (user_id, document, progress, percentage, device, device_id, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (user_id, document) DO UPDATE SET progress = excluded.progress, percentage = excluded.percentage, updated_at = MIN(updated_at, excluded.updated_at)
			WHERE device = excluded.device AND device_id = excluded.device_id`, userID, p.Document, p.Progress, p.Percentage, p.Device, p.DeviceID, newest.Timestamp-1)
	}
	if err != nil {
		return newest, taken, err
	}
	_, err = s.DB.Exec(`INSERT OR REPLACE INTO reader_places (user_id, document, reader, device, progress, percentage, base, at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, p.Document, reader, p.Device, p.Progress, p.Percentage, base, p.Timestamp)
	return newest, taken, err
}

// PlaceAsked remembers that a reader was told where the person is in a file. It doesn't say which one asks, only its kind.
func (s *Store) PlaceAsked(userID int64, document string, xteink bool) {
	_, _ = s.DB.Exec(`INSERT OR REPLACE INTO place_asks (user_id, document, xteink, at) VALUES (?, ?, ?, ?)`, userID, document, xteink, time.Now().Unix())
}
