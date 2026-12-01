package api

import (
	"net/http"

	"github.com/zachcurry13/novelcheck/internal/auth"
)

// handleNoticePrefs: GET and PUT /api/me/notices {"new_books": true, "reading": false, ...}: which phone notices this person
// gets. The kinds are store.NoticeKinds; "events" and "problems" are the parents' 🔔 notices (only admins and editors ever
// get them, and only they see those two switches).
func (s *Server) handleNoticePrefs(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	if r.Method == http.MethodPut {
		var in map[string]bool
		if !readJSON(w, r, &in, 1<<10) {
			return
		}
		if err := s.Store.SetNoticeSwitches(u.ID, in); err != nil {
			writeStoreErr(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, s.Store.NoticeSwitches(u.ID))
}
