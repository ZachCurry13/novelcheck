package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/challenge"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Reading challenges (Stats → Challenges): boards of squares each person fills with books, and family goals. Anyone
// in the family can start one; its maker or a parent can change or remove it.

const maxSquares = 49

func (s *Server) handleChallenges(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	list, err := s.Store.Challenges()
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	out := make([]map[string]any, 0, len(list))
	for i := range list {
		c := &list[i]
		row := map[string]any{"challenge": c}
		if c.Kind == "goal" {
			row["family"], _ = s.Store.FamilyGoal(c)
		} else {
			full, _ := s.Store.ChallengeByID(c.ID)
			marks, _ := s.Store.ChallengeMarks(c.ID, u.ID)
			row["squares"], row["filled"] = len(full.Squares), len(marks)
		}
		out = append(out, row)
	}
	writeJSON(w, http.StatusOK, map[string]any{"challenges": out, "can_manage": u.CanManage()})
}

func (s *Server) handleCreateChallenge(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Name     string   `json:"name"`
		Kind     string   `json:"kind"`
		Goal     int      `json:"goal"`
		Unit     string   `json:"unit"`
		Starts   string   `json:"starts"`
		Ends     string   `json:"ends"`
		Squares  []string `json:"squares"`
		Verified *bool    `json:"verified"` // story squares take only books NovelCheck read (the default)
	}
	if !readJSON(w, r, &b, 32<<10) {
		return
	}
	from, e1 := time.Parse("2006-01-02", b.Starts)
	to, e2 := time.Parse("2006-01-02", b.Ends)
	b.Name = strings.TrimSpace(b.Name)
	if b.Name == "" || len(b.Name) > 120 || e1 != nil || e2 != nil || to.Before(from) {
		writeErr(w, http.StatusBadRequest, "give the challenge a name and its first and last day")
		return
	}
	c := store.Challenge{Name: b.Name, Kind: b.Kind, Goal: b.Goal, Unit: b.Unit, Starts: b.Starts, Ends: b.Ends, Verified: b.Verified == nil || *b.Verified}
	var squares []store.ChallengeSquare
	switch b.Kind {
	case "goal":
		if b.Goal < 1 || b.Goal > 100000 || (b.Unit != "books" && b.Unit != "hours") {
			writeErr(w, http.StatusBadRequest, "a family goal needs a number of books or hours")
			return
		}
	case "board":
		c.Unit = "books"
		for _, p := range b.Squares {
			if p = strings.TrimSpace(p); p != "" && len(p) <= 200 {
				squares = append(squares, store.ChallengeSquare{Prompt: p, Rule: challenge.Guess(p)})
			}
		}
		if len(squares) == 0 || len(squares) > maxSquares {
			writeErr(w, http.StatusBadRequest, "a board needs 1 to 49 squares, one per line")
			return
		}
	default:
		writeErr(w, http.StatusBadRequest, "a challenge is a board or a family goal")
		return
	}
	id, err := s.Store.CreateChallenge(c, squares, auth.UserFrom(r).ID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	go s.writeMeanings(id, squares) // what each square means, in one sentence (the maker can change it)
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// challengeFor loads the challenge in the address; mine says whether the viewer may change it.
func (s *Server) challengeFor(w http.ResponseWriter, r *http.Request) (c *store.Challenge, mine bool, ok bool) {
	id, ok := pathID(r, "id")
	if ok {
		c, _ = s.Store.ChallengeByID(id)
	}
	if c == nil {
		writeErr(w, http.StatusNotFound, "no such challenge")
		return nil, false, false
	}
	u := auth.UserFrom(r)
	return c, u.CanManage() || (c.CreatedBy != nil && *c.CreatedBy == u.ID), true
}

func (s *Server) handleChallenge(w http.ResponseWriter, r *http.Request) {
	c, mine, ok := s.challengeFor(w, r)
	if !ok {
		return
	}
	marks, _ := s.Store.ChallengeMarks(c.ID, auth.UserFrom(r).ID)
	out := map[string]any{"challenge": c, "marks": marks, "may_change": mine, "rules": challenge.Rules}
	if c.Kind == "goal" {
		out["family"], _ = s.Store.FamilyGoal(c)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDeleteChallenge(w http.ResponseWriter, r *http.Request) {
	c, mine, ok := s.challengeFor(w, r)
	if !ok {
		return
	}
	if !mine {
		writeErr(w, http.StatusForbidden, "only the one who made it, or a parent, can remove it")
		return
	}
	if err := s.Store.DeleteChallenge(c.ID); err != nil {
		writeStoreErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleSquareRule: PUT /api/challenges/{id}/squares/{pos} {"rule"} or {"meaning"}.
func (s *Server) handleSquareRule(w http.ResponseWriter, r *http.Request) {
	c, mine, ok := s.challengeFor(w, r)
	if !ok {
		return
	}
	var b struct {
		Rule    string  `json:"rule"`
		Meaning *string `json:"meaning"`
	}
	if !readJSON(w, r, &b, 2<<10) {
		return
	}
	pos, err := strconv.Atoi(chi.URLParam(r, "pos"))
	if !mine || err != nil || (b.Meaning == nil && !challenge.Known(b.Rule)) || (b.Meaning != nil && len(*b.Meaning) > 300) {
		writeErr(w, http.StatusBadRequest, "pick one of the ways to match books (only the maker or a parent can change it)")
		return
	}
	if b.Meaning != nil {
		err = s.Store.SetSquareMeaning(c.ID, pos, *b.Meaning)
	} else {
		err = s.Store.SetSquare(c.ID, pos, b.Rule, nil)
	}
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such square")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleMarkSquare: PUT /api/challenges/{id}/marks/{pos} {"book_id"} (0 empties the square), for the viewer's own board.
func (s *Server) handleMarkSquare(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.challengeFor(w, r)
	if !ok {
		return
	}
	var b struct {
		BookID int64 `json:"book_id"`
	}
	if !readJSON(w, r, &b, 1<<10) {
		return
	}
	u := auth.UserFrom(r)
	pos, err := strconv.Atoi(chi.URLParam(r, "pos"))
	if err != nil || pos < 0 || pos >= len(c.Squares) {
		writeErr(w, http.StatusNotFound, "no such square")
		return
	}
	if b.BookID != 0 {
		if _, err := s.Store.BookByID(b.BookID, u); err != nil {
			writeErr(w, http.StatusNotFound, "no such book")
			return
		}
	}
	if err := s.Store.MarkSquare(c.ID, u.ID, pos, b.BookID); err != nil {
		writeStoreErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
