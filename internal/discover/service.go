package discover

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zachcurry13/novelcheck/internal/safe"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Settings the service keeps for itself.
const (
	keyRatedDay   = "discover_rated_day"   // the day ratings were last queued (2006-01-02)
	keyRatedCount = "discover_rated_count" // how many that day
	keyHCFetched  = "discover_hc_fetched"  // RFC 3339 time of the last good Hardcover fetch
)

// staleAfter is how long Hardcover's last good lists stay up while it can't be read.
const staleAfter = 14 * 24 * time.Hour

// ErrBusy means a refresh is already running.
var ErrBusy = errors.New("Discover is already refreshing its lists")

// Service refreshes the lists daily and hands new books to the rating worker.
type Service struct {
	Store  *store.Store
	Client *Client
	Queue  func(ids ...int64) // the rating worker's queue

	mu      sync.Mutex
	running bool
}

func New(st *store.Store, queue func(ids ...int64)) *Service {
	return &Service{Store: st, Client: NewClient(), Queue: queue}
}

// Due reports whether the lists are more than a day old.
func (s *Service) Due(now time.Time) bool {
	last, err := time.Parse(time.RFC3339, s.Store.Setting(store.KeyDiscoverLastRefresh))
	return err != nil || now.Sub(last) >= 23*time.Hour
}

// Running reports whether a refresh is under way.
func (s *Service) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// Refresh fetches the lists, queues today's ratings and returns a summary.
func (s *Service) Refresh(ctx context.Context) (string, error) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return "", ErrBusy
	}
	s.running = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	var problems []string
	books, lists := 0, 0
	save := func(list string, entries []store.DiscoverEntry, err error) {
		if err == nil && len(entries) > 0 {
			var n int
			if n, err = s.Store.SaveDiscoverList(list, entries); n > 0 {
				books, lists = books+n, lists+1
			}
		}
		if err != nil {
			problems = append(problems, err.Error())
		}
	}
	s.fromHardcover(ctx, &books, &lists, &problems)
	trending, err := s.Client.OLTrending(ctx, olFetch) // kept as the stand-in for thin or missing rows
	save(listTrending, trending, err)
	for _, l := range []string{listTeenOL, listKidsOL} {
		entries, err := s.Client.OLSubject(ctx, strings.TrimPrefix(l, "ol:"), olFetch)
		save(l, entries, err)
	}
	classics, err := s.Client.OLSubject(ctx, "classics", olFetch)
	save(listClassics, classics, err)

	queued := s.queueRatings(time.Now())
	summary := fmt.Sprintf("%d books on %d lists; %d sent to be rated", books, lists, queued)
	if len(problems) > 0 {
		summary += ". Problems: " + strings.Join(problems, "; ")
	}
	_ = s.Store.SetSetting(store.KeyDiscoverLastRefresh, time.Now().UTC().Format(time.RFC3339))
	_ = s.Store.SetSetting(store.KeyDiscoverLastResult, summary)
	if books == 0 && len(problems) > 0 {
		return summary, errors.New(problems[0])
	}
	return summary, nil
}

// fromHardcover replaces the Hardcover rows. Without a token they are emptied; when Hardcover can't be read the
// last good ones stay for a while, then go.
func (s *Service) fromHardcover(ctx context.Context, books, lists *int, problems *[]string) {
	clearAll := func() {
		for _, l := range hardcoverLists {
			_ = s.Store.ClearDiscoverList(l)
		}
	}
	token := s.Store.RatingsToken()
	if token == "" {
		clearAll()
		s.Store.Resolve("discover")
		return
	}
	found, err := s.Client.hardcoverLists(ctx, token, time.Now())
	if err != nil {
		*problems = append(*problems, err.Error())
		s.Store.Notify("warning", "discover", "Discover couldn't read Hardcover: "+err.Error(), "#/admin")
		if last, perr := time.Parse(time.RFC3339, s.Store.Setting(keyHCFetched)); perr != nil || time.Since(last) > staleAfter {
			clearAll()
		}
		return
	}
	for _, l := range hardcoverLists {
		n, err := s.Store.SaveDiscoverList(l, found[l])
		if err != nil {
			*problems = append(*problems, err.Error())
		}
		if n > 0 {
			*books, *lists = *books+n, *lists+1
		}
	}
	_ = s.Store.SetSetting(keyHCFetched, time.Now().UTC().Format(time.RFC3339))
	s.Store.Resolve("discover")
}

// queueRatings sends up to the daily allowance of unrated listed books to
// the rating worker (best ranked first) and returns how many it sent.
func (s *Service) queueRatings(now time.Time) int {
	day := now.Format("2006-01-02")
	done := 0
	if s.Store.Setting(keyRatedDay) == day {
		done = s.Store.SettingInt(keyRatedCount)
	}
	ids, err := s.Store.QueueDiscoverRatings(s.Store.SettingInt(store.KeyDiscoverDaily) - done)
	if err != nil || len(ids) == 0 {
		return 0
	}
	_ = s.Store.SetSetting(keyRatedDay, day)
	_ = s.Store.SetSetting(keyRatedCount, strconv.Itoa(done+len(ids)))
	if s.Queue != nil {
		s.Queue(ids...)
	}
	return len(ids)
}

// Loop refreshes the lists once a day while Discover is switched on.
func (s *Service) Loop(ctx context.Context) {
	if !sleep(ctx, 2*time.Minute) { // let start-up (and a Calibre sync) settle first
		return
	}
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		// Seasonal shelves' matches, ready before anyone opens Discover.
		_ = safe.Run("seasonal shelves", func() error { s.Store.WarmSeasons(time.Now()); return nil })
		_ = safe.Run("box sets", func() error { _, err := s.Store.FindBoxSets(); return err }) // for the Admin banner
		if s.Store.SettingBool(store.KeyModuleDiscover) && s.Due(time.Now()) {
			_ = safe.Run("discover refresh", func() error {
				summary, err := s.Refresh(ctx)
				if err != nil && !errors.Is(err, ErrBusy) {
					log.Printf("discover: %v", err)
				} else if summary != "" {
					log.Printf("discover: %s", summary)
				}
				return nil
			})
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// sleep waits d, or returns false when ctx ends first.
func sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
