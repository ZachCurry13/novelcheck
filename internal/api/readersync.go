package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// An Xteink keeps its place, reading time, highlights and bookmarks in step by itself (its Settings, Network, KOReader
// progress sync, with the "CrossPoint extras" on). It then speaks KOReader's progress sync plus the interface that
// crosspoint-sync documents (github.com/crosspoint-reader/crosspoint-sync, docs/API.md). NovelCheck answers both, at
// <address>/kosync and, for a reader that takes only a plain address, at <address>.
//
// The Xteink's own firmware is closed, so what it sends is only known from that document: unknown fields are ignored, and
// what it asks for is noted (synctrace.go), so a real reader shows what is missing.

// readerSyncRoutes are the addresses such a reader calls.
func (s *Server) readerSyncRoutes(r chi.Router) {
	r.Post("/users/create", s.handleKosyncCreate)
	r.Get("/users/auth", s.handleKosyncAuth)
	r.Put("/syncs/progress", s.handleKosyncPut)
	r.Get("/syncs/progress/{document}", s.handleKosyncGet)
	r.Route("/api/v1", func(r chi.Router) {
		r.Put("/progress", s.handleSyncProgress)
		r.Put("/progress/batch", s.handleSyncProgressBatch)
		r.Get("/progress/changes", s.handleSyncUnknown) // 404: the reader then asks book by book
		r.Get("/progress/{document}", s.handleSyncPlace)
		r.Put("/documents", s.handleSyncDocuments)
		r.Get("/clippings/{document}", s.handleSyncItems(store.ReaderClippings))
		r.Put("/clippings/{document}", s.handleSyncItemsPut(store.ReaderClippings))
		r.Get("/bookmarks/{document}", s.handleSyncItems(store.ReaderBookmarks))
		r.Put("/bookmarks/{document}", s.handleSyncItemsPut(store.ReaderBookmarks))
		for _, base := range []string{"/stats", "/stats/counters"} {
			r.Put(base+"/global", s.handleSyncTotals)
			r.Put(base+"/books", s.handleSyncBookDays)
		}
		r.Put("/stats/sessions", s.handleSyncSittings)
		r.NotFound(s.handleSyncUnknown)
		r.MethodNotAllowed(s.handleSyncUnknown)
	})
}

// syncError answers in the form these readers read: a number and a message.
func syncError(w http.ResponseWriter, status, code int, msg string) {
	kosyncJSON(w, status, map[string]any{"code": code, "message": msg})
}

// handleSyncUnknown answers a request NovelCheck doesn't know, and notes which fields came with it (synctrace.go).
func (s *Server) handleSyncUnknown(w http.ResponseWriter, r *http.Request) {
	var body any
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body) == nil {
		setDetail(w, errors.New("unknown request with "+fieldNames(body, 3)))
	}
	syncError(w, http.StatusNotFound, 2003, "Unknown request")
}

// syncID is what these readers call a book file or an item: a fingerprint, or another short name of the same letters.
var syncID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// syncDocument is the book file a request is about ("" and an answer sent when it is missing or malformed).
func syncDocument(w http.ResponseWriter, r *http.Request) string {
	doc := chi.URLParam(r, "document")
	if !syncID.MatchString(doc) {
		syncError(w, http.StatusForbidden, 2004, "Field 'document' not provided.")
		return ""
	}
	return strings.ToLower(doc)
}

// readSync decodes a request of at most limit bytes, or answers and returns false.
func readSync(w http.ResponseWriter, r *http.Request, into any, limit int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(into); err != nil {
		setDetail(w, err)
		syncError(w, http.StatusForbidden, 2003, "Invalid request")
		return false
	}
	return true
}

// savePlace keeps a reader's place and moves the book along on their Nightstand when NovelCheck knows which one it is. said is
// for the sync log: whether the place counts (store.TakePlace).
func (s *Server) savePlace(u *store.User, p *store.KosyncProgress, xteink bool) (said string, err error) {
	p.Document = strings.ToLower(strings.TrimSpace(p.Document))
	book := s.kosyncBook(u.ID, p.Document)
	if book == 0 && p.Metadata != nil {
		// A book NovelCheck never sent to this reader (so no fingerprint is known): the title and author
		// KOReader sends say which library book it is. Remember the fingerprint so the next sync finds it at once.
		book = s.learnDocument(p.Document, p.Metadata.Title, p.Metadata.Authors)
	}
	newest, taken, err := s.Store.TakePlace(u.ID, book, *p, xteink)
	if err != nil {
		return "", err
	}
	if book == 0 && store.IsXteinkSync(p.Device) {
		s.Store.LinkXteinkFiles(u.ID)
		book = s.Store.DocBook(p.Document)
	}
	if book > 0 && p.Percentage > 0 {
		_, _ = s.Store.SyncReading(u.ID, book, s.Store.AtEnd(book, p.Percentage))
	}
	if !taken {
		return fmt.Sprintf("sent, nothing new; the place to go by stays %.1f%% on %s", newest.Percentage*100, s.Store.DeviceName(u.ID, newest.Device)), nil
	}
	if book > 0 && p.Percentage > 0 {
		s.Store.AddReadingMark(u.ID, store.ReadingMark{BookID: book, Device: s.Store.DeviceName(u.ID, p.Device), Pct: min(p.Percentage, 1), At: p.Timestamp}) // the reading log's estimates
	}
	return "sent", nil
}

