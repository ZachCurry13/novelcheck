package deepread

import (
	"context"
	"errors"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/safe"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// ErrNoEPUB means there's no EPUB copy of the book in the Calibre library.
var ErrNoEPUB = errors.New("Deep Scan needs an EPUB copy of this book in your Calibre library (Calibre can convert other formats to EPUB)")

// Runner reads approved Deep Scans one at a time, alongside normal rating.
type Runner struct {
	Store      *store.Store
	CalibreDir string // the read-only mount; EPUBs must be inside it
	wake       chan struct{}
	waiting    atomic.Bool             // scans wait for the Deep Scan machine
	cut        cutAt                   // where that machine last went off in the middle of a scan
	agentMu    sync.Mutex              // one AI app's question or answer at a time
	agentPend  map[int64]*agentPending // answers waiting for a second look, by scan id (lost on restart: the part is asked again)
	agentText  bookText                // the book it is reading, so that not every call unpacks the whole file again
	// OnWrongFile is asked when a file's own title does not fit the book it is filed under. It reads the file's first pages and says:
	// FileIs (it renamed the book to what the file really is, returning the new title and author), FileAgrees (the pages say it is the
	// right book, only the metadata is odd) or FileUnsure (nothing was settled: the scan stops or warns as before). Nil = FileUnsure.
	OnWrongFile func(ctx context.Context, book *store.Book) (title, author string, verdict FileVerdict)
}

// cutAt is a part of a scan and how often in a row the Deep Scan machine went off while reading it.
type cutAt struct {
	scan        int64
	part, times int
}

// FileVerdict is OnWrongFile's answer.
type FileVerdict int

const (
	FileUnsure FileVerdict = iota
	FileIs
	FileAgrees
)

func New(st *store.Store, calibreDir string) *Runner {
	return &Runner{Store: st, CalibreDir: calibreDir, wake: make(chan struct{}, 1), agentPend: map[int64]*agentPending{}}
}

// Wake starts the next scan now instead of at the next check.
func (r *Runner) Wake() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// Run works through the queue until ctx ends. Every couple of minutes it
// also adds new Nightstand books of the users chosen for automatic scans.
func (r *Runner) Run(ctx context.Context) {
	r.Store.ResumeDeepReads()
	for ctx.Err() == nil { // on shutdown a scan stops mid-way and resumes after the restart
		r.Store.DropAgentScans(0, store.AgentScanKept)
		_ = safe.Run("queueing automatic Deep Scans", func() error { r.autoQueue(); return nil })
		r.waiting.Store(false)
		if d, ok := r.Store.NextDeepRead(); ok && r.machineAway() {
			r.waiting.Store(true) // scans wait for the Deep Scan machine to be switched on
		} else if ok {
			err := safe.Run("Deep Scan of "+d.Title, func() error { return r.scan(ctx, d) })
			if errors.Is(err, errMachineAway) {
				_ = r.Store.RequeueDeepRead(d.ID)
				continue
			}
			if err != nil {
				log.Printf("deep scan %d: %v", d.ID, err)
				_ = r.Store.FinishDeepRead(d.ID, "error", "", err.Error(), nil)
			}
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-r.wake:
		case <-time.After(2 * time.Minute):
		}
	}
}

// EPUBFor finds the book's EPUB inside the Calibre library.
func (r *Runner) EPUBFor(bookID int64) (string, bool) {
	copies, err := r.Store.OwnCopies(bookID) // not a box set's file: that's the whole box
	if err != nil {
		return "", false
	}
	for _, c := range copies {
		if c.Source != "calibre" || !strings.EqualFold(c.Format, "epub") || !inside(r.CalibreDir, c.Path) {
			continue
		}
		if st, err := os.Stat(c.Path); err == nil && st.Mode().IsRegular() {
			return c.Path, true
		}
	}
	return "", false
}

func inside(dir, p string) bool {
	rel, err := filepath.Rel(filepath.Clean(dir), filepath.Clean(p))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// partSize picks words per part for the AI that will do the reading.
func (r *Runner) partSize() int {
	if ais := r.aiChain(); len(ais) > 0 && ais[0].Provider != "anthropic" && llm.IsLocal(ais[0].BaseURL) {
		flags, _ := r.Store.CustomFlags()
		return WordsToFit(r.Store.SettingInt(store.KeyLocalContext), len(llm.DeepPartSystem(flags)))
	}
	return CloudWordsPerPart
}

// Prepare reads the book and returns its parts and what they should cost.
func (r *Runner) Prepare(bookID int64) ([]Part, Estimate, error) {
	path, ok := r.EPUBFor(bookID)
	if !ok {
		return nil, Estimate{}, ErrNoEPUB
	}
	sections, err := readBody(path)
	if err != nil {
		return nil, Estimate{}, err
	}
	parts := Split(sections, r.partSize())
	return parts, EstimateParts(parts), nil
}

// Queue adds approved Deep Scans for these books (skipping ones without an
// EPUB or already open) and returns how many were added plus their estimate.
func (r *Runner) Queue(bookIDs []int64, source, by string) (int, Estimate) {
	var total Estimate
	n := 0
	for _, id := range bookIDs {
		_, e, err := r.Prepare(id)
		if err != nil {
			continue
		}
		if _, err := r.Store.RequestDeepRead(id, source, by, "", true, e.Words, e.Parts, e.Tokens); err != nil {
			continue
		}
		total = add(total, e)
		n++
	}
	if n > 0 {
		r.Wake()
	}
	return n, total
}

// NextInQueues picks up to n Nightstand books that can be scanned (have an
// EPUB, never scanned), in reading-list order, with their total estimate.
func (r *Runner) NextInQueues(n int) ([]int64, Estimate, error) {
	ids, err := r.Store.DeepCandidates(nil, n*4) // some may lack an EPUB
	if err != nil {
		return nil, Estimate{}, err
	}
	var picked []int64
	var total Estimate
	for _, id := range ids {
		if len(picked) == n {
			break
		}
		if _, e, err := r.Prepare(id); err == nil {
			picked = append(picked, id)
			total = add(total, e)
		}
	}
	return picked, total, nil
}

// autoQueue scans new Nightstand books of the users chosen in Admin.
func (r *Runner) autoQueue() {
	users := DeepUsers(r.Store.Setting(store.KeyDeepUsers))
	if len(users) == 0 {
		return
	}
	ids, err := r.Store.DeepCandidates(users, 10)
	if err != nil || len(ids) == 0 {
		return
	}
	r.Queue(ids, "auto", "automatic")
}

// DeepUsers reads the "deep_scan_users" setting (up to 3 user ids).
func DeepUsers(setting string) []int64 {
	ids := []int64{} // [] in JSON, never null
	for _, f := range strings.Split(setting, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(f), 10, 64); err == nil && id > 0 && len(ids) < store.MaxDeepUsers {
			ids = append(ids, id)
		}
	}
	return ids
}

func add(a, b Estimate) Estimate {
	return Estimate{Words: a.Words + b.Words, Parts: a.Parts + b.Parts, Tokens: a.Tokens + b.Tokens, Output: a.Output + b.Output}
}

// errMachineAway stops a scan when the Deep Scan machine stops answering; the
// scan goes back in line.
var errMachineAway = errors.New("the Deep Scan machine isn't answering")

// Waiting reports whether scans are waiting for the Deep Scan machine.
func (r *Runner) Waiting() bool { return r.waiting.Load() }

// machineAway reports whether a separate Deep Scan machine is set up but
// can't be reached (switched off or asleep).
func (r *Runner) machineAway() bool {
	ai, ok := r.Store.DeepAI()
	if !ok || ai.Provider == "anthropic" {
		return false
	}
	u, err := url.Parse(llm.NormalizeBaseURL(ai.BaseURL))
	if err != nil || u.Host == "" {
		return false
	}
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(u.Hostname(), port), 3*time.Second)
	if err != nil {
		return true
	}
	_ = conn.Close()
	return false
}

// MachineAway reports whether the separate Deep Scan machine is off.
func (r *Runner) MachineAway() bool { return r.machineAway() }

// Reader is the AI and model that read Deep Scans.
func (r *Runner) Reader() (store.AIConfig, string) {
	ais := r.aiChain()
	if len(ais) == 0 || len(ais[0].Models) == 0 {
		return store.AIConfig{}, ""
	}
	return ais[0], ais[0].Models[0]
}
