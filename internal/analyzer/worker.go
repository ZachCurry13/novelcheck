// Package analyzer runs queued book analyses one at a time, honoring the
// admin's token-per-hour cap and scan delay.
package analyzer

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/zachcurry13/novelcheck/internal/calibre"
	"github.com/zachcurry13/novelcheck/internal/enrich"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/safe"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Status is reported to the admin dashboard.
type Status struct {
	QueueLength int    `json:"queue_length"`
	CurrentBook int64  `json:"current_book_id"`
	CurrentName string `json:"current_title"`
	State       string `json:"state"` // idle | enriching | analyzing | rate_limited | delaying
	LastError   string `json:"last_error"`
}

type Worker struct {
	Store *store.Store

	mu     sync.Mutex
	queue  []int64
	rerate map[int64]bool // analyzed books being re-rated in place (stay visible meanwhile)
	night  []int64        // re-rates waiting for the quiet hours (RerateOvernight)
	status Status
	wake   chan struct{}
	cur    *run // the current pass through the queue (Run's goroutine only)

	// NewEnricher builds the book-lookup client (tests point it at a fake).
	NewEnricher func() *enrich.Client
}

// Enricher is the Open Library / Google Books client for lookups.
func (w *Worker) Enricher() *enrich.Client {
	if w.NewEnricher != nil {
		return w.NewEnricher()
	}
	c := enrich.New(w.Store.Setting(store.KeyGoogleBooksAPIKey))
	c.English = strings.HasPrefix(w.Store.Setting(store.KeyLanguage), "English") || w.Store.Setting(store.KeyLanguage) == ""
	return c
}

func New(st *store.Store) *Worker {
	return &Worker{Store: st, wake: make(chan struct{}, 1), status: Status{State: "idle"}}
}

// Enqueue schedules books for analysis (already marked 'queued' by caller or
// marked here). front=true puts them ahead of any batch (single-book scans).
func (w *Worker) Enqueue(front bool, ids ...int64) {
	for _, id := range ids {
		_ = w.Store.SetStatus(id, "queued", "")
	}
	w.mu.Lock()
	if front {
		w.queue = append(append([]int64{}, ids...), w.queue...)
	} else {
		w.queue = append(w.queue, ids...)
	}
	w.status.QueueLength = len(w.queue)
	w.mu.Unlock()
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Rerate re-analyzes already-rated books (e.g. onto the pepper scale) after
// any other queued work. Their current rating stays in place until the new
// one is saved, so kids don't lose access meanwhile; a failure keeps the old
// rating. Returns how many were added.
func (w *Worker) Rerate(ids ...int64) int {
	w.mu.Lock()
	if w.rerate == nil {
		w.rerate = map[int64]bool{}
	}
	added := 0
	for _, id := range ids {
		if !w.rerate[id] {
			w.rerate[id] = true
			w.queue = append(w.queue, id)
			added++
		}
	}
	w.status.QueueLength = len(w.queue)
	w.mu.Unlock()
	select {
	case w.wake <- struct{}{}:
	default:
	}
	return added
}

// RerateOvernight is Rerate, but the books wait for the automatic-rating hours (Admin → AI & Scans) and go in
// batches then, so a whole library is not rated in the middle of the day. With no hours set they go at once.
func (w *Worker) RerateOvernight(ids ...int64) int {
	w.mu.Lock()
	seen := map[int64]bool{}
	for _, id := range w.night {
		seen[id] = true
	}
	added := 0
	for _, id := range ids {
		if !seen[id] && !w.rerate[id] {
			w.night = append(w.night, id)
			seen[id] = true
			added++
		}
	}
	w.mu.Unlock()
	select {
	case w.wake <- struct{}{}:
	default:
	}
	return added
}

// feedNight moves the next overnight re-rates into the queue when the hours are open.
func (w *Worker) feedNight(now time.Time) int {
	if !RateHoursOpen(w.Store, now) {
		return 0
	}
	w.mu.Lock()
	n := min(len(w.night), maxFeed)
	batch := append([]int64{}, w.night[:n]...)
	w.night = w.night[n:]
	w.mu.Unlock()
	if n > 0 {
		w.Rerate(batch...)
	}
	return n
}

// takeRerate reports (and clears) whether id was queued by Rerate.
func (w *Worker) takeRerate(id int64) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	r := w.rerate[id]
	delete(w.rerate, id)
	return r
}

