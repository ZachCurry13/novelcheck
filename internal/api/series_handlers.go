package api

import (
	"context"
	"errors"
	"log"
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
// the book to read next (?after=id: after that one).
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
	next := store.NextInSeries(books)
	after := r.URL.Query().Get("after")
	if i := slices.IndexFunc(books, func(b store.SeriesBook) bool { return strconv.FormatInt(b.ID, 10) == after }); i >= 0 {
		next = store.NextAfter(books, i)
	}
	writeJSON(w, http.StatusOK, map[string]any{"name": name, "with": with, "books": books, "gaps": store.SeriesGaps(books), "next": next})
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
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	defer s.rcache.bump()
	c, found, added := &hardcover.Client{Token: token, URL: hardcoverURL}, 0, 0
	for _, n := range seriesNames(books) {
		author := s.Store.SeriesAuthor(n)
		entries, err := c.SeriesBooks(ctx, n, author)
		s.noteSeries(err)
		if err != nil && !errors.Is(err, hardcover.ErrLanguages) {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		fills := seriesFills(entries)
		s.Store.SettleSeries(n, author, fills)
		more, err := s.Store.AddSeriesBooks(n, author, fills)
		if err != nil {
			writeStoreErr(w, err)
			return
		}
		s.Store.ReleasedInSeries(n, fills)
		found, added = found+len(entries), added+more
	}
	writeJSON(w, http.StatusOK, map[string]int{"found": found, "added": added})
}

// seriesNames are the series a list has books of.
func seriesNames(books []store.SeriesBook) (names []string) {
	for _, b := range books {
		if !slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, b.Series) }) {
			names = append(names, b.Series)
		}
	}
	return names
}

// FillSeries completes the series someone is reading or has on a Nightstand, and those books were looked up for before, each once
// a week, as "Find the missing books" does for one: whoever opens the list sees what there is of the series, and what comes next.
// It says whether Hardcover answered.
func (s *Server) FillSeries(ctx context.Context) bool {
	token := s.Store.RatingsToken()
	if token == "" {
		return true
	}
	c, added := &hardcover.Client{Token: token, URL: hardcoverURL}, 0
	defer func() {
		if added > 0 {
			log.Printf("hardcover: %d missing books found for the series someone follows", added)
		}
	}()
	for _, name := range s.Store.FollowedSeries() {
		_, books, err := s.Store.SeriesInOrder(name, nil)
		if err != nil {
			continue
		}
		for _, n := range seriesNames(books) {
			due := "titles: " + strings.ToLower(n)
			if !s.Store.SeriesDue(due, time.Now()) {
				continue
			}
			author := s.Store.SeriesAuthor(n)
			entries, err := c.SeriesBooks(ctx, n, author)
			s.noteSeries(err)
			switch {
			case errors.Is(err, hardcover.ErrLanguages):
				s.Store.SeriesAgain(due, time.Now(), 24*time.Hour)
			case err != nil:
				s.Store.SeriesAgain(due, time.Now(), 0)
				return false
			}
			fills := seriesFills(entries)
			s.Store.SettleSeries(n, author, fills)
			more, _ := s.Store.AddSeriesBooks(n, author, store.Lacking(n, fills, books))
			s.Store.ReleasedInSeries(n, fills)
			s.rcache.bump()
			added += more
		}
	}
	return true
}

// noteSeries keeps what Hardcover last said when it didn't give a series' books, for the bug log ("" once it does).
func (s *Server) noteSeries(err error) {
	said := ""
	if err != nil {
		log.Printf("hardcover: the books of a series: %v", err)
		said = time.Now().UTC().Format(time.RFC3339) + " " + err.Error()
	}
	_ = s.Store.SetSetting("hardcover_series_error", said)
}

// seriesFills is Hardcover's list of a series in the store's form.
func seriesFills(entries []hardcover.SeriesEntry) []store.SeriesFill {
	out := make([]store.SeriesFill, len(entries))
	for i, e := range entries {
		out[i] = store.SeriesFill{Position: e.Position, Title: e.Title, Author: e.Author, CoverURL: e.CoverURL, Released: e.Released, Foreign: e.Foreign}
		if e.Released == "" && e.Year > 0 {
			out[i].Released = strconv.Itoa(e.Year)
		}
	}
	return out
}
