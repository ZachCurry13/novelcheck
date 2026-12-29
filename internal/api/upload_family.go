package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Adding e-books by drag and drop for admins and the people an admin switched on (Readers → Allow adding e-books).
// The book goes straight into Calibre, then Hardcover is asked what it really is (by ISBN, then by title and
// author). A sure match fixes the title, series, missing author and ISBN in Calibre; an unsure one comes back with
// a guess for the person to confirm or correct (POST /api/upload/fix).

// maxUploadsPerDay is how many books a person who isn't an admin may add in a day.
const maxUploadsPerDay = 50

// POST /api/upload/ebook: one e-book file (multipart field "file"). A 409 says which book the library has already; ?anyway=1 adds it
// all the same.
func (s *Server) handleFamilyUpload(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	if !u.MayUpload() {
		writeErr(w, http.StatusForbidden, "an admin has to switch on adding e-books for you (Readers)")
		return
	}
	if s.Store.Setting(store.KeyCalibreSrvURL) == "" {
		writeErr(w, http.StatusBadRequest, "adding books isn't set up yet: ask an admin")
		return
	}
	if !u.IsAdmin() && s.Store.UploadsToday(u.ID) >= maxUploadsPerDay {
		writeErr(w, http.StatusTooManyRequests, "that's "+strconv.Itoa(maxUploadsPerDay)+" books today: try again tomorrow, or ask an admin")
		return
	}
	name, data, ok := readEbookUpload(w, r)
	if !ok {
		return
	}
	cal := s.calibreClient()
	id, err := s.addFile(r.Context(), cal, name, data, r.URL.Query().Get("anyway") == "1")
	var here *hereAlready
	if errors.As(err, &here) {
		writeHere(w, here)
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadGateway, "The library couldn't take “"+name+"”: "+err.Error())
		return
	}
	s.Store.NoteUpload(strconv.Itoa(id), u.ID)
	writeJSON(w, http.StatusOK, s.checkUpload(r.Context(), cal, id, name))
}

// POST /api/upload/fix {calibre_id, title, author}: the title and author for a book this person added.
func (s *Server) handleUploadFix(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	var body struct {
		CalibreID int    `json:"calibre_id"`
		Title     string `json:"title"`
		Author    string `json:"author"`
	}
	if !readJSON(w, r, &body, 4<<10) {
		return
	}
	body.Title, body.Author = strings.TrimSpace(body.Title), strings.TrimSpace(body.Author)
	if !u.MayUpload() || (!u.IsAdmin() && !s.Store.UploadedRecently(strconv.Itoa(body.CalibreID), u.ID)) {
		writeErr(w, http.StatusForbidden, "you can fix the books you added in the last week")
		return
	}
	if body.Title == "" || len(body.Title) > 200 || len(body.Author) > 200 {
		writeErr(w, http.StatusBadRequest, "give a title (and the author) up to 200 characters")
		return
	}
	var authors []string
	for _, a := range strings.Split(body.Author, " & ") {
		if a = strings.TrimSpace(a); a != "" {
			authors = append(authors, a)
		}
	}
	fields := [][]any{{"title", body.Title}}
	if len(authors) > 0 {
		fields = append(fields, []any{"authors", authors})
	}
	cal := s.calibreClient()
	if found, err := cal.SetFields(r.Context(), body.CalibreID, fields); err != nil || !found {
		writeErr(w, http.StatusBadGateway, "The library couldn't save that: check the book is still there")
		return
	}
	writeJSON(w, http.StatusOK, s.checkUpload(r.Context(), cal, body.CalibreID, ""))
}
