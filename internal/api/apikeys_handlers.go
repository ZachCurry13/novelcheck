package api

import (
	"net/http"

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
	}
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	if body.Diagnostics && auth.UserFrom(r).Role != "admin" {
		writeErr(w, http.StatusForbidden, "only an admin can make a key that reads the server's errors")
		return
	}
	key := auth.KeyPrefix + auth.RandomToken(32)
	k, err := s.Store.AddAPIKey(auth.UserFrom(r).ID, body.Name, auth.DigestKey(key), body.Diagnostics, body.Agent)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": k.ID, "name": k.Name, "key": key, "diagnostics": k.Diag, "agent": k.Agent})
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
