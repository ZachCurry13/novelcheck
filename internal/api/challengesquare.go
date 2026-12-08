package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/challenge"
	"github.com/zachcurry13/novelcheck/internal/covers"
	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A square's page: the books the viewer finished during the challenge that fit it, library books that would, and
// for squares the AI searches, what it found (saved on the square, so the whole family sees it).

const (
	squareLibraryScan = 800 // library books looked at for a square, newest first
	squareSuggest     = 10
	colorsPerVisit    = 40 // covers read for their colors on one visit (each is decoded once, then kept)
)

type squareBook struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Why    string `json:"why,omitempty"`
}

type squarePick struct {
	ID     int64  `json:"id"`
	Reason string `json:"reason"`
}

// challengeBook is what a rule needs to know about a book.
func (s *Server) challengeBook(b *store.Book, authors map[string]int, finished, verified bool, colorBudget *int) challenge.Book {
	cb := challenge.Book{Title: b.Title, Author: b.Author, Series: b.Series, Genres: b.Genres, Pages: s.Store.BookPrintPages(b.ID)}
	for _, kv := range strings.Split(b.Content, ",") {
		key, src, _ := strings.Cut(strings.TrimSpace(kv), ":")
		if key != "" && (!verified || src == "deep" || src == "parent") { // verified: only what reading the book found
			cb.Content = append(cb.Content, key)
		}
	}
	cb.AuthorRead = authors[strings.ToLower(b.Author)]
	if finished && cb.AuthorRead > 0 {
		cb.AuthorRead-- // this book itself doesn't count as having read the author before
	}
	if colors, ok := s.Store.BookColors(b.ID); ok {
		cb.Colors = colors
	} else if colorBudget != nil && *colorBudget > 0 {
		*colorBudget--
		cb.Colors = s.coverColors(b.ID)
	}
	return cb
}

// coverColors reads a book's cover for its colors and keeps the answer.
func (s *Server) coverColors(id int64) []string {
	copies, _ := s.Store.BookCopies(id)
	path, _, found := covers.Find(copies, s.insideCalibre)
	if !found {
		if p, _, ok := s.Covers.Stored(s.coverName(id) + ".jpg"); ok {
			path, found = p, true
		}
	}
	var colors []string
	if found {
		if f, err := os.Open(path); err == nil {
			colors, _ = challenge.CoverColors(f)
			f.Close()
		}
	}
	s.Store.SaveBookColors(id, colors)
	return colors
}

func ruleLabel(rule string) string {
	for _, r := range challenge.Rules {
		if r.Key == rule {
			return r.Label
		}
	}
	return rule
}

// handleSquare: GET /api/challenges/{id}/squares/{pos}.
func (s *Server) handleSquare(w http.ResponseWriter, r *http.Request) {
	c, mine, ok := s.challengeFor(w, r)
	if !ok {
		return
	}
	pos, err := strconv.Atoi(chi.URLParam(r, "pos"))
	if err != nil || pos < 0 || pos >= len(c.Squares) {
		writeErr(w, http.StatusNotFound, "no such square")
		return
	}
	u := auth.UserFrom(r)
	sq := c.Squares[pos]
	authors := s.Store.AuthorCounts(u.ID)
	budget := colorsPerVisit
	checkable := sq.Rule != "pick" && sq.Rule != "theme"
	var picks []squarePick
	_ = json.Unmarshal([]byte(sq.Picks), &picks)
	picked := map[int64]string{}
	for _, p := range picks {
		picked[p.ID] = p.Reason
	}
	done := map[int64]bool{}
	finished := []squareBook{}
	for _, id := range s.Store.FinishedBetween(u.ID, c.Starts, c.Ends) {
		b, err := s.Store.BookByID(id, u)
		if err != nil {
			continue
		}
		done[id] = true
		why := ""
		switch {
		case checkable && challenge.Fits(sq.Rule, s.challengeBook(b, authors, true, c.Verified, &budget)):
			why = ruleLabel(sq.Rule)
		case picked[id] != "":
			why = picked[id]
		case checkable:
			continue // finished, but not a fit as far as NovelCheck can tell (a story square lists them all: you know what you read)
		}
		finished = append(finished, squareBook{ID: b.ID, Title: b.Title, Author: b.Author, Why: why})
	}
	library := []squareBook{}
	if checkable {
		books, _, _ := s.Store.ListBooks(store.BookFilter{Limit: squareLibraryScan, Sort: "recent"}, u)
		for i := range books {
			b := &books[i]
			if !done[b.ID] && challenge.Fits(sq.Rule, s.challengeBook(b, authors, false, c.Verified, &budget)) {
				library = append(library, squareBook{ID: b.ID, Title: b.Title, Author: b.Author, Why: ruleLabel(sq.Rule)})
				if len(library) == squareSuggest {
					break
				}
			}
		}
	} else {
		if sq.Rule == "theme" { // books NovelCheck read that are really about it
			for _, k := range facts.Match(sq.Prompt) {
				for _, id := range s.Store.ThemeBooks(k, facts.TropeShare, 200) {
					if b, err := s.Store.BookByID(id, u); err == nil && !done[id] && picked[id] == "" && len(library) < squareSuggest && facts.Level(k, s.Store.ThemeShares(id)[k]) == "about" {
						share := s.Store.ThemeShares(id)[k]
						library = append(library, squareBook{ID: b.ID, Title: b.Title, Author: b.Author, Why: fmt.Sprintf("%s: part of %d%% of the book", facts.Label(k), int(share*100))})
						picked[id] = "read"
					}
				}
			}
		}
		for _, p := range picks {
			if b, err := s.Store.BookByID(p.ID, u); err == nil && !done[p.ID] {
				library = append(library, squareBook{ID: b.ID, Title: b.Title, Author: b.Author, Why: p.Reason})
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"square": sq, "rule_label": ruleLabel(sq.Rule), "finished": finished,
		"library": library, "may_change": mine, "may_search": u.CanManage() && sq.Rule == "theme", "verified": c.Verified})
}

// handleSquarePicks: PUT /api/challenges/{id}/squares/{pos}/picks {"picks": [{"id", "reason"}]}, what the AI found
// (the browser ran the search with the collections' AI and a parent saves the result).
func (s *Server) handleSquarePicks(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.challengeFor(w, r)
	if !ok {
		return
	}
	var b struct {
		Picks []squarePick `json:"picks"`
	}
	if !readJSON(w, r, &b, 16<<10) {
		return
	}
	pos, err := strconv.Atoi(chi.URLParam(r, "pos"))
	if err != nil || pos < 0 || pos >= len(c.Squares) || len(b.Picks) > 30 {
		writeErr(w, http.StatusBadRequest, "no such square, or too many books")
		return
	}
	keep := []squarePick{}
	for _, p := range b.Picks {
		if _, err := s.Store.BookByID(p.ID, nil); err == nil {
			if len(p.Reason) > 200 {
				p.Reason = p.Reason[:200]
			}
			keep = append(keep, p)
		}
	}
	raw, _ := json.Marshal(keep)
	picks := string(raw)
	if err := s.Store.SetSquare(c.ID, pos, "", &picks); err != nil {
		writeStoreErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
