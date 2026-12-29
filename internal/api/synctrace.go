package api

import (
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// What the e-readers' own sync asked for, each kind of request once with how it ended, how often and when last. The Xteink's
// firmware is closed, so this shows what it really sends when its sync doesn't work. There is no sync code, fingerprint or
// value in it: for a request NovelCheck doesn't know, only the names of the fields that came with it.

const syncTraceKeep = 40

type syncTrace struct {
	mu     sync.Mutex
	seen   map[string]*syncSeen
	places []string // the last ones asked for or sent, each with its time
}

type syncSeen struct {
	last  time.Time
	times int
	note  string
}

var syncFingerprint = regexp.MustCompile(`[0-9a-fA-F]{16,}`)

// isReaderSync says whether an address is one of readerSyncRoutes.
func isReaderSync(path string) bool {
	for _, p := range []string{"/syncs/progress", "/api/v1/", "/users/auth", "/users/create"} {
		if strings.Contains(path, p) {
			return true
		}
	}
	return false
}

func (t *syncTrace) add(r *http.Request, status int, note string) {
	key := fmt.Sprintf("%s %s -> %d, signed as %q, from %q", r.Method, clipText(syncFingerprint.ReplaceAllString(r.URL.Path, "{book}"), 90), status,
		clipText(r.Header.Get("x-auth-user"), 40), clipText(r.UserAgent(), 60))
	t.mu.Lock()
	defer t.mu.Unlock()
	one := t.seen[key]
	if one == nil {
		if t.seen == nil {
			t.seen = map[string]*syncSeen{}
		}
		if len(t.seen) >= syncTraceKeep {
			delete(t.seen, t.newestFirst()[len(t.seen)-1])
		}
		one = &syncSeen{}
		t.seen[key] = one
	}
	one.last, one.note = time.Now(), note
	one.times++
	if note != "" {
		t.places = append(t.places, fmt.Sprintf("%s UTC %s %s", one.last.UTC().Format(time.DateTime), r.Method, note))
		t.places = t.places[max(0, len(t.places)-syncTraceKeep):]
	}
}

func (t *syncTrace) newestFirst() []string {
	return slices.SortedFunc(maps.Keys(t.seen), func(a, b string) int { return t.seen[b].last.Compare(t.seen[a].last) })
}

func (t *syncTrace) lines() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := t.newestFirst()
	for i, key := range out {
		one := t.seen[key]
		out[i] = fmt.Sprintf("%s UTC, %d times: %s", one.last.UTC().Format(time.DateTime), one.times, key)
		if one.note != "" {
			out[i] += ": " + one.note
		}
	}
	for _, p := range slices.Backward(t.places) {
		out = append(out, "  "+p)
	}
	return out
}

// fieldNames describes a request by the names and kinds of its fields, without their values.
func fieldNames(v any, deep int) string {
	switch v := v.(type) {
	case map[string]any:
		names := slices.Sorted(maps.Keys(v))
		names = names[:min(len(names), 40)]
		for i, n := range names {
			names[i] = clipText(n, 40)
			if deep > 0 {
				names[i] += ": " + fieldNames(v[n], deep-1)
			}
		}
		return "{" + strings.Join(names, ", ") + "}"
	case []any:
		if len(v) == 0 {
			return "an empty list"
		}
		return fmt.Sprintf("%d x %s", len(v), fieldNames(v[0], deep))
	case string:
		return "text"
	case float64:
		return "number"
	case bool:
		return "true or false"
	}
	return "nothing"
}

// writeDeviceLogs adds what the e-readers' own sync asked for and what e-readers and browsers reported, newest first. It names
// books and people, so it is only for the bug link and for a script that asks for it, never part of the report an admin copies
// or an AI reads.
func (s *Server) writeDeviceLogs(b *strings.Builder) {
	asked := s.syncSeen.lines()
	fmt.Fprintf(b, "\n\n== What the e-readers' own sync asked for since the server started (newest first, %d) ==\n", len(asked))
	for _, l := range asked {
		fmt.Fprintln(b, l)
	}
	s.writePlaceCheck(b)
	logs, _ := s.Store.RecentLogs(bugLinkLogs)
	fmt.Fprintf(b, "\n\n== Reports sent from devices and browsers (newest first, %d) ==\n", len(logs))
	for _, l := range logs {
		entry := fmt.Sprintf("\n--- #%d · %s · %s · version %s · %s UTC ---\n%s\n", l.ID, l.Device, l.Username, l.Version, l.CreatedAt, l.Body)
		if b.Len()+len(entry) > bugLinkMax {
			b.WriteString("\n(more reports are in Admin → Server → Switches, in Diagnostics and bug reports)\n")
			break
		}
		b.WriteString(entry)
	}
}