// learnDocument remembers a fingerprint for the library book with this title and author (0 when there is none).
func (s *Server) learnDocument(document, title, authors string) int64 {
	if strings.TrimSpace(title) == "" {
		return 0
	}
	id := s.Store.MatchNamed(title, authors)
	if id == 0 || !s.Store.Owned(id) {
		return 0
	}
	s.Store.SetDocBook(document, id)
	return id
}

// handleSyncProgress: PUT …/api/v1/progress, a place with, optionally, when it was read (a reader that syncs later).
func (s *Server) handleSyncProgress(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var p store.KosyncProgress
	if !readSync(w, r, &p, 16<<10) {
		return
	}
	if strings.TrimSpace(p.Document) == "" {
		syncError(w, http.StatusForbidden, 2004, "Field 'document' not provided.")
		return
	}
	now := time.Now().Unix()
	if p.Timestamp < 946684800 || p.Timestamp > now { // before 2000 (a clock that was never set) or in the future
		p.Timestamp = now
	}
	if _, err := s.savePlace(u, &p, asksFromXteink(r)); err != nil {
		setDetail(w, err)
		syncError(w, http.StatusInternalServerError, 2000, "could not save")
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"document": p.Document, "timestamp": p.Timestamp})
}

// handleSyncProgressBatch: PUT …/api/v1/progress/batch {"items": [up to 20 places]}.
func (s *Server) handleSyncProgressBatch(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		Items []store.KosyncProgress `json:"items"`
	}
	if !readSync(w, r, &body, 256<<10) {
		return
	}
	bad := len(body.Items) == 0 || len(body.Items) > 20
	for _, p := range body.Items {
		bad = bad || strings.TrimSpace(p.Document) == ""
	}
	if bad {
		syncError(w, http.StatusForbidden, 2003, "Invalid request")
		return
	}
	out := []map[string]any{}
	for i := range body.Items {
		p := &body.Items[i]
		p.Timestamp = time.Now().Unix()
		if _, err := s.savePlace(u, p, asksFromXteink(r)); err != nil {
			setDetail(w, err)
			syncError(w, http.StatusInternalServerError, 2000, "could not save")
			return
		}
		out = append(out, map[string]any{"document": p.Document, "timestamp": p.Timestamp})
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"accepted": len(out), "items": out})
}

// handleSyncPlace: GET …/api/v1/progress/{document}, the place as a list with one entry (NovelCheck keeps the newest).
func (s *Server) handleSyncPlace(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	doc := syncDocument(w, r)
	if doc == "" {
		return
	}
	devices := []map[string]any{}
	p, _, ok := s.place(u, doc, asksFromXteink(r))
	if s.Store.PlaceAsked(u.ID, doc, asksFromXteink(r)); ok {
		devices = append(devices, map[string]any{"device_id": p.DeviceID, "device": p.Device, "percentage": p.Percentage,
			"progress": p.Progress, "position": nil, "timestamp": p.Timestamp})
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"document": doc, "devices": devices})
}

// handleSyncDocuments: PUT …/api/v1/documents {"items": [{document, title, authors}]}, the titles behind the fingerprints.
func (s *Server) handleSyncDocuments(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		Items []struct {
			Document string `json:"document"`
			Title    string `json:"title"`
			Authors  string `json:"authors"`
			Author   string `json:"author"`
		} `json:"items"`
	}
	if !readSync(w, r, &body, 256<<10) {
		return
	}
	n := 0
	for _, it := range body.Items[:min(len(body.Items), 50)] {
		if !syncID.MatchString(it.Document) {
			continue
		}
		n++
		if doc := strings.ToLower(it.Document); s.kosyncBook(u.ID, doc) == 0 {
			if it.Authors == "" {
				it.Authors = it.Author
			}
			s.learnDocument(doc, it.Title, it.Authors)
		}
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"until": time.Now().Unix(), "accepted": n})
}