// Wipe drops everything waiting and returns queued books to Pending.
func (w *Worker) Wipe() (int64, error) {
	w.mu.Lock()
	w.queue = nil
	w.rerate = nil
	w.night = nil
	w.status.QueueLength = 0
	w.mu.Unlock()
	return w.Store.ResetQueued()
}

func (w *Worker) Status() Status {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.status
}

func (w *Worker) setState(state string, id int64, title string) {
	w.mu.Lock()
	w.status.State, w.status.CurrentBook, w.status.CurrentName = state, id, title
	w.mu.Unlock()
}

func (w *Worker) pop() (int64, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.queue) == 0 {
		return 0, false
	}
	id := w.queue[0]
	w.queue = w.queue[1:]
	w.status.QueueLength = len(w.queue)
	return id, true
}

// Run processes the queue until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) {
	for {
		id, ok := w.pop()
		if !ok {
			if w.feed(time.Now()) > 0 || w.feedNight(time.Now()) > 0 { // automatic rating: the next waiting books
				continue
			}
			w.runDone()
			w.setState("idle", 0, "")
			select {
			case <-ctx.Done():
				return
			case <-w.wake:
				continue
			case <-time.After(feedEvery):
				continue
			}
		}
		// One book's trouble (even a panic) must not stop the worker or the app.
		var saved bool
		if w.takeRerate(id) {
			err := safe.Run(fmt.Sprintf("re-rating book %d", id), func() (err error) { saved, err = w.rerateOne(ctx, id); return err })
			if err != nil && ctx.Err() != nil {
				return // the app is shutting down: that is not a failure, and the book keeps its rating
			}
			if err != nil {
				log.Printf("re-rating book %d failed (kept its old rating): %v", id, err)
			}
			w.runBook(saved, err)
		} else {
			err := safe.Run(fmt.Sprintf("rating book %d", id), func() (err error) { saved, err = w.process(ctx, id); return err })
			if err != nil && ctx.Err() != nil {
				return // shutting down: the book stays as it was and is queued again at the next start
			}
			if err != nil {
				log.Printf("analysis of book %d failed: %v", id, err)
				w.mu.Lock()
				w.status.LastError = fmt.Sprintf("book %d: %v", id, err)
				w.mu.Unlock()
				_ = w.Store.SetStatus(id, "error", err.Error())
				// Same error text is grouped into one notification with a count.
				w.Store.Notify("warning", "analysis", "Rating books is failing: "+err.Error(), "#/system")
			}
			w.runBook(saved, err)
		}
		if ctx.Err() != nil {
			return
		}
		if d := w.Store.SettingInt(store.KeyScanDelaySeconds); d > 0 {
			w.setState("delaying", 0, "")
			sleep(ctx, time.Duration(d)*time.Second)
		}
	}
}

// process rates a queued book; saved reports whether a rating was stored.
func (w *Worker) process(ctx context.Context, id int64) (saved bool, err error) {
	b, err := w.Store.BookByID(id, nil)
	if err != nil {
		return false, nil // deleted meanwhile
	}
	if b.Status != "queued" {
		return false, nil // wiped from the queue after being popped
	}
	_ = w.Store.SetStatus(id, "processing", "")

	a, err := w.rate(ctx, b, func() bool {
		cur, err := w.Store.BookByID(id, nil)
		return err == nil && cur.Status == "processing" // not wiped while waiting
	})
	if w.overtaken(b) {
		return false, nil
	}
	if err != nil || a == nil {
		return false, err
	}
	return true, w.Store.SaveAnalysis(id, *a)
}

