package api

import (
	"fmt"
	"net/http"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/version"
)

// handleDiagnostics returns a plain-text report for troubleshooting: version,
// settings (secrets never included), worker, recent problems and the
// remote-access log. Email addresses are partly hidden so it's safe to paste
// into a GitHub issue. With ?logs=1 (a script or a helper with a diagnostics
// key) the reports e-readers and browsers sent follow.
func (s *Server) handleDiagnostics(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder
	b.WriteString(s.diagnosticsText())
	if r.URL.Query().Get("logs") == "1" {
		s.writeDeviceLogs(&b)
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

func (s *Server) diagnosticsText() string {
	var b strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	line("NovelCheck diagnostics · %s", time.Now().UTC().Format(time.RFC3339))
	line("Version %s · %s/%s · Go %s", version.Version, runtime.GOOS, runtime.GOARCH, runtime.Version())

	line("\n== Settings ==")
	all, _ := s.Store.AllSettings()
	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := all[k]
		switch {
		case store.SecretKeys[k], secretName.MatchString(k):
			v = map[bool]string{true: "(set)", false: "(not set)"}[v != ""]
		case strings.Contains(v, "@"):
			v = maskEmail(v)
		}
		line("%s = %s", k, v)
	}
	line("AI models in order: %s", strings.Join(s.Store.LLMModels(), " → "))

	line("\n== Library ==")
	if counts, err := s.Store.StatusCounts(); err == nil {
		line("pending %d · queued %d · processing %d · analyzed %d · errors %d",
			counts["pending"], counts["queued"], counts["processing"], counts["analyzed"], counts["error"])
	}
	g := s.Store.GenreSources()
	line("genres from: Calibre %d · only Hardcover %d · Hardcover at all %d · AI %d · none %d", g["calibre"], g["hardcover"], g["readers"], g["ai"], g[""])
	ws := s.Worker.Status()
	line("worker: %s · %d waiting · last error: %s", ws.State, ws.QueueLength, orNone(ws.LastError))
	line("calibre library found: %v (%s)", s.Syncer.Available(), s.Syncer.LibraryDir())
	line("last calibre sync: %s", orNone(s.Store.Setting(store.KeyCalibreLastResult)))

	if s.SysInfo != nil {
		n := s.SysInfo.Snapshot()
		line("\n== Resources ==")
		line("cpu %.1f%% of %d cores · memory %d MB of %d MB · disk free %d GB · db %.1f MB · up %s",
			n.CPUPercent, n.CPUCores, n.MemUsed>>20, n.MemLimit>>20, n.DiskFree>>30, float64(n.DBSize)/(1<<20),
			(time.Duration(n.UptimeSeconds) * time.Second).String())
		line("in the db: %s", s.Store.LargestTables(12))
	}

	line("\n== Recent problems ==")
	items, _, _ := s.Store.Notifications(30)
	if len(items) == 0 {
		line("(none)")
	}
	for _, n := range items {
		line("[%s] %s %s: %s (x%d)", n.UpdatedAt, n.Level, n.Source, n.Message, n.Count)
	}

	errs := groupErrors(s.Store.RecentErrors(400), 40)
	line("\n== Recent server errors (newest first; the code is what the app showed as E-xxxx) ==")
	if len(errs) == 0 {
		line("(none)")
	}
	for _, e := range errs {
		user := ""
		if e.Username != "" {
			user = " user=" + e.Username
		}
		if e.Method == "background" { // from the server's own work, not a request
			line("%s %s UTC background (%s): %s%s", e.Code, e.At, e.Path, e.Detail, e.times())
			continue
		}
		line("%s %s UTC %s %s -> %d%s: %s%s", e.Code, e.At, e.Method, e.Path, e.Status, user, e.Detail, e.times())
	}

	s.slowSection(line)
	s.formatJobSection(line)
	s.tidyWaitingSection(line)
	s.calibreCompareSection(line)
	s.activitySection(line)
	s.serverChecksSection(line)

	if s.Tunnel != nil {
		st := s.Tunnel.Status()
		line("\n== Remote access (cloudflared) ==")
		line("installed %v · state %s · since %s · last problem: %s", st.Installed, st.State, orNone(st.Since), orNone(st.LastError))
		line("version %s · looked for a newer one: %s · %s", orNone(s.Tunnel.Version()), orNone(st.Checked), orNone(st.Note))
		for _, l := range st.Log {
			line("%s", l)
		}
	}
	return b.String()
}

// secretName fits the settings that hold a secret, also one nobody thought of putting in store.SecretKeys.
var secretName = regexp.MustCompile(`_(token|key|password|secret)$`)

func orNone(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(none)"
	}
	return s
}

// maskEmail turns "reader@gmail.com" into "r***@gmail.com".
func maskEmail(v string) string {
	at := strings.LastIndex(v, "@")
	if at <= 0 {
		return v
	}
	return v[:1] + "***" + v[at:]
}
