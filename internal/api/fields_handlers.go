package api

import (
	"net/http"

	"github.com/zachcurry13/novelcheck/internal/auth"
)

// A person's own fields on books (private to them). GET/POST /api/me/fields, DELETE /api/me/fields/{id},
// GET /api/books/{id}/fields, PUT /api/books/{id}/fields/{fid} {"value"}.

func (s *Server) handleFields(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Store.Fields(auth.UserFrom(r).ID))
}

func (s *Server) handleAddField(w http.ResponseWriter, r *http.Request) {
	var body struct{ Name, Kind string }
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	f, err := s.Store.AddField(auth.UserFrom(r).ID, body.Name, body.Kind)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) handleDeleteField(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		return
	}
	if !s.Store.DeleteField(auth.UserFrom(r).ID, id) {
		writeErr(w, http.StatusNotFound, "no such field")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (s *Server) handleBookFields(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, s.Store.BookFields(auth.UserFrom(r).ID, id))
}

func (s *Server) handleSetBookField(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	fid, ok2 := pathID(r, "fid")
	var body struct {
		Value string `json:"value"`
	}
	if !ok || !ok2 || !readJSON(w, r, &body, 1<<10) {
		return
	}
	v, err := s.Store.SetFieldValue(auth.UserFrom(r).ID, id, fid, body.Value)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"value": v})
}
