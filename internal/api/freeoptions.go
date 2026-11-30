package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Options for the free-book helpers (admins, on the Free books page): the automatic free copy of wished-for books (on or off, how many
// books per half hour) and a daily limit on books taken from Project Gutenberg.
const (
	keyFreeAuto    = "free_auto_wishes" // "off" turns the automatic free copies off
	keyFreePerPass = "free_per_pass"
	keyFreeGutDay  = "free_gutenberg_daily"
	keyFreeUsed    = "free_used" // {"day": "2026-11-30", "n": {"gutenberg": 3, "<catalog id>": 1}}
)

type freeOpts struct {
	AutoWishes     bool `json:"auto_wishes"`
	PerPass        int  `json:"per_pass"`        // books added by itself per half hour
	GutenbergDaily int  `json:"gutenberg_daily"` // books a day from Project Gutenberg, 0 for no limit
}

func (s *Server) freeOptions() freeOpts {
	o := freeOpts{AutoWishes: s.Store.Setting(keyFreeAuto) != "off", PerPass: 5}
	if n, err := strconv.Atoi(strings.TrimSpace(s.Store.Setting(keyFreePerPass))); err == nil && n >= 1 && n <= 50 {
		o.PerPass = n
	}
	if n, err := strconv.Atoi(strings.TrimSpace(s.Store.Setting(keyFreeGutDay))); err == nil && n > 0 {
		o.GutenbergDaily = n
	}
	return o
}

// handleFreeOptions: GET shows them, PUT {"auto_wishes", "per_pass", "gutenberg_daily"} changes them.
func (s *Server) handleFreeOptions(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPut {
		var in freeOpts
		if !readJSON(w, r, &in, 1<<10) {
			return
		}
		auto := "on"
		if !in.AutoWishes {
			auto = "off"
		}
		if in.PerPass < 1 || in.PerPass > 50 || in.GutenbergDaily < 0 || in.GutenbergDaily > 1000 {
			writeErr(w, http.StatusBadRequest, "books per half hour is 1 to 50, and the daily limit 0 to 1000")
			return
		}
		if err := s.Store.SetSettings(map[string]string{keyFreeAuto: auto, keyFreePerPass: strconv.Itoa(in.PerPass), keyFreeGutDay: strconv.Itoa(in.GutenbergDaily)}); err != nil {
			writeStoreErr(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, s.freeOptions())
}

var usedMu sync.Mutex

type usedDay struct {
	Day string         `json:"day"`
	N   map[string]int `json:"n"`
}

func (s *Server) loadUsed() usedDay {
	var u usedDay
	_ = json.Unmarshal([]byte(s.Store.Setting(keyFreeUsed)), &u)
	if today := time.Now().Format("2006-01-02"); u.Day != today || u.N == nil {
		return usedDay{Day: today, N: map[string]int{}}
	}
	return u
}

// usedToday is how many books were taken from a source (a catalog's id, or "gutenberg") today.
func (s *Server) usedToday(id string) int {
	usedMu.Lock()
	defer usedMu.Unlock()
	return s.loadUsed().N[id]
}

func (s *Server) noteUsed(id string) {
	usedMu.Lock()
	defer usedMu.Unlock()
	u := s.loadUsed()
	u.N[id]++
	b, _ := json.Marshal(u)
	_ = s.Store.SetSetting(keyFreeUsed, string(b))
}
