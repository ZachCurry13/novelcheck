package api

// Book covers from the Calibre library (shrunk and cached under /data), and
// reports of wrong covers for an admin to fix in Calibre.

import (
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/covers"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// handleCover serves a book's cover (?size=l for the book window), or a
// drawn placeholder when Calibre has none.
func (s *Server) handleCover(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	b, err := s.Store.BookByID(id, auth.UserFrom(r))
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	width := covers.Small
	switch r.URL.Query().Get("size") {
	case "l":
		width = covers.Large
	case "still":
		width = covers.Still
	}
	// Five minutes, then the browser checks again (cheap: unchanged covers answer 304): a cover fixed in Calibre or
	// changed with Change cover shows up soon.
	w.Header().Set("Cache-Control", "private, max-age=300")
	serve := func(p string, info os.FileInfo) bool {
		f, err := os.Open(p)
		if err != nil {
			return false
		}
		defer f.Close()
		w.Header().Set("Content-Type", "image/jpeg")
		http.ServeContent(w, r, "", info.ModTime(), f)
		return true
	}
	// The person's own choice of cover, then the one an admin chose for everyone (mycover.go), unless ?copy= asks
	// for a Calibre entry's own.
	if r.URL.Query().Get("copy") == "" {
		for _, name := range []string{myCoverName(auth.UserFrom(r).ID, id), pickedCoverName(id)} {
			if src, srcInfo, ok := s.Covers.Stored(name); ok {
				if p, err := s.Covers.Thumb(src, srcInfo, width); err == nil && serve(p, srcInfo) {
					return
				}
			}
		}
	}
	copies, _ := s.Store.BookCopies(id)
	// ?copy=<Calibre id>: the cover of that Calibre entry only (Duplicates shows each copy's own cover).
	if want := r.URL.Query().Get("copy"); want != "" {
		var only []store.BookCopy
		for _, c := range copies {
			if c.ExternalID == want {
				only = append(only, c)
			}
		}
		copies = only
	}
	if src, info, found := covers.Find(copies, s.insideCalibre); found {
		if p, err := s.Covers.Thumb(src, info, width); err == nil && serve(p, info) {
			return
		}
	}
	// A cover the cover finder found (Open Library or Google Books), kept.
	if src, srcInfo, ok := s.Covers.Stored(s.coverName(id)); ok {
		if p, err := s.Covers.Thumb(src, srcInfo, width); err == nil && serve(p, srcInfo) {
			return
		}
	}
	// Not in Calibre (a looked-up or wished-for book): Open Library by ISBN.
	if p, info, found := s.Covers.OpenLibrary(r.Context(), b.ISBN); found && serve(p, info) {
		return
	}
	// A book filled in from a series lookup: the cover Hardcover had for it.
	if u := s.Store.BookCoverURL(id); u != "" {
		if p, info, found := s.Covers.Remote(r.Context(), u); found && serve(p, info) {
			return
		}
	}
	// A Discover book: the cover its list pointed to.
	if u := s.Store.DiscoverCoverURL(id); u != "" {
		if p, info, found := s.Covers.Remote(r.Context(), u); found && serve(p, info) {
			return
		}
	}
	// An audiobook: the cover Audiobookshelf has (square), only when no book-shaped cover was found.
	if item := s.Store.AudioItemID(id); item != "" {
		if src, srcInfo, found := s.audioCover(r.Context(), item); found {
			if p, err := s.Covers.Thumb(src, srcInfo, width); err == nil && serve(p, srcInfo) {
				return
			}
		}
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write(covers.Placeholder(b.Title, b.Author))
}

// handleReportCover lets anyone who can see a book say its cover is wrong.
func (s *Server) handleReportCover(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	u := auth.UserFrom(r)
	if _, err := s.Store.BookByID(id, u); err != nil {
		writeStoreErr(w, err)
		return
	}
	var body struct {
		Note string `json:"note"`
	}
	if r.ContentLength > 0 && !readJSON(w, r, &body, 4<<10) {
		return
	}
	if err := s.Store.ReportCover(id, u, body.Note); err != nil {
		writeStoreErr(w, err)
		return
	}
	s.Store.Notify("info", "covers", "Someone reported a wrong book cover.", "#/admin")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleCoverReports lists the books with open cover reports.
func (s *Server) handleCoverReports(w http.ResponseWriter, r *http.Request) {
	reports, err := s.Store.CoverReports()
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reports": reports, "calibre_web_url": s.Store.Setting(store.KeyCalibreWebURL)})
}

// handleCloseCoverReport marks a book's cover reports fixed or dismissed.
func (s *Server) handleCloseCoverReport(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	status := map[string]string{"fixed": "fixed", "dismiss": "dismissed"}[chi.URLParam(r, "action")]
	if !ok || status == "" {
		writeErr(w, http.StatusBadRequest, "use fixed or dismiss")
		return
	}
	closed, err := s.Store.CloseCoverReports(id, status, auth.UserFrom(r).Username)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if !closed {
		writeErr(w, http.StatusNotFound, "that report is already closed")
		return
	}
	if s.Store.CountCoverReports() == 0 {
		s.Store.Resolve("covers")
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
