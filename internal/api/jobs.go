package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// One line per background job, for Admin → System → Background jobs. It only reads what each job already keeps; the
// smart library is the one job that can be paused here (it is a setting), the others have their own off switches.
type jobLine struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	State    string `json:"state"` // running | waiting | idle | off
	Detail   string `json:"detail"`
	Done     int    `json:"done"`
	Of       int    `json:"of"`
	CanPause bool   `json:"can_pause,omitempty"`
}

// GET /api/admin/jobs
func (s *Server) handleJobs(w http.ResponseWriter, r *http.Request) {
	var out []jobLine
	if s.Worker != nil {
		st := s.Worker.Status()
		j := jobLine{ID: "rating", Name: "Rating books", State: "idle", Detail: "Nothing waiting", Of: st.QueueLength}
		switch {
		case st.State == "rate_limited" || st.State == "delaying":
			j.State, j.Detail = "waiting", "Waiting on the AI service: "+st.State
		case st.State != "" && st.State != "idle":
			j.State, j.Detail = "running", fmt.Sprintf("%s; %d more waiting", st.CurrentName, st.QueueLength)
		case st.QueueLength > 0:
			j.State, j.Detail = "waiting", fmt.Sprintf("%d books waiting", st.QueueLength)
		}
		if st.LastError != "" && j.State != "running" {
			j.Detail += " · last problem: " + st.LastError
		}
		out = append(out, j)
	}
	out = append(out, s.smartJob())
	if n := s.Store.PendingDeepRequests(); n > 0 {
		out = append(out, jobLine{ID: "deep-requests", Name: "Deep Scan requests", State: "waiting", Detail: fmt.Sprintf("%d waiting for an admin to approve", n)})
	}
	out = append(out, s.kindleJobs()...)
	writeJSON(w, http.StatusOK, map[string]any{"jobs": out})
}

func (s *Server) smartJob() jobLine {
	j := jobLine{ID: "smart-read", Name: "Smart library reading", State: "off", Detail: "Switched off", CanPause: true}
	if !s.Store.SettingBool(store.KeySmartRead) {
		return j
	}
	smartNow.Lock()
	title, done, of, waiting := smartNow.title, smartNow.done, smartNow.of, smartNow.waitingFor
	smartNow.Unlock()
	left := s.Store.CountToRead()
	switch {
	case title != "":
		j.State, j.Done, j.Of, j.Detail = "running", done, of, fmt.Sprintf("%s: part %d of %d; %d books left", title, done, of, left)
	case waiting != "":
		j.State, j.Detail = "waiting", fmt.Sprintf("Waiting for %s; %d books left", waiting, left)
	case left == 0:
		j.State, j.Detail = "idle", "Every book is read"
	default:
		j.State, j.Detail = "waiting", fmt.Sprintf("%d books left", left)
	}
	return j
}

// kindleJobs: one line per Kindle that has been backing up, waiting when its last backup is over 36 hours old.
func (s *Server) kindleJobs() []jobLine {
	var out []jobLine
	seen := map[string]bool{}
	for _, d := range s.Store.AllDevices() {
		last := s.lastKindleBackup(d.UserID, d.Device)
		key := fmt.Sprint(d.UserID, "|", s.Store.DeviceLinks(d.UserID)[d.Device], d.Device)
		if last == 0 || seen[key] {
			continue
		}
		seen[key] = true
		age := time.Since(time.Unix(last, 0))
		j := jobLine{ID: "kindle-" + key, Name: "Kindle backup: " + d.Device + " (" + d.User + ")", State: "idle", Detail: "Last backup " + ago(age) + " ago"}
		if age > 36*time.Hour {
			j.State, j.Detail = "waiting", j.Detail+"; it backs up when the Kindle is online and the app or KOReader is open"
		}
		out = append(out, j)
	}
	return out
}

// PUT /api/admin/jobs/smart-read {"on": bool} pauses or resumes the smart library.
func (s *Server) handleSmartReadSwitch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		On bool `json:"on"`
	}
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	v := "false"
	if body.On {
		v = "true"
	}
	if err := s.Store.SetSetting(store.KeySmartRead, v); err != nil {
		writeErr(w, http.StatusInternalServerError, "could not save")
		return
	}
	writeJSON(w, http.StatusOK, s.smartJob())
}
