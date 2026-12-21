package api

import (
	"net/http"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
)

// Read-only keys for a person's own scripts: GET/POST /api/me/keys, DELETE /api/me/keys/{id}. The key is in the
// answer to POST only; after that only its name and dates can be seen.

func (s *Server) handleKeys(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Store.APIKeys(auth.UserFrom(r).ID))
}

func (s *Server) handleAddKey(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string
		Diagnostics bool
		Agent       bool
		Days        int // how long the key works; 0 = never
	}
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	if body.Diagnostics && auth.UserFrom(r).Role != "admin" {
		writeErr(w, http.StatusForbidden, "only an admin can make a key that reads the server's errors")
		return
	}
	if body.Agent && !auth.UserFrom(r).CanManage() {
		writeErr(w, http.StatusForbidden, "only an admin or an editor can make a key for an AI app")
		return
	}
	if body.Days < 0 || body.Days > 3650 {
		writeErr(w, http.StatusBadRequest, "days must be 0 (never) to 3650")
		return
	}
	var expires int64
	if body.Days > 0 {
		expires = time.Now().AddDate(0, 0, body.Days).Unix()
	}
	key := auth.KeyPrefix + auth.RandomToken(32)
	k, err := s.Store.AddAPIKey(auth.UserFrom(r).ID, body.Name, auth.DigestKey(key), body.Diagnostics, body.Agent, expires)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": k.ID, "name": k.Name, "key": key, "diagnostics": k.Diag, "agent": k.Agent, "expires_at": k.Expires})
}

func (s *Server) handleDeleteKey(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		return
	}
	if !s.Store.DeleteAPIKey(auth.UserFrom(r).ID, id) {
		writeErr(w, http.StatusNotFound, "no such key")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}
