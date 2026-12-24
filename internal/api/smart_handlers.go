package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// What the smart library knows, for the book page and Find that book. Recaps and characters only go as far as the
// reader's own place, so nothing is spoiled.

const defaultWPM = 250

type smartTheme struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Share float64 `json:"share"`
	Level string  `json:"level"`
}

func themesOf(shares map[string]float64) []smartTheme {
	out := []smartTheme{}
	for k, v := range shares {
		if l := facts.Level(k, v); l != "" {
			out = append(out, smartTheme{k, facts.Label(k), v, l})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Share > out[j].Share || out[i].Share == out[j].Share && out[i].Key < out[j].Key
	})
	return out
}

// measured is a book's word count and level, worked out from its file (no AI) the first time it is asked for.
func (s *Server) measured(id int64) store.BookFacts {
	f, ok := s.Store.Facts(id)
	if ok && f.Words > 0 || s.Deep == nil {
		return f
	}
	path, found := s.Deep.EPUBFor(id)
	if !found {
		return f
	}
	secs, err := epub.Read(path)
	if err != nil {
		return f
	}
	var all strings.Builder
	for _, sc := range secs {
		all.WriteString(sc.Text + " ")
	}
	f.Words, f.Grade = facts.Measure(all.String())
	if f.Words > 0 {
		s.Store.SaveMeasure(id, f.Words, f.Grade)
	}
	return f
}

