package api

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A helper finds a book in the library (or on the person's Nightstand) and reads it as a Deep Scan, one question at a
// time (deepread.AgentNext / AgentAnswer). The server's own AI does none of the reading.

const maxFindBooks = 20

// agentFind lists library books by title or author, or the person's Nightstand ("reading", "nightstand").
func (s *Server) agentFind(u *store.User, query, list string, limit int) agentOut {
	if limit <= 0 || limit > maxFindBooks {
		limit = maxFindBooks
	}
	var books []*store.Book
	switch list {
	case "reading", "nightstand":
		items, err := s.Store.ListQueue(u.ID, false)
		if err != nil {
			return agentErr(http.StatusInternalServerError, "could not read the Nightstand")
		}
		for _, it := range items {
			if it.Status != "reading" && (list != "nightstand" || it.Status != "queued") {
				continue
			}
			if b, err := s.Store.BookByID(it.BookID, u); err == nil {
				books = append(books, b)
			}
		}
	default:
		if strings.TrimSpace(query) == "" {
			return agentErr(http.StatusBadRequest, `give a title or author in "query", or list "reading" or "nightstand"`)
		}
		found, _, err := s.Store.ListBooks(store.BookFilter{Query: query, Limit: limit, Sort: "title"}, u)
		if err != nil {
			return agentErr(http.StatusInternalServerError, "search failed")
		}
		for i := range found {
			books = append(books, &found[i])
		}
	}
	out := []map[string]any{}
	for _, b := range books {
		if len(out) == limit {
			break
		}
		_, epub := s.Deep.EPUBFor(b.ID)
		scanned := strings.HasPrefix(b.AnalysisModel, store.DeepModelPrefix)
		out = append(out, map[string]any{"book_id": b.ID, "title": b.Title, "author": b.Author, "spice_level": b.SpiceLevel,
			"deep_scanned": scanned, "scanned_by": strings.TrimPrefix(b.AnalysisModel, store.DeepModelPrefix), "confidence": b.Confidence,
			"recheck_suggested": scanned && recheckSuggested(b.AnalysisModel, b.Confidence), "can_deep_scan": epub})
	}
	return agentOut{http.StatusOK, map[string]any{"books": out}}
}

// agentDeepOut turns a scan step or its error into an answer for the helper.
func agentDeepOut(step deepread.Step, err error) agentOut {
	switch {
	case errors.Is(err, deepread.ErrAgentAnswer):
		return agentErr(http.StatusUnprocessableEntity, err.Error())
	case err != nil:
		return agentErr(http.StatusConflict, err.Error())
	}
	return agentOut{http.StatusOK, step}
}

func (s *Server) agentDeepNext(u *store.User, bookID int64) agentOut {
	return agentDeepOut(s.Deep.AgentNext(u, bookID))
}

func (s *Server) agentDeepAnswer(u *store.User, bookID int64, stage, answer, app string) agentOut {
	return agentDeepOut(s.Deep.AgentAnswer(u, bookID, stage, answer, app))
}

// GET /api/agent/books?q=&list=reading|nightstand
func (s *Server) handleAgentBooks(w http.ResponseWriter, r *http.Request) {
	out := s.agentFind(auth.UserFrom(r), r.URL.Query().Get("q"), r.URL.Query().Get("list"), 0)
	writeJSON(w, out.Status, out.Body)
}

// POST /api/agent/deep/next {"book_id"}
func (s *Server) handleAgentDeepNext(w http.ResponseWriter, r *http.Request) {
	var body struct {
		BookID int64 `json:"book_id"`
	}
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	out := s.agentDeepNext(auth.UserFrom(r), body.BookID)
	writeJSON(w, out.Status, out.Body)
}

// POST /api/agent/deep/answer {"book_id", "stage", "answer"}
func (s *Server) handleAgentDeepAnswer(w http.ResponseWriter, r *http.Request) {
	var body struct {
		BookID int64  `json:"book_id"`
		Stage  string `json:"stage"`
		Answer string `json:"answer"`
		App    string `json:"app"`
	}
	if !readJSON(w, r, &body, 96<<10) {
		return
	}
	out := s.agentDeepAnswer(auth.UserFrom(r), body.BookID, body.Stage, body.Answer, body.App)
	writeJSON(w, out.Status, out.Body)
}

var modelSize = regexp.MustCompile(`(?i)(?:^|[:\-_ ])(\d+(?:\.\d+)?)b(?:$|[^a-z])`)

// recheckSuggested says a Deep Scan is worth doing again: the AI wasn't sure of it, or a small local model (14B parameters
// or fewer, by the size in its name) read it. A scan by an AI app or a bigger model is left alone.
// shortcut: the size comes from the model's name ("qwen2.5:7b"); a name without one counts as big enough.
func recheckSuggested(model, confidence string) bool {
	if confidence == "low" || confidence == "medium" {
		return true
	}
	m := modelSize.FindStringSubmatch(strings.TrimPrefix(model, store.DeepModelPrefix))
	if m == nil {
		return false
	}
	n, _ := strconv.ParseFloat(m[1], 64)
	return n > 0 && n <= 14
}
