package api

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Series: every series the family has, and one series in order with the
// numbers missing and what to read next.

func (s *Server) handleSeriesList(w http.ResponseWriter, r *http.Request) {
	list, err := s.Store.SeriesList(auth.UserFrom(r))
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleSeries returns one series (?name=): its books in order, the gaps and
// the book to read next.
func (s *Server) handleSeries(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		writeErr(w, http.StatusBadRequest, "which series?")
		return
	}
	name, books, err := s.Store.SeriesInOrder(name, auth.UserFrom(r))
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if len(books) == 0 {
		writeErr(w, http.StatusNotFound, "no books of that series here")
		return
	}
	with := []string{}
	for _, b := range books {
		if b.Side != "" && !slices.Contains(with, b.Side) {
			with = append(with, b.Side)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"name": name, "with": with, "books": books,
		"gaps": store.SeriesGaps(books), "next": store.NextInSeries(books)})
}

// handleSameAs makes this book and another one ({"other_id"}) one book, and
// returns the one kept.
func (s *Server) handleSameAs(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	var body struct {
		OtherID int64 `json:"other_id"`
	}
	if !ok || !readJSON(w, r, &body, 1<<10) {
		return
	}
	kept, err := s.Store.MergeBooks(id, body.OtherID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"kept": kept})
}

// handleSeriesFill: POST /api/series/fill?name= looks the series and those that belong with it up at Hardcover (with this
// person's token, or a family member's when they have none) and adds the books the family does not have as looked-up books in
// their place in the series, so each can be requested or found at a Libby library.
func (s *Server) handleSeriesFill(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	u := auth.UserFrom(r)
	if name == "" {
		writeErr(w, http.StatusBadRequest, "which series?")
		return
	}
	_, books, err := s.Store.SeriesInOrder(name, u)
	if err != nil || len(books) == 0 {
		writeErr(w, http.StatusNotFound, "no books of that series here")
		return
	}
	token := s.Store.HardcoverToken(u.ID)
	if token == "" {
		for _, id := range s.Store.HardcoverUsers() { // anyone's token will do for a public series list
			if token = s.Store.HardcoverToken(id); token != "" {
				break
			}
		}
	}
	if token == "" {
		writeErr(w, http.StatusBadRequest, "add a Hardcover token in Settings → Connections first: the list of a series' books comes from Hardcover")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	defer s.rcache.bump()
	c, found, added := &hardcover.Client{Token: token, URL: hardcoverURL}, 0, 0
	done := map[string]bool{}
	for _, b := range books {
		n := b.Series
		if done[strings.ToLower(n)] {
			continue
		}
		done[strings.ToLower(n)] = true
		author := s.Store.SeriesAuthor(n)
		entries, err := c.SeriesBooks(ctx, n, author)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		more, err := s.Store.AddSeriesBooks(n, author, seriesFills(entries))
		if err != nil {
			writeStoreErr(w, err)
			return
		}
		s.Store.ReleasedInSeries(n, seriesFills(entries))
		found, added = found+len(entries), added+more
	}
	writeJSON(w, http.StatusOK, map[string]int{"found": found, "added": added})
}

// seriesFills is Hardcover's list of a series in the store's form.
func seriesFills(entries []hardcover.SeriesEntry) []store.SeriesFill {
	out := make([]store.SeriesFill, len(entries))
	for i, e := range entries {
		out[i] = store.SeriesFill{Position: e.Position, Title: e.Title, Author: e.Author, CoverURL: e.CoverURL, Released: e.Released}
		if e.Released == "" && e.Year > 0 {
			out[i].Released = strconv.Itoa(e.Year)
		}
	}
	return out
}