// overtaken says the book got a rating while this AI was still working on one (a parent's, an AI app's, a Deep Scan's):
// that one stays. was is the book as it was before the AI was asked.
func (w *Worker) overtaken(was *store.Book) bool {
	cur, err := w.Store.BookByID(was.ID, nil)
	if err != nil {
		return true // the book is gone
	}
	at := func(b *store.Book) string {
		if b.AnalyzedAt == nil {
			return ""
		}
		return *b.AnalyzedAt
	}
	return cur.Status == "analyzed" && (at(cur) != at(was) || cur.AnalysisModel != was.AnalysisModel)
}

// rate fetches a blurb if needed, waits for token budget, then asks each
// model in order until one gives a valid verdict. still is re-checked after
// waiting; if it returns false, rate gives up quietly (nil, nil).
func (w *Worker) rate(ctx context.Context, b *store.Book, still func() bool) (*store.Analysis, error) {
	id := b.ID
	if b.Blurb == "" {
		w.setState("enriching", id, b.Title)
		w.fillBlurb(ctx, b)
	}

	user := llm.UserPromptWith(b.Title, b.Author, b.Blurb, b.HCWarnings, b.HCMoods)
	est := llm.EstimateTokens(w.systemPrompt()+user) + llm.ExpectedCompletionTokens
	if err := w.waitForBudget(ctx, id, b.Title, est); err != nil {
		return nil, err
	}
	if !still() {
		return nil, nil
	}

	w.setState("analyzing", id, b.Title)
	a, err := w.askAIs(ctx, id, user)
	return unsureWithout(a, b.Blurb), err
}

// unsureWithout marks a rating made without any description as unsure: the
// AI could only guess from the title (⚠ Needs review).
func unsureWithout(a *store.Analysis, blurb string) *store.Analysis {
	if a != nil && strings.TrimSpace(blurb) == "" {
		a.Confidence = "low"
	}
	return a
}

// fillBlurb looks up a book's description (Open Library, then Google Books,
// then what the library had) and saves it.
func (w *Worker) fillBlurb(ctx context.Context, b *store.Book) {
	blurb, _ := w.Enricher().Blurb(ctx, b.Title, b.Author, b.ISBN, b.Description)
	b.Blurb = calibre.StripHTML(blurb)
	_ = w.Store.SetBlurb(b.ID, b.Blurb)
}

// rerateOne re-rates an analyzed book without taking it out of the library:
// its status stays "analyzed" and a failure keeps the old rating. Books a
// parent rated or a Deep Scan read keep their rating and only get their
// content items checked.
func (w *Worker) rerateOne(ctx context.Context, id int64) (saved bool, err error) {
	b, err := w.Store.BookByID(id, nil)
	keep := err == nil && store.KeepsRating(b)
	if err != nil || b.Status != "analyzed" || keep && store.ContentChecked(b) {
		return false, nil // gone, re-queued normally, or nothing left to check
	}
	a, err := w.rate(ctx, b, func() bool { return true })
	if err != nil || a == nil {
		return false, err
	}
	if w.overtaken(b) {
		return false, nil
	}
	if keep {
		return true, w.Store.SaveContent(id, a.Content, store.SourceAI, a.Premise)
	}
	return true, w.Store.SaveAnalysis(id, *a)
}

// waitForBudget blocks while the trailing-hour token total plus this call's
// estimate would exceed the configured cap (0 = unlimited).
func (w *Worker) waitForBudget(ctx context.Context, id int64, title string, est int) error {
	for waited := false; ; waited = true {
		limit := w.Store.SettingInt(store.KeyTokensPerHour)
		used, err := w.Store.TokensSince("-1 hour")
		if err != nil {
			return err
		}
		if limit <= 0 || used+est <= limit || used == 0 {
			if waited {
				w.Store.Resolve("token-cap")
			}
			return nil
		}
		if !waited {
			w.Store.Notify("warning", "token-cap", tokenCapMessage(limit), "#/admin")
		}
		w.setState("rate_limited", id, title)
		secs, _ := w.Store.SecondsUntilWindowFrees()
		if secs < 15 {
			secs = 15
		}
		if !sleep(ctx, time.Duration(min(secs, 300))*time.Second) {
			return ctx.Err()
		}
	}
}

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
