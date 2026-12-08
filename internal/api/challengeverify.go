package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/challenge"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Verified story squares: on a board set to "only books NovelCheck read", a square like "a book with a map" is
// checked against the books' own text. The AI turns the square's meaning into words to look for, every book with a
// finished Deep Scan is searched for them, the AI judges the passages found, and a book is kept only when it quotes
// a passage that really is in the book: that quote is shown as the proof. Only local AIs are asked (the passages are
// the family's books). A clear miss is still possible, so the proof is there for a person to judge.

const (
	verifyMaxBooks    = 400
	verifyPassages    = 3
	verifyAround      = 70 // words each side of a hit
	meaningSystem     = `You explain the squares of a reading challenge board. For each square, write ONE plain sentence (under 25 words) saying what kind of book counts, so everyone in a family reads it the same way. No spoilers, no titles. Reply with JSON only: {"meanings": ["...", "..."]} in the same order as the squares.`
	wordsSystem       = `You help search a book's text. Give 6 to 12 single words or two-word phrases that would very likely appear in the text of a book that fits the square below (for "a book with a map": map, maps, chart). Plain words only. Reply with JSON only: {"words": ["...", "..."]}`
	judgeSystemFormat = `A reading challenge square: %q. What counts: %s
You get passages from one book. Decide whether they clearly show the book fits the square. Answer "yes" only when a passage shows it plainly; a passing mention or a different meaning of the word is "no".
Reply with JSON only: {"fits": "yes" or "no", "quote": "the exact words from a passage that show it (8 to 30 words), or empty", "reason": "under 12 words, no spoilers"}`
)

type verifyJob struct {
	Status string `json:"status"` // running | done | error
	Done   int    `json:"done"`
	Total  int    `json:"total"`
	Found  int    `json:"found"`
	Error  string `json:"error,omitempty"`
}

var verifyJobs = struct {
	sync.Mutex
	m map[string]*verifyJob
}{m: map[string]*verifyJob{}}

// localAIs are the AIs that may read the family's books. With a Deep Scan machine set up, only it: it is the one
// chosen for reading whole books, and a small backup model on the server would tag them badly without saying so
// (while it is off, the reading waits). Without one, the AIs on the family's own computers.
func (s *Server) localAIs() []store.AIConfig {
	if d, ok := s.Store.DeepAI(); ok && llm.IsLocal(d.BaseURL) {
		return []store.AIConfig{d}
	}
	var out []store.AIConfig
	for _, ai := range s.Store.AIConfigs() {
		if llm.IsLocal(ai.BaseURL) {
			out = append(out, ai)
		}
	}
	return out
}

