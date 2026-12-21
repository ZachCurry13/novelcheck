package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/enrich"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A helper (an AI app with an agent key) checks a book without NovelCheck's own AI: it sends the title and author it
// read, gets the saved rating or the rating rules, rates the book itself and sends the answer back. The answer goes
// through llm.ParseVerdict, the same check a local AI's answer gets, so the book is saved under Looked up like any check.

// handleAgentCheck: POST /api/agent/check {"title","author","isbn"}.
func (s *Server) handleAgentCheck(w http.ResponseWriter, r *http.Request) {
	var f enrich.Found
	if !readJSON(w, r, &f, 4<<10) {
		return
	}
	f.Title, f.Author, f.ISBN = strings.TrimSpace(f.Title), strings.TrimSpace(f.Author), enrich.CleanISBN(f.ISBN)
	if f.Title == "" {
		writeErr(w, http.StatusBadRequest, "which book? send its title and author")
		return
	}
	start := time.Now()
	id := s.Store.MatchBook(f.Title, f.Author)
	if s.otherAuthor(id, f.Author) {
		id = 0
	}
	if id == 0 {
		var err error
		if id, err = s.saveLookup(f); err != nil {
			writeStoreErr(w, err)
			return
		}
	}
	b, err := s.Store.BookByID(id, nil) // rated first, whoever asks, as in Check a book
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	u := auth.UserFrom(r)
	noteCheckRun(checkRun{At: start, User: u.Username, What: "agent", Title: b.Title, Lookup: time.Since(start)})
	if u.IsFriend() { // her check: nothing about the family's copies or wishes
		s.Store.NoteFriendCheck(u, id)
		store.HideFamily(u, b)
	}
	if b.Status == "analyzed" {
		writeJSON(w, http.StatusOK, map[string]any{"rated": true, "book": b})
		return
	}
	flags, _ := s.Store.CustomFlags()
	writeJSON(w, http.StatusOK, map[string]any{"rated": false, "book_id": id, "title": b.Title, "author": b.Author,
		"rules": llm.SystemPromptFor(s.Store.Setting(store.KeyLanguage), flags), "question": llm.UserPrompt(b.Title, b.Author, b.Blurb)})
}

// handleAgentRating: POST /api/agent/ratings {"book_id", "verdict"}: verdict is the JSON answer the rules ask for (an
// object, or text holding it). A book that is already rated keeps its rating.
func (s *Server) handleAgentRating(w http.ResponseWriter, r *http.Request) {
	var body struct {
		BookID  int64           `json:"book_id"`
		Verdict json.RawMessage `json:"verdict"`
	}
	if !readJSON(w, r, &body, 64<<10) {
		return
	}
	text := string(body.Verdict)
	if strings.HasPrefix(text, `"`) {
		_ = json.Unmarshal(body.Verdict, &text)
	}
	v, err := llm.ParseVerdict(text)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, "that rating can't be used: "+err.Error()+". Answer again in exactly the format the rules ask for.")
		return
	}
	b, err := s.Store.BookByID(body.BookID, nil)
	if err != nil {
		writeErr(w, http.StatusNotFound, "no book with book_id "+strconv.FormatInt(body.BookID, 10))
		return
	}
	if b.Status == "analyzed" {
		writeErr(w, http.StatusConflict, "that book already has a rating; check it again to read it")
		return
	}
	if err := s.Store.SaveAnalysis(b.ID, v.ToAnalysis("agent")); err != nil {
		writeStoreErr(w, err)
		return
	}
	noteCheckRun(checkRun{At: time.Now(), User: auth.UserFrom(r).Username, What: "agent rating", Title: b.Title})
	b, _ = s.Store.BookByID(b.ID, nil)
	if u := auth.UserFrom(r); u.IsFriend() {
		store.HideFamily(u, b)
	}
	writeJSON(w, http.StatusOK, map[string]any{"rated": true, "book": b})
}
