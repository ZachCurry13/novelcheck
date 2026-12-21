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

// agentOut is the answer to a helper: an HTTP status and what to send (a body, or an error text).
type agentOut struct {
	Status int
	Body   any
}

func agentErr(status int, msg string) agentOut {
	return agentOut{status, map[string]string{"error": msg}}
}

// agentLookup finds or saves the book a helper read and returns its rating, or the rules to rate it by.
func (s *Server) agentLookup(u *store.User, f enrich.Found) agentOut {
	f.Title, f.Author, f.ISBN = strings.TrimSpace(f.Title), strings.TrimSpace(f.Author), enrich.CleanISBN(f.ISBN)
	if f.Title == "" {
		return agentErr(http.StatusBadRequest, "which book? send its title and author")
	}
	start := time.Now()
	id := s.Store.MatchBook(f.Title, f.Author)
	if s.otherAuthor(id, f.Author) {
		id = 0
	}
	if id == 0 {
		var err error
		if id, err = s.saveLookup(f); err != nil {
			return agentErr(http.StatusInternalServerError, "could not save the book")
		}
	}
	b, err := s.Store.BookByID(id, nil) // rated first, whoever asks, as in Check a book
	if err != nil {
		return agentErr(http.StatusNotFound, "no such book")
	}
	noteCheckRun(checkRun{At: start, User: u.Username, What: "agent", Title: b.Title, Lookup: time.Since(start)})
	if b.Status == "analyzed" {
		return agentOut{http.StatusOK, map[string]any{"rated": true, "book": agentBook(b)}}
	}
	s.agentAsked.Store(id, true)
	flags, _ := s.Store.CustomFlags()
	return agentOut{http.StatusOK, map[string]any{"rated": false, "book_id": id, "title": b.Title, "author": b.Author,
		"rules": llm.SystemPromptFor(s.Store.Setting(store.KeyLanguage), flags), "question": llm.UserPrompt(b.Title, b.Author, b.Blurb)}}
}

// agentBook is what an AI app is told about a rated book: its rating, and nothing about the family (who approved it, which
// copies there are).
func agentBook(b *store.Book) map[string]any {
	return map[string]any{"id": b.ID, "title": b.Title, "author": b.Author, "spice_level": b.SpiceLevel, "spice_reason": b.SpiceReason,
		"nudity": b.Nudity, "solo_acts": b.SoloActs, "heavy_innuendo": b.HeavyInnuendo, "playful_fantasy": b.PlayfulFantasy,
		"dark_occult": b.DarkOccult, "demonic_presence": b.DemonicPresence, "content": b.Content, "custom_flags": b.CustomFlags,
		"summary_verdict": b.SummaryVerdict, "premise": b.Premise, "confidence": b.Confidence, "analysis_model": b.AnalysisModel}
}

// agentRate saves a helper's rating of book id; text is the JSON answer the rules ask for. A book already rated keeps its
// rating, except one the server's own AI made after the rules were handed out: automatic rating works on a looked-up book too.
func (s *Server) agentRate(u *store.User, id int64, text, app string) agentOut {
	v, err := llm.ParseVerdict(text)
	if err != nil {
		return agentErr(http.StatusUnprocessableEntity, "that rating can't be used: "+err.Error()+". Answer again in exactly the format the rules ask for.")
	}
	b, err := s.Store.BookByID(id, nil)
	if err != nil {
		return agentErr(http.StatusNotFound, "no book with book_id "+strconv.FormatInt(id, 10))
	}
	if _, asked := s.agentAsked.Load(b.ID); b.Status == "analyzed" && (!asked || store.KeepsRating(b)) {
		return agentErr(http.StatusConflict, "that book already has a rating; look it up again to read it")
	}
	if err := s.Store.SaveAnalysis(b.ID, v.ToAnalysis(store.AgentLabel(app))); err != nil {
		return agentErr(http.StatusInternalServerError, "could not save the rating")
	}
	s.agentAsked.Delete(b.ID)
	noteCheckRun(checkRun{At: time.Now(), User: u.Username, What: "agent rating", Title: b.Title})
	if b, err = s.Store.BookByID(b.ID, nil); err != nil {
		return agentErr(http.StatusNotFound, "the book was deleted meanwhile")
	}
	return agentOut{http.StatusOK, map[string]any{"rated": true, "book": agentBook(b)}}
}

// handleAgentCheck: POST /api/agent/check {"title","author","isbn"}.
func (s *Server) handleAgentCheck(w http.ResponseWriter, r *http.Request) {
	var f enrich.Found
	if !readJSON(w, r, &f, 4<<10) {
		return
	}
	out := s.agentLookup(auth.UserFrom(r), f)
	writeJSON(w, out.Status, out.Body)
}

// handleAgentRating: POST /api/agent/ratings {"book_id", "verdict"}: verdict is the JSON answer the rules ask for (an
// object, or text holding it).
func (s *Server) handleAgentRating(w http.ResponseWriter, r *http.Request) {
	var body struct {
		BookID  int64           `json:"book_id"`
		Verdict json.RawMessage `json:"verdict"`
		App     string          `json:"app"`
	}
	if !readJSON(w, r, &body, 64<<10) {
		return
	}
	out := s.agentRate(auth.UserFrom(r), body.BookID, verdictText(body.Verdict), body.App)
	writeJSON(w, out.Status, out.Body)
}

// verdictText is a verdict given as an object or as text holding the object.
func verdictText(raw json.RawMessage) string {
	text := string(raw)
	if strings.HasPrefix(text, `"`) {
		_ = json.Unmarshal(raw, &text)
	}
	return text
}