// writeMeanings asks the AI for each square's meaning and saves the ones it gives (in the background, after a board
// is made; the maker can change any of them).
func (s *Server) writeMeanings(id int64, squares []store.ChallengeSquare) {
	ais := s.Store.AIConfigs()
	if len(ais) == 0 || len(squares) == 0 {
		return
	}
	var b strings.Builder
	for i, q := range squares {
		fmt.Fprintf(&b, "%d. %s\n", i+1, q.Prompt)
	}
	var got struct {
		Meanings []string `json:"meanings"`
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	_, err := llm.Ask(ctx, s.Store, ais, 0, meaningSystem, "Squares:\n"+b.String(), func(out string) error {
		if err := decodeJSON(out, &got); err != nil || len(got.Meanings) != len(squares) {
			return errors.New("not one meaning per square")
		}
		return nil
	})
	if err != nil {
		log.Printf("challenge %d: square meanings: %v", id, err)
		return
	}
	for i, m := range got.Meanings {
		if m = strings.TrimSpace(m); m != "" && len(m) <= 300 {
			_ = s.Store.SetSquareMeaning(id, i, m)
		}
	}
}

func decodeJSON(out string, v any) error {
	a, z := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if a < 0 || z <= a {
		return errors.New("no JSON")
	}
	return json.Unmarshal([]byte(out[a:z+1]), v)
}

// handleVerifySquare: POST /api/challenges/{id}/squares/{pos}/verify starts the search of the read books (parents).
func (s *Server) handleVerifySquare(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.challengeFor(w, r)
	if !ok {
		return
	}
	pos, err := strconv.Atoi(chi.URLParam(r, "pos"))
	if err != nil || pos < 0 || pos >= len(c.Squares) {
		writeErr(w, http.StatusNotFound, "no such square")
		return
	}
	ais := s.localAIs()
	if len(ais) == 0 || s.Deep == nil {
		writeErr(w, http.StatusConflict, "checking books against their text needs an AI on your own computer (the books' text isn't sent online)")
		return
	}
	raw := make([]byte, 8)
	_, _ = rand.Read(raw)
	id := hex.EncodeToString(raw)
	job := &verifyJob{Status: "running"}
	verifyJobs.Lock()
	verifyJobs.m[id] = job
	verifyJobs.Unlock()
	go s.verifySquare(c.ID, c.Squares[pos], ais, job)
	writeJSON(w, http.StatusAccepted, map[string]string{"job": id})
}

func (s *Server) handleVerifyJob(w http.ResponseWriter, r *http.Request) {
	verifyJobs.Lock()
	job := verifyJobs.m[chi.URLParam(r, "job")]
	var cp verifyJob
	if job != nil {
		cp = *job
	}
	verifyJobs.Unlock()
	if job == nil {
		writeErr(w, http.StatusNotFound, "that search is gone; start it again")
		return
	}
	writeJSON(w, http.StatusOK, cp)
}

func (s *Server) verifySquare(challengeID int64, sq store.ChallengeSquare, ais []store.AIConfig, job *verifyJob) {
	set := func(f func()) { verifyJobs.Lock(); f(); verifyJobs.Unlock() }
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Hour)
	defer cancel()
	meaning := sq.Meaning
	if meaning == "" {
		meaning = sq.Prompt
	}
	var w struct {
		Words []string `json:"words"`
	}
	if _, err := llm.Ask(ctx, s.Store, ais, 0, wordsSystem, "Square: "+sq.Prompt+"\nWhat counts: "+meaning, func(out string) error {
		if err := decodeJSON(out, &w); err != nil || len(w.Words) == 0 {
			return errors.New("no words")
		}
		return nil
	}); err != nil {
		set(func() { job.Status, job.Error = "error", err.Error() })
		return
	}
	read := s.Store.DeepReadIDs()
	ids := make([]int64, 0, len(read))
	for id := range read {
		ids = append(ids, id)
	}
	if len(ids) > verifyMaxBooks {
		ids = ids[:verifyMaxBooks]
	}
	set(func() { job.Total = len(ids) })
	system := fmt.Sprintf(judgeSystemFormat, sq.Prompt, meaning)
	var picks []squarePick
	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		if p, ok := s.verifyBook(ctx, id, w.Words, system, ais); ok {
			picks = append(picks, p)
		}
		set(func() { job.Done++; job.Found = len(picks) })
	}
	raw, _ := json.Marshal(picks)
	str := string(raw)
	if err := s.Store.SetSquare(challengeID, sq.Pos, "", &str); err != nil {
		set(func() { job.Status, job.Error = "error", err.Error() })
		return
	}
	set(func() { job.Status = "done" })
}

// verifyBook searches one read book's text and asks the AI about what it found (ok false: not shown to fit).
func (s *Server) verifyBook(ctx context.Context, id int64, words []string, system string, ais []store.AIConfig) (squarePick, bool) {
	path, ok := s.Deep.EPUBFor(id)
	if !ok {
		return squarePick{}, false
	}
	secs, err := epub.Read(path)
	if err != nil {
		return squarePick{}, false
	}
	parts := make([]challenge.Section, len(secs))
	for i, sc := range secs {
		parts[i] = challenge.Section{Title: sc.Title, Text: sc.Text}
	}
	passages := challenge.Passages(parts, words, verifyPassages, verifyAround)
	if len(passages) == 0 {
		return squarePick{}, false
	}
	b, err := s.Store.BookByID(id, nil)
	if err != nil {
		return squarePick{}, false
	}
	user := fmt.Sprintf("Book: %s by %s\n\nPassages:\n%s", b.Title, b.Author, strings.Join(passages, "\n\n"))
	var a struct {
		Fits   string `json:"fits"`
		Quote  string `json:"quote"`
		Reason string `json:"reason"`
	}
	if _, err := llm.Ask(ctx, s.Store, ais, id, system, user, func(out string) error { return decodeJSON(out, &a) }); err != nil {
		return squarePick{}, false
	}
	if !strings.EqualFold(strings.TrimSpace(a.Fits), "yes") || !challenge.QuoteIn(a.Quote, passages) {
		return squarePick{}, false // a yes without a real quote from the book isn't proof
	}
	return squarePick{ID: id, Reason: fmt.Sprintf("“%s” (%s)", strings.TrimSpace(a.Quote), strings.TrimSpace(a.Reason))}, true
}
