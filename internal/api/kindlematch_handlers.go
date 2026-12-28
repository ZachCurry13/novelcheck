package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Matching the books on a person's e-readers to the library: the ones that
// found no match (or only a looked-up one) can be matched by hand, or marked
// "not a book" (a thumbnail, KOReader's own guide).

// handleKindleBooks lists the books on the person's e-readers that are not
// matched to the library yet.
func (s *Server) handleKindleBooks(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	s.Store.RematchUnmatched(u.ID)
	s.resolveUnmatched(u.ID)
	items := s.Store.KindleAttention(u.ID)
	type row struct {
		store.Attention
		MatchTitle  string `json:"match_title,omitempty"`
		MatchAuthor string `json:"match_author,omitempty"`
	}
	out := make([]row, 0, len(items))
	for _, a := range items {
		x := row{Attention: a}
		if a.BookID != nil { // looked up in Open Library, not in the library
			if b, err := s.Store.BookByID(*a.BookID, u); err == nil {
				x.MatchTitle, x.MatchAuthor = b.Title, b.Author
			}
		}
		out = append(out, x)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// handleKindleMatch records the person's choice for a book on their e-reader:
// it is this library book ({"book_id": 12}), it is not a book
// ({"ignored": true}), or forget the choice (neither).
func (s *Server) handleKindleMatch(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	var body struct {
		store.MatchRef
		BookID  int64 `json:"book_id"`
		Ignored bool  `json:"ignored"`
		Add     bool  `json:"add"`   // "Add to NovelCheck": make a book from this entry
		Wrong   int64 `json:"wrong"` // "Wrong book?": it isn't this library book (kept unmatched until a new choice)
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	if body.Kind != "device" && body.Kind != "koreader" {
		writeErr(w, http.StatusBadRequest, "kind must be device or koreader")
		return
	}
	if body.Kind == "device" && strings.TrimSpace(body.Filename) == "" || body.Kind == "koreader" && strings.TrimSpace(body.Title) == "" {
		writeErr(w, http.StatusBadRequest, "which book?")
		return
	}
	if body.Wrong > 0 && body.Kind == "device" {
		if err := s.Store.UnlinkDevice(u.ID, body.MatchRef, body.Wrong); err != nil {
			writeStoreErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	if body.Add && body.BookID == 0 && !body.Ignored {
		id, err := s.Store.AddDeviceBook(u.ID, body.MatchRef)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		body.BookID = id
	}
	if body.BookID > 0 {
		if _, err := s.Store.BookByID(body.BookID, u); err != nil { // kids' rules still apply
			writeErr(w, http.StatusNotFound, "no such book")
			return
		}
		body.Ignored = false
	}
	if err := s.Store.ApplyMatch(u.ID, body.MatchRef, body.BookID, body.Ignored); err != nil {
		writeStoreErr(w, err)
		return
	}
	added := 0
	if body.BookID > 0 && body.Kind == "device" {
		added = s.autoAddFromDevice(u, body.Device) // the matched book joins Nightstand like the others
	}
	writeJSON(w, http.StatusOK, map[string]int{"added": added})
}

// handlePluginMatch: POST /kosync/plugin/match {"device", "filename", "md5", "title", "author", "was", "book_id"}, "Wrong book?" on an
// Xteink itself: its book is the library book book_id, or (0) only not the one it was taken for (was).
func (s *Server) handlePluginMatch(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		pluginFile
		Device string `json:"device"`
		Was    int64  `json:"was"`
		BookID int64  `json:"book_id"`
	}
	if !readJSON(w, r, &body, 4<<10) {
		return
	}
	if strings.TrimSpace(body.Filename) == "" || body.BookID <= 0 && body.Was <= 0 {
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "which book?"})
		return
	}
	if body.BookID > 0 {
		if _, err := s.Store.BookByID(body.BookID, u); err != nil { // kids' rules still apply
			kosyncJSON(w, http.StatusNotFound, map[string]string{"message": "that book isn't in your library"})
			return
		}
	}
	b, err := body.device(), error(nil)
	ref := store.MatchRef{Kind: "device", Device: strings.TrimSpace(body.Device), Filename: b.Filename, Title: b.Title, Authors: b.Author, MD5: b.MD5}
	if body.Was > 0 && body.Was != body.BookID {
		if err = s.Store.UnlinkDevice(u.ID, ref, body.Was); err == nil {
			err = s.Store.MoveReaderBook(u.ID, ref.Device, body.Was, body.BookID)
		}
	}
	if err == nil && body.BookID > 0 {
		if err = s.Store.ApplyMatch(u.ID, ref, body.BookID, false); err == nil {
			s.autoAddFromDevice(u, ref.Device)
		}
	}
	if err != nil {
		setDetail(w, err)
		kosyncJSON(w, http.StatusInternalServerError, map[string]string{"message": "could not save"})
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handlePluginNames tells the plugin the proper title and author of the
// device's books that are in the library, so it can tidy the names KOReader shows.
func (s *Server) handlePluginNames(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	names := s.Store.DeviceNames(u.ID, strings.TrimSpace(r.URL.Query().Get("device")))
	kosyncJSON(w, http.StatusOK, map[string]any{"names": names})
}
