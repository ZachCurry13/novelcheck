package api

import (
	"context"
	"encoding/json"
	"maps"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/version"
)

const (
	keyHealthTold   = "health_told"   // JSON: when each problem was last told (Unix), so that a restart doesn't tell it again
	keyVersionSince = "version_since" // "<version>|<time, UTC>": when the running version first started here
	errorTime       = "2006-01-02 15:04:05"
)

// HealthWatchLoop tells the admins by itself when something on the Health page stays wrong: every ten minutes it looks at
// Health, and an item that has been off for half an hour (Calibre unreachable, the AI stuck, a full disk) gets one notice
// a day, which goes away when the item is fine again. Short blips (Hardcover's rest, a restart) never notify. Kindles,
// genres and covers are left out: they are slow, long-running things the Health page already shows.
func (s *Server) HealthWatchLoop(ctx context.Context) {
	s.noteVersion(time.Now())
	firstBad := map[string]time.Time{}
	tick := time.NewTicker(10 * time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		s.watchHealthOnce(time.Now(), firstBad)
	}
}

func (s *Server) watchHealthOnce(now time.Time, firstBad map[string]time.Time) {
	off, told, tell := map[string]bool{}, map[string]int64{}, false
	_ = json.Unmarshal([]byte(s.Store.Setting(keyHealthTold)), &told)
	maps.DeleteFunc(told, func(_ string, at int64) bool { return now.Unix()-at >= 24*3600 })
	for _, it := range s.healthItems() {
		if it.Level == "ok" || it.ID == "genres" || it.ID == "covers" || strings.HasPrefix(it.ID, "kindle-") {
			continue
		}
		off[it.ID] = true
		if _, ok := firstBad[it.ID]; !ok {
			firstBad[it.ID] = now
		}
		if now.Sub(firstBad[it.ID]) >= 30*time.Minute && told[it.ID] == 0 {
			told[it.ID], tell = now.Unix(), true
			level := "warning"
			if it.Level == "bad" {
				level = "error"
			}
			s.Store.Notify(level, "health-"+it.ID, it.Title+": "+it.Detail, "#/health")
		}
	}
	if tell {
		raw, _ := json.Marshal(told)
		_ = s.Store.SetSetting(keyHealthTold, string(raw))
	}
	for id := range firstBad {
		if !off[id] {
			delete(firstBad, id)
			s.Store.Resolve("health-" + id)
		}
	}
}

// noteVersion remembers when the running version first started here (asked at every start).
func (s *Server) noteVersion(now time.Time) {
	if v, _, _ := strings.Cut(s.Store.Setting(keyVersionSince), "|"); v != version.Version {
		_ = s.Store.SetSetting(keyVersionSince, version.Version+"|"+now.UTC().Format(errorTime))
	}
}

// errorsFrom is from when on an error counts for the Health page: the last day, or since the running version first started when
// that is later, as an update may have fixed what went wrong before it. The bug report still has them all.
func (s *Server) errorsFrom(now time.Time) string {
	_, since, _ := strings.Cut(s.Store.Setting(keyVersionSince), "|")
	return max(now.UTC().Add(-24*time.Hour).Format(errorTime), since)
}
