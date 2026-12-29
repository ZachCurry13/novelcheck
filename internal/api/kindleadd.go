package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// autoAddFromDevice puts the library books on a device into someone's Nightstand
// (when they have that switched on): started ones as Reading, the rest queued
// at the end, finished ones skipped. A book they already have there, hidden
// or not, is left alone, and kids' rules still decide what a kid may see.
// It says how many were added.
func (s *Server) autoAddFromDevice(u *store.User, device string) int {
	if !s.Store.KindleAutoAdd(u.ID) || !s.Store.SettingBool(store.KeyModuleQueue) {
		return 0
	}
	progress := s.Store.ReadingProgress(u.ID)
	added := 0
	for _, id := range s.Store.DeviceBookIDs(u.ID, device) {
		if _, err := s.Store.BookByID(id, u); err != nil {
			continue
		}
		if status := nightstandStatus(progress[id]); status != "" && s.Store.EnqueueAuto(u.ID, id, status) {
			added++
		}
	}
	return added
}

// nightstandStatus is how a book that is on someone's reader goes on their Nightstand; "" when it doesn't: it was read to the end.
func nightstandStatus(p store.Progress) string {
	switch {
	case p.Percent >= store.FinishedAt:
		return ""
	case p.Percent > 0:
		return "reading"
	}
	return "queued"
}

// downloaded puts a book on the Nightstand of the person who downloads it with the plugin or an app. One that a restore brings
// back (?restore=1) isn't picked by anybody; a file that is fetched in parts counts once.
func (s *Server) downloaded(u *store.User, id int64, r *http.Request) {
	part := r.Header.Get("Range")
	if r.URL.Query().Has("restore") || part != "" && !strings.HasPrefix(part, "bytes=0-") || !s.Store.SettingBool(store.KeyModuleQueue) {
		return
	}
	if status := nightstandStatus(s.Store.ReadingProgress(u.ID)[id]); status != "" {
		s.Store.EnqueueDownload(u.ID, id, status)
	}
}

// handleKindleAutoAdd turns "add the books on my e-reader to your Nightstand" on or off.
func (s *Server) handleKindleAutoAdd(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	u := auth.UserFrom(r)
	if err := s.Store.SetKindleAutoAdd(u.ID, body.Enabled); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": body.Enabled})
}
