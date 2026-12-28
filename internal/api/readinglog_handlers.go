package api

import (
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/kosync"
	"github.com/zachcurry13/novelcheck/internal/readlog"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// saveKOSessions reads the sittings out of someone's KOReader statistics file for the reading log.
func (s *Server) saveKOSessions(userID int64, path string) {
	list, err := kosync.ReadSessions(path)
	if err != nil {
		log.Printf("koreader reading sessions for user %d: %v", userID, err)
		return
	}
	rows := make([]store.ReadingSession, 0, len(list))
	for _, k := range list {
		r := store.ReadingSession{SID: k.MD5 + "|" + strconv.FormatInt(k.Start, 10), Title: k.Title, Authors: k.Authors,
			StartedAt: k.Start, EndedAt: k.End, Seconds: k.Seconds, Pages: k.Pages, FromPct: k.FromPct, ToPct: k.ToPct}
		id := s.Store.DocBook(k.MD5)
		if id == 0 {
			id = s.Store.MatchBook(k.Title, k.Authors)
		}
		if id > 0 {
			r.BookID = &id
		}
		rows = append(rows, r)
	}
	if err := s.Store.ReplaceKOReaderSessions(userID, rows); err != nil {
		log.Printf("koreader reading sessions for user %d: %v", userID, err)
	}
}

// handleAppSession: POST /api/me/reading-sessions, a sitting in NovelCheck's reader (sent again as it goes on).
func (s *Server) handleAppSession(w http.ResponseWriter, r *http.Request) {
	var b struct {
		SID       string  `json:"sid"`
		BookID    int64   `json:"book_id"`
		StartedAt int64   `json:"started_at"`
		EndedAt   int64   `json:"ended_at"`
		Seconds   int64   `json:"seconds"`
		Pages     int     `json:"pages"`
		FromPct   float64 `json:"from_pct"`
		ToPct     float64 `json:"to_pct"`
		Device    string  `json:"device"`
	}
	if !readJSON(w, r, &b, 2<<10) {
		return
	}
	u := auth.UserFrom(r)
	now := time.Now().Unix()
	b.SID = strings.TrimSpace(b.SID)
	if b.SID == "" || len(b.SID) > 64 || b.StartedAt <= 0 || b.EndedAt < b.StartedAt || b.EndedAt > now+300 ||
		b.Seconds < 0 || b.Seconds > b.EndedAt-b.StartedAt+60 || b.Pages < 0 || b.Pages > 5000 ||
		b.FromPct < 0 || b.ToPct > 1 || b.FromPct > 1 || b.ToPct < 0 {
		writeErr(w, http.StatusBadRequest, "that reading session doesn't add up")
		return
	}
	book, err := s.Store.BookByID(b.BookID, u) // kids' rules apply
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such book")
		return
	}
	id := book.ID
	device := strings.TrimSpace(b.Device)
	if device == "" || len(device) > 40 {
		device = "NovelCheck"
	}
	err = s.Store.SaveAppSession(u.ID, store.ReadingSession{SID: b.SID, BookID: &id, Title: book.Title, Authors: book.Author,
		Device: device, StartedAt: b.StartedAt, EndedAt: b.EndedAt, Seconds: b.Seconds, Pages: b.Pages, FromPct: b.FromPct, ToPct: b.ToPct})
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleReadingLog: GET /api/me/reading-log?from=&to= (Unix seconds; the browser picks its own day), measured
// sittings and estimated ones (from synced places), oldest first.
func (s *Server) handleReadingLog(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	from, _ := strconv.ParseInt(r.URL.Query().Get("from"), 10, 64)
	to, _ := strconv.ParseInt(r.URL.Query().Get("to"), 10, 64)
	if from <= 0 || to <= from || to-from > 8*86400 {
		writeErr(w, http.StatusBadRequest, "pick a day (at most a week)")
		return
	}
	around, err := s.Store.ReadingSessions(u.ID, from-3600, to+3600) // a little either side, to tell estimates apart
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	s.countPages(u.ID, around)
	marks, err := s.Store.ReadingMarks(u.ID, from, to)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	out := []store.ReadingSession{}
	for _, m := range around {
		if m.EndedAt >= from && m.StartedAt < to {
			out = append(out, m)
		}
	}
	paces := map[int64]float64{}
	pace := func(id int64) float64 {
		if p, ok := paces[id]; ok {
			return p
		}
		paces[id] = s.Store.BookPace(u.ID, id)
		return paces[id]
	}
	for _, e := range readlog.Estimate(marks, around, from, to, pace, func(id int64) int { return s.Store.BookPages(u.ID, id) }) {
		if b, err := s.Store.BookByID(*e.BookID, u); err == nil {
			e.Title, e.Authors, e.Device = b.Title, b.Author, s.Store.DeviceName(u.ID, e.Device)
			out = append(out, e)
		}
	}
	out = append(out, s.listenedBetween(r.Context(), u, from, to)...)
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt < out[j].StartedAt })
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
}

// handleAllHighlights: GET /api/me/highlights?q= every highlight and note the person made, newest first.
func (s *Server) handleAllHighlights(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if len(q) > 100 {
		q = q[:100]
	}
	writeJSON(w, http.StatusOK, map[string]any{"highlights": s.Store.AllHighlights(auth.UserFrom(r).ID, q, 500)})
}
