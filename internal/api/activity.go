package api

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
)

// Debug recording: see internal/store/activitylog.go. Everyone's browser asks whether it is on (and shows a
// banner when it is); while it is, browsers send what they did and the server notes every call it answers.

func (s *Server) activityState() map[string]any {
	until := s.Store.ActivityUntil()
	left := 0
	if until > 0 {
		left = int(time.Until(time.Unix(until, 0)).Seconds())
	}
	return map[string]any{"on": until > 0, "until": until, "seconds_left": left}
}

// handleActivityStatus: GET /api/activity/status (any signed-in person).
func (s *Server) handleActivityStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, s.activityState())
}

// handleActivityEvents: POST /api/activity/events {"events":[{"t":ms,"kind","detail"}]} from a browser.
func (s *Server) handleActivityEvents(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Events []struct {
			T      int64  `json:"t"`
			Kind   string `json:"kind"`
			Detail string `json:"detail"`
		} `json:"events"`
	}
	if !readJSON(w, r, &body, 256<<10) {
		return
	}
	if !s.Store.ActivityOn() {
		writeJSON(w, http.StatusOK, s.activityState())
		return
	}
	user := auth.UserFrom(r).Username
	for i, e := range body.Events {
		if i >= 300 {
			break
		}
		kind := e.Kind
		switch kind {
		case "page", "tap", "input", "net", "error", "shown", "shown-error":
		default:
			kind = "note"
		}
		s.Store.AddActivity(time.UnixMilli(e.T), user, "browser", kind, e.Detail)
	}
	writeJSON(w, http.StatusOK, s.activityState())
}

// noteActivity records a call the server answered, when recording is on.
func (s *Server) noteActivity(r *http.Request, status int, took time.Duration) {
	if !s.Store.ActivityOn() {
		return
	}
	p := r.URL.Path
	if strings.HasPrefix(p, "/api/activity/") || strings.HasPrefix(p, "/api/admin/activity") {
		return
	}
	if !(strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/opds") || strings.HasPrefix(p, "/dav") || strings.HasPrefix(p, "/kosync")) {
		return
	}
	s.Store.AddActivity(time.Time{}, r.Header.Get("x-auth-user"), "server", "net", fmt.Sprintf("%s %s -> %d (%d ms)", r.Method, safeAddress(r.URL), status, took.Milliseconds()))
}

// handleActivityStart: PUT /api/admin/activity {"minutes": 5|15|60|0}: on for that long, or off.
func (s *Server) handleActivityStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Minutes int `json:"minutes"`
	}
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	if _, err := s.Store.StartActivity(body.Minutes); err != nil {
		writeStoreErr(w, err)
		return
	}
	who := auth.UserFrom(r).Username
	if body.Minutes > 0 {
		s.Store.AddActivity(time.Time{}, who, "server", "note", fmt.Sprintf("recording started for %d min", min(body.Minutes, 60)))
	} else {
		s.Store.AddActivity(time.Time{}, who, "server", "note", "recording stopped")
	}
	writeJSON(w, http.StatusOK, s.activityState())
}

// activityText is the timeline as plain text, the way it is shown, copied and put in bug reports.
func (s *Server) activityText(n int) string {
	var b strings.Builder
	for _, e := range s.Store.ActivityLog(n) {
		who := e.User
		if who == "" {
			who = "-"
		}
		fmt.Fprintf(&b, "%s UTC %-10s %-7s %-5s %s\n", e.At, who, e.Source, e.Kind, e.Detail)
	}
	return b.String()
}

// handleActivityLog: GET /api/admin/activity (JSON) or ?format=text.
func (s *Server) handleActivityLog(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("format") == "text" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(s.activityText(5000)))
		return
	}
	st := s.activityState()
	st["events"] = s.Store.ActivityLog(500)
	writeJSON(w, http.StatusOK, st)
}

// handleActivityClear: DELETE /api/admin/activity.
func (s *Server) handleActivityClear(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.ClearActivity(); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.activityState())
}

// activitySection puts the latest recorded lines in the server report (and so in bug reports).
func (s *Server) activitySection(line func(string, ...any)) {
	state := "off"
	if s.Store.ActivityOn() {
		state = "ON now"
	}
	line("\n== Debug recording (the last 200 lines; %s) ==", state)
	txt := strings.TrimRight(s.activityText(200), "\n")
	if txt == "" {
		line("(nothing recorded)")
		return
	}
	line("%s", txt)
}

// safePath is a path with the secret in it taken out: an AI app's key (/mcp/<key>), a private OPDS address
// (/opds/<token>/…), a bug link (/bugs/<token>) or a wish feed (/feed/wishes/<token>).
func safePath(p string) string {
	parts, i := strings.Split(p, "/"), 2
	if strings.HasPrefix(p, "/feed/wishes/") {
		i = 3
	} else if len(parts) < 3 || parts[1] != "mcp" && parts[1] != "bugs" && parts[1] != "opds" ||
		parts[1] == "opds" && (parts[2] == "book" || strings.HasPrefix(parts[2], "search")) {
		return p
	}
	if parts[i] == "" {
		return p
	}
	parts[i] = "(token)"
	return strings.Join(parts, "/")
}

// hideSecrets keeps such a secret out of the request log: the router still sees the real path.
func hideSecrets(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p := r.URL.EscapedPath(); safePath(p) != p {
			r2 := *r // the headers stay shared: they carry the signed-in name to the recorder
			r2.RequestURI = safePath(p)
			r = &r2
		}
		next.ServeHTTP(w, r)
	})
}

// safeAddress is a request's path and query with anything secret taken out: what safePath hides, and query values whose
// name says token, code, key, password, secret or signature.
func safeAddress(u *url.URL) string {
	p := safePath(u.Path)
	if u.RawQuery == "" {
		return p
	}
	q := u.Query()
	for name := range q {
		l := strings.ToLower(name)
		for _, bad := range []string{"token", "code", "key", "pass", "secret", "sig", "auth"} {
			if strings.Contains(l, bad) {
				q.Set(name, "(hidden)")
			}
		}
	}
	return p + "?" + q.Encode()
}
