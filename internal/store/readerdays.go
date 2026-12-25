package store

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Reading time from an Xteink. The reader counts each book's seconds by the day; some versions also send timed sittings,
// which are part of the same day's seconds. The sittings are kept as they are, and one more row holds what they leave
// over of the day, so no minute counts twice, whichever way it came.

// XteinkSource marks an Xteink's rows in reading_sessions: a sitting's sid starts with "sit:", the rest of a day's with "day:".
const XteinkSource = "xteink"

// ReaderDay is how long one book was read on one day (YYYY-MM-DD). BookID is 0 for a book NovelCheck doesn't know; Own is what
// the reader calls it, when that isn't Title.
type ReaderDay struct {
	BookID         int64
	Title, Authors string
	Own            string
	Device, Day    string
	Seconds        int64
}

func (d ReaderDay) key() string {
	if d.BookID > 0 {
		return "b" + strconv.FormatInt(d.BookID, 10)
	}
	return "t" + strings.ToLower(strings.TrimSpace(d.Title))
}

// SaveReaderDay keeps a day's reading of a book; a day sent again keeps the larger value.
// shortcut: two Xteinks of one person share a day's value (the larger wins), as the reader's own sync and the app name the
// same reader differently; add the reader to the key if someone really reads one book on two of them in one day.
func (s *Store) SaveReaderDay(userID int64, d ReaderDay) error {
	if _, err := time.Parse("2006-01-02", d.Day); err != nil || d.key() == "t" {
		return fmt.Errorf("a day of reading needs a date and a book")
	}
	d.Seconds = min(max(d.Seconds, 0), 86400)
	if d.BookID > 0 { // reported by its title before it was in the library
		old := d
		if old.BookID = 0; d.Own != "" {
			old.Title = d.Own
		}
		if _, err := s.DB.Exec(`DELETE FROM reader_days WHERE user_id = ? AND book = ? AND day = ?`, userID, old.key(), d.Day); err != nil {
			return err
		}
		if err := s.restOfDay(userID, old); err != nil {
			return err
		}
	}
	if _, err := s.DB.Exec(`INSERT INTO reader_days (user_id, book, day, seconds) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, book, day) DO UPDATE SET seconds = MAX(seconds, excluded.seconds)`, userID, d.key(), d.Day, d.Seconds); err != nil {
		return err
	}
	return s.restOfDay(userID, d)
}

// SaveReaderSitting keeps a timed sitting that began on day (the reader's own); sent again as it goes on, it only grows.
func (s *Store) SaveReaderSitting(userID int64, r ReadingSession, day string) error {
	if r.BookID == nil {
		return fmt.Errorf("a sitting needs a book")
	}
	if _, err := s.DB.Exec(`INSERT INTO reading_sessions (user_id, source, sid, book_id, title, authors, device, started_at, ended_at,
		seconds, pages, from_pct, to_pct) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?)
		ON CONFLICT (user_id, source, sid) DO UPDATE SET ended_at = MAX(ended_at, excluded.ended_at),
			seconds = MAX(seconds, excluded.seconds), to_pct = MAX(to_pct, excluded.to_pct)`,
		userID, XteinkSource, "sit:"+day+":"+r.SID, *r.BookID, r.Title, r.Authors, r.Device, r.StartedAt, r.EndedAt, r.Seconds, r.FromPct, r.ToPct); err != nil {
		return err
	}
	return s.restOfDay(userID, ReaderDay{BookID: *r.BookID, Title: r.Title, Authors: r.Authors, Device: r.Device, Day: day})
}

// MoveReaderBook is for a book on an Xteink that was taken for the library book was and is another one (to, or 0 when that isn't
// known). Its daily totals are dropped, as the app then sends the last year of them again; the passages that reader sent from the
// book move to the right one. Timed sittings stay: the reader's own sync sends those by the file.
func (s *Store) MoveReaderBook(userID int64, device string, was, to int64) error {
	if _, err := s.DB.Exec(`DELETE FROM reader_days WHERE user_id = ? AND book = ?`, userID, ReaderDay{BookID: was}.key()); err != nil {
		return err
	}
	if _, err := s.DB.Exec(`DELETE FROM reading_sessions WHERE user_id = ? AND source = ? AND sid LIKE 'day:%' AND book_id = ?`, userID, XteinkSource, was); err != nil {
		return err
	}
	if to == 0 {
		return nil
	}
	_, err := s.DB.Exec(`UPDATE OR REPLACE book_highlights SET book_id = ? WHERE user_id = ? AND book_id = ? AND device = ?`, to, userID, was, device)
	return err
}

// restOfDay writes what a day's timed sittings leave over of its total as one row at noon (or removes it).
func (s *Store) restOfDay(userID int64, d ReaderDay) error {
	sid := "day:" + d.Day + ":" + d.key()
	var rest int64
	if err := s.DB.Get(&rest, `SELECT COALESCE((SELECT seconds FROM reader_days WHERE user_id = ? AND book = ? AND day = ?), 0) -
		COALESCE((SELECT SUM(seconds) FROM reading_sessions WHERE user_id = ? AND source = ? AND sid LIKE ? AND book_id = ?), 0)`,
		userID, d.key(), d.Day, userID, XteinkSource, "sit:"+d.Day+":%", d.BookID); err != nil {
		return err
	}
	if rest < 30 { // seconds nobody would miss
		_, err := s.DB.Exec(`DELETE FROM reading_sessions WHERE user_id = ? AND source = ? AND sid = ?`, userID, XteinkSource, sid)
		return err
	}
	at, err := time.ParseInLocation("2006-01-02 15:04", d.Day+" 12:00", time.Local)
	if err != nil {
		return err
	}
	var book any
	if d.BookID > 0 {
		book = d.BookID
	}
	_, err = s.DB.Exec(`INSERT INTO reading_sessions (user_id, source, sid, book_id, title, authors, device, started_at, ended_at, seconds)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, source, sid) DO UPDATE SET ended_at = excluded.ended_at, seconds = excluded.seconds`,
		userID, XteinkSource, sid, book, d.Title, d.Authors, d.Device, at.Unix(), at.Unix()+rest, rest)
	return err
}
