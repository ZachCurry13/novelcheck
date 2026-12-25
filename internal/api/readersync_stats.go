package api

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Reading time from an Xteink: from its own sync ("Sync reading stats", readersync.go) and from the NovelCheck app on it,
// which reads the same numbers. Both name a day's seconds per book, so store.SaveReaderDay counts them once.

type syncDay struct {
	Date    string `json:"date"`
	Seconds int64  `json:"seconds"`
}

// handleSyncTotals: PUT …/stats/global. The reader's grand totals: NovelCheck adds up the books itself, so these are only
// answered (the reader keeps sending what is not acknowledged).
func (s *Server) handleSyncTotals(w http.ResponseWriter, r *http.Request) {
	if s.kosyncUser(w, r) == nil {
		return
	}
	var body struct {
		Daily []syncDay `json:"daily"`
	}
	if readSync(w, r, &body, 256<<10) {
		kosyncJSON(w, http.StatusOK, map[string]any{"until": time.Now().Unix(), "accepted_daily": len(body.Daily), "counter_ids": 1})
	}
}

// handleSyncBookDays: PUT …/stats/books {"items": [{document, completed, daily: [{date, seconds}]}]}, at most 20 books.
func (s *Server) handleSyncBookDays(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		Device string `json:"device"`
		Items  []struct {
			Document  string    `json:"document"`
			Completed bool      `json:"completed"`
			Daily     []syncDay `json:"daily"`
		} `json:"items"`
	}
	if !readSync(w, r, &body, 512<<10) {
		return
	}
	if len(body.Items) == 0 || len(body.Items) > 20 {
		syncError(w, http.StatusForbidden, 2003, "Invalid request")
		return
	}
	days := 0
	for _, it := range body.Items {
		days += len(it.Daily)
		b := s.syncBook(u, it.Document)
		if b == nil {
			continue // not in the library: the app on the reader reports it by its title
		}
		last := ""
		for _, d := range it.Daily[:min(len(it.Daily), 31)] {
			last = max(last, d.Date)
			if err := s.Store.SaveReaderDay(u.ID, store.ReaderDay{BookID: b.ID, Title: b.Title, Authors: b.Author, Device: syncDevice(body.Device), Day: d.Date, Seconds: d.Seconds}); err != nil {
				log.Printf("reading time for user %d: %v", u.ID, err)
			}
		}
		if it.Completed {
			s.Store.FinishOnDevice(u.ID, map[int64]string{b.ID: ""})
			s.Store.KeepFinishDay(u.ID, b.ID, last)
		}
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"until": time.Now().Unix(), "accepted": len(body.Items), "accepted_daily": days, "counter_ids": 1})
}

// syncSitting is one timed sitting as a reader sends it: when it began and ended by its own clock.
type syncSitting struct {
	ID       string `json:"session_id"`
	Document string `json:"document"`
	Started  int64  `json:"started_at"`
	Ended    int64  `json:"ended_at"`
	Seconds  int64  `json:"seconds"`
	Offset   int64  `json:"utc_offset_minutes"`
	Progress []struct {
		Date string  `json:"date"`
		From float64 `json:"start_progress_permille"`
		To   float64 `json:"end_progress_permille"`
	} `json:"daily_progress"`
}

// refusal says why a sitting can't be kept ("" when it can). The reader drops a refused one instead of sending it forever.
func (x syncSitting) refusal(shift, now int64) string {
	switch {
	case !syncID.MatchString(x.ID) || !syncID.MatchString(x.Document) || x.Started <= 0 || x.Seconds < 1 ||
		x.Ended < x.Started || x.Ended-x.Started > 7*86400 || x.Seconds > x.Ended-x.Started+60:
		return "invalid"
	case x.Ended+shift > now+86400:
		return "future"
	}
	return ""
}

