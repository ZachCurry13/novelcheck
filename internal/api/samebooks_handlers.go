package api

import (
	"errors"
	"net/http"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Same book, listed twice (Library → Find duplicates): the entries that look
// like one book, to merge or to say are different.

func (s *Server) handleSamePairs(w http.ResponseWriter, r *http.Request) {
	pairs, err := s.Store.SamePairs()
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pairs": pairs})
}

// handleSameAction: POST /api/admin/same-books/{merge|not} {"a", "b"}. A merge answers the id of the book that is left.
func (s *Server) handleSameAction(merge bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			A    int64 `json:"a"`
			B    int64 `json:"b"`
			Keep int64 `json:"keep"` // a or b: the one whose title and details the joined book shows (optional)
		}
		if !readJSON(w, r, &body, 1<<10) {
			return
		}
		if body.A <= 0 || body.B <= 0 || body.A == body.B {
			writeErr(w, http.StatusBadRequest, "pick two different books")
			return
		}
		var err error
		var left int64
		if merge {
			left, err = s.Store.MergeKeeping(body.A, body.B, body.Keep)
		} else {
			err = s.Store.IgnoreSame(body.A, body.B)
		}
		if errors.Is(err, store.ErrNotFound) { // one of them was already joined or removed since the list was drawn
			writeErr(w, http.StatusNotFound, "That pair is out of date: one of the books was already joined or removed. The list is being refreshed.")
			return
		}
		if err != nil {
			writeStoreErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": left})
	}
}