// handleSmartBook: GET /api/books/{id}/smart[?at=0..1]: at defaults to the reader's own place.
func (s *Server) handleSmartBook(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusNotFound, "no such book")
		return
	}
	b, err := s.Store.BookByID(id, u)
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such book")
		return
	}
	f := s.measured(id)
	place := s.Store.ReadingProgress(u.ID)[id].Percent
	at := place
	if v, err := strconv.ParseFloat(r.URL.Query().Get("at"), 64); err == nil && v >= 0 && v <= 1 {
		at = v
	}
	out := map[string]any{"words": f.Words, "grade": f.Grade, "read": f.DoneAt > 0, "at": at, "place": place,
		"themes": themesOf(s.Store.ThemeShares(id))}
	if f.Words > 0 {
		wpm := s.Store.ReadingSpeed(u.ID, defaultWPM)
		out["wpm"], out["minutes"] = wpm, int(float64(f.Words)*(1-place)/float64(wpm))
	}
	type recap struct {
		Label string `json:"label"`
		Text  string `json:"text"`
	}
	type heavy struct {
		From float64  `json:"from"`
		To   float64  `json:"to"`
		What []string `json:"what"`
	}
	recaps, heads := []recap{}, []heavy{}
	people, order := map[string]string{}, []string{}
	for _, p := range s.Store.BookParts(id) {
		if p.Recap == "" { // the reading went on without it: say so, also where the heavy scenes are listed
			what := "a part the AI couldn't read"
			p.Recap = "(The AI couldn't read this part.)"
			if p.Why == store.NotTheBook {
				what = "what looks like a sample of another book (not checked)"
				p.Recap = "(Not read from here on: " + p.Label + ". It looks like a sample of another book, or other extras.)"
			}
			heads = append(heads, heavy{p.From, p.To, []string{what}})
		}
		if what := splitList(p.Heavy); len(what) > 0 { // where, not what happens: safe to show ahead
			labels := make([]string, len(what))
			for i, k := range what {
				labels[i] = facts.HeavyLabel(k)
			}
			heads = append(heads, heavy{p.From, p.To, labels})
		}
		if p.To > at+0.005 {
			continue // not read that far: no spoilers
		}
		recaps = append(recaps, recap{p.Label, p.Recap})
		var list []facts.Person
		_ = json.Unmarshal([]byte(p.People), &list)
		for _, x := range list {
			if _, seen := people[x.Name]; !seen {
				order = append(order, x.Name)
			}
			if x.Who != "" {
				people[x.Name] = x.Who
			}
		}
	}
	who := make([]facts.Person, len(order))
	for i, n := range order {
		who[i] = facts.Person{Name: n, Who: people[n]}
	}
	out["recap"], out["people"], out["heavy"] = recaps, who, heads
	if b.Series != "" && b.SeriesIndex > 1 {
		if books, err := s.Store.SeriesBooks(b.Series, u); err == nil {
			for _, o := range books {
				if o.SeriesIndex < b.SeriesIndex && o.ID != id {
					if of, ok := s.Store.Facts(o.ID); ok && of.DoneAt > 0 {
						out["previous"] = map[string]any{"id": o.ID, "title": o.Title}
					}
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// handleQuestions: POST /api/books/{id}/questions: discussion questions, written once and kept.
func (s *Server) handleQuestions(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusNotFound, "no such book")
		return
	}
	b, err := s.Store.BookByID(id, u)
	f, known := s.Store.Facts(id)
	if err != nil || !known || f.DoneAt == 0 {
		writeErr(w, http.StatusConflict, "the smart library hasn't read this book yet")
		return
	}
	var qs []string
	if json.Unmarshal([]byte(f.Questions), &qs) != nil || len(qs) == 0 {
		var notes strings.Builder
		for _, p := range s.Store.BookParts(id) {
			notes.WriteString(p.Recap + " ")
			if notes.Len() > 12000 {
				break
			}
		}
		var got struct {
			Questions []string `json:"questions"`
		}
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		system := `You write discussion questions for a family or book club. Use only the notes given. 5 open questions, plain words, no spoilers of the ending in the wording. Reply with JSON only: {"questions": ["...", "..."]}`
		if _, err := llm.Ask(ctx, s.Store, s.Store.AIConfigs(), id, system, fmt.Sprintf("Book: %s by %s\nNotes: %s", b.Title, b.Author, notes.String()), func(out string) error {
			if err := decodeJSON(out, &got); err != nil || len(got.Questions) == 0 {
				return errors.New("no questions")
			}
			return nil
		}); err != nil {
			writeErr(w, http.StatusBadGateway, "the AI couldn't write questions just now")
			return
		}
		qs = got.Questions
		if len(qs) > 8 {
			qs = qs[:8]
		}
		s.Store.SaveQuestions(id, qs)
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": qs})
}

func (s *Server) smartHits(u *store.User, ids []int64) []map[string]any {
	out := []map[string]any{}
	for _, id := range ids {
		if b, err := s.Store.BookByID(id, u); err == nil { // kids' rules apply
			out = append(out, map[string]any{"id": b.ID, "title": b.Title, "author": b.Author, "themes": themesOf(s.Store.ThemeShares(id))})
		}
	}
	return out
}

// handleSmart: GET /api/smart: the themes with how many read books have them, and how the reading is going.
func (s *Server) handleSmart(w http.ResponseWriter, r *http.Request) {
	counts, some := s.Store.ThemeCounts(facts.About), s.Store.ThemeCounts(facts.TropeShare)
	list := []map[string]any{}
	for _, t := range facts.Themes {
		n := counts[t.Key]
		if t.Group == "Tropes" {
			n = some[t.Key]
		}
		if n > 0 {
			list = append(list, map[string]any{"key": t.Key, "label": t.Label, "group": t.Group, "books": n})
		}
	}
	read, failed, total := s.Store.ReadProgressCounts()
	smartNow.Lock()
	status := map[string]any{"on": s.Store.SettingBool(store.KeySmartRead), "read": read, "failed": failed, "total": total,
		"now": smartNow.title, "part": smartNow.done, "parts": smartNow.of, "waiting_for": smartNow.waitingFor}
	smartNow.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"themes": list, "status": status, "admin": auth.UserFrom(r).IsAdmin()})
}

// handleSmartBooks: GET /api/smart/books?theme= or ?q=.
func (s *Server) handleSmartBooks(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	if k := r.URL.Query().Get("theme"); facts.Label(k) != "" {
		min := facts.About
		if facts.Level(k, facts.TropeShare) == "about" {
			min = facts.TropeShare
		}
		writeJSON(w, http.StatusOK, map[string]any{"books": s.smartHits(u, s.Store.ThemeBooks(k, min, 100))})
		return
	}
	var words []string
	for _, f := range strings.Fields(strings.ToLower(r.URL.Query().Get("q"))) {
		if f = strings.Trim(f, `.,!?"'`); len(f) >= 3 && !stopWords[f] && len(words) < 6 {
			words = append(words, f)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"books": s.smartHits(u, s.Store.SearchParts(words, 30))})
}

var stopWords = map[string]bool{"the": true, "and": true, "who": true, "that": true, "with": true, "book": true, "one": true, "where": true, "about": true, "has": true, "her": true, "his": true}