// handleSyncSittings: PUT …/stats/sessions {"device_id", "device_time", "items": [1 to 20 sittings]}.
func (s *Server) handleSyncSittings(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		DeviceID string        `json:"device_id"`
		Clock    int64         `json:"device_time"`
		Items    []syncSitting `json:"items"`
	}
	if !readSync(w, r, &body, 256<<10) {
		return
	}
	if len(body.Items) == 0 || len(body.Items) > 20 {
		syncError(w, http.StatusForbidden, 2003, "Invalid request")
		return
	}
	now := time.Now().Unix()
	shift := now - body.Clock // how wrong the reader's clock is; small differences and clocks days off are left alone
	if d := max(shift, -shift); body.Clock == 0 || d < 60 || d > 86400 {
		shift = 0
	}
	done, refused := []string{}, []map[string]string{}
	for _, x := range body.Items {
		done = append(done, x.ID)
		if why := x.refusal(shift, now); why != "" {
			refused = append(refused, map[string]string{"session_id": x.ID, "reason": why})
			continue
		}
		b := s.syncBook(u, x.Document)
		if b == nil {
			continue
		}
		day := time.Unix(x.Started+x.Offset*60, 0).UTC().Format("2006-01-02") // the reader's own day
		sit := store.ReadingSession{SID: clipText(body.DeviceID, 40) + ":" + x.ID, BookID: &b.ID, Title: b.Title, Authors: b.Author, Device: syncDevice(""),
			StartedAt: x.Started + shift, EndedAt: x.Ended + shift, Seconds: x.Seconds}
		if n := len(x.Progress); n > 0 && x.Progress[n-1].To <= 1000 && x.Progress[0].From >= 0 {
			sit.FromPct, sit.ToPct = x.Progress[0].From/1000, x.Progress[n-1].To/1000
		}
		if err := s.Store.SaveReaderSitting(u.ID, sit, day); err != nil {
			setDetail(w, err)
			syncError(w, http.StatusInternalServerError, 2000, "could not save")
			return
		}
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"until": now, "accepted_session_ids": done, "refused": refused})
}

// syncBook is the library book behind a fingerprint, when the person may see it.
func (s *Server) syncBook(u *store.User, document string) *store.Book {
	id := s.kosyncBook(u.ID, strings.ToLower(document))
	if id == 0 {
		return nil
	}
	b, err := s.Store.BookByID(id, u)
	if err != nil {
		return nil
	}
	return b
}

func syncDevice(name string) string {
	if name = strings.TrimSpace(name); name == "" {
		return "Xteink"
	}
	return clipText(name, 60)
}

// readingDay is a day's reading time of a book as a reader names it.
type readingDay struct {
	pluginFile
	syncDay
}

// handlePluginReadingDays: POST /kosync/plugin/reading-days {"device", "days": [{date, title, author, md5, seconds}]}. The
// NovelCheck app on an Xteink reads these from the reader's own statistics, so they arrive even with its sync off.
func (s *Server) handlePluginReadingDays(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		Device string       `json:"device"`
		Days   []readingDay `json:"days"`
	}
	if !readSync(w, r, &body, 1<<20) {
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"saved": s.saveReadingDays(u, body.Device, body.Days)})
}

// saveReadingDays keeps the days that have a date and a book, and says how many those were.
func (s *Server) saveReadingDays(u *store.User, device string, days []readingDay) int {
	saved, known := 0, map[pluginFile]store.ReaderDay{}
	for _, d := range days[:min(len(days), 2000)] {
		one, seen := known[d.pluginFile]
		if !seen {
			one = store.ReaderDay{Title: clipText(strings.TrimSpace(d.Title), 300), Authors: clipText(d.Author, 200), Device: syncDevice(device)}
			one.Own = one.Title
			if id, ignored := s.Store.LibraryBookForDevice(u.ID, d.device()); id > 0 && !ignored {
				if b, err := s.Store.BookByID(id, u); err == nil {
					one.BookID, one.Title, one.Authors = b.ID, b.Title, b.Author
				}
			}
			known[d.pluginFile] = one
		}
		one.Day, one.Seconds = d.Date, d.Seconds
		if s.Store.SaveReaderDay(u.ID, one) == nil {
			saved++
		}
	}
	return saved
}
