package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A grown-up's own level for a book: "I disagree" on its page, and the answer to "Was the spice level right?" once they have read
// it (store.LevelsToAsk). It is kept next to what the AI said, and the Accuracy page (admins) scores the AI against these. It does
// not change the book's level by itself; an admin decides.

// levelAnswer is what someone says of a book's level.
type levelAnswer struct {
	ID    int64  `json:"id"` // an e-reader names the book here
	Level *int   `json:"level"`
	Note  string `json:"note"`
	Skip  bool   `json:"skip"` // no answer: don't ask about this book again
}

// handleDisagree: POST /api/books/{id}/disagree {"level": 0 to 5, "note"} or {"skip": true}.
func (s *Server) handleDisagree(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	var a levelAnswer
	if !readJSON(w, r, &a, 2<<10) {
		return
	}
	a.ID = id
	if code, err := s.giveLevel(auth.UserFrom(r), a); err != nil {
		writeErr(w, code, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handlePluginLevel: POST /kosync/plugin/level {"id", "level"} or {"id", "skip": true}: the answer to the question that a reader asks
// at the end of a book ("ask_level" in the answer to /plugin/finish).
func (s *Server) handlePluginLevel(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var a levelAnswer
	if !readJSON(w, r, &a, 2<<10) {
		return
	}
	if code, err := s.giveLevel(u, a); err != nil {
		kosyncJSON(w, code, map[string]string{"message": err.Error()})
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) giveLevel(u *store.User, a levelAnswer) (int, error) {
	if u.Role == store.RoleRestricted {
		return http.StatusForbidden, errors.New("a parent gives the levels")
	}
	_, err := s.Store.BookByID(a.ID, u)
	switch {
	case err != nil:
		return http.StatusNotFound, errors.New("not found")
	case a.Skip:
		err = s.Store.SkipLevel(u.ID, a.ID)
	case a.Level == nil || !store.ValidSpice(*a.Level):
		return http.StatusBadRequest, errors.New("pick a level from 0 to 5")
	default:
		err = s.Store.SaveFeedback(u.ID, a.ID, *a.Level, a.Note)
	}
	if err != nil {
		log.Printf("a person's level for a book: %v", err)
		return http.StatusInternalServerError, errors.New("internal error")
	}
	return http.StatusOK, nil
}

// handleAccuracy: GET /api/admin/accuracy, how each model did against people's levels, the newest answers, and books the admin has
// read and could say more about.
func (s *Server) handleAccuracy(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"models": s.Store.Accuracy(), "recent": s.Store.RecentFeedback(40),
		"ask": s.Store.LevelsToAsk(auth.UserFrom(r), "", 5)})
}

// handleUseLevel: POST /api/admin/accuracy/{id}/use: the book gets the level a person gave (an admin's decision).
func (s *Server) handleUseLevel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	var bookID int64
	var level int
	row := s.Store.DB.QueryRow(`SELECT book_id, level FROM rating_feedback WHERE id = ?`, id)
	if err := row.Scan(&bookID, &level); err != nil {
		writeErr(w, http.StatusNotFound, "that answer is gone")
		return
	}
	if err := s.Store.SetSpiceByHand(bookID, level, auth.UserFrom(r).Username); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
