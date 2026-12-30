package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/delivery"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// handleListBooks serves the unified dashboard across every catalog.
// Query params: q, catalog, overlap_with, multi, classification, flags,
// exclude, status, age, format, spice, author, series, genre, kind, sort,
// collection, season, event, not_owned, limit, offset.
func (s *Server) handleListBooks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.BookFilter{
		Query:          q.Get("q"),
		Catalogs:       queryIDs(r, "catalog"), // one library, or several ticked ("3,7")
		OverlapWith:    queryID(r, "overlap_with"),
		MultiCatalog:   q.Get("multi") == "1",
		DeepOnly:       q.Get("deep") == "1",
		Classification: q.Get("classification"),
		Flags:          splitCSV(q.Get("flags")),
		ExcludeFlags:   splitCSV(q.Get("exclude")),
		Status:         q.Get("status"),
		Age:            q.Get("age"),
		Medium:         q.Get("medium"),
		Format:         q.Get("format"),
		Spice:          q.Get("spice"),
		Author:         q.Get("author"),
		Series:         q.Get("series"),
		Field:          int64(queryInt(r, "field")),
		FieldValue:     q.Get("field_value"),
		Genre:          q.Get("genre"),
		Narrator:       q.Get("narrator"),
		MinHours:       queryFloat(r, "min_hours"),
		MaxHours:       queryFloat(r, "max_hours"),
		Kind:           q.Get("kind"),
		Sort:           q.Get("sort"),
		Limit:          queryInt(r, "limit"),
		Offset:         queryInt(r, "offset"),
		Collection:     int64(queryInt(r, "collection")),
		Events:         queryIDs(r, "event"), // one event, or a day's lists together ("21,22,23")
		NotOwned:       q.Get("not_owned") == "1",
		Read:           q.Get("read"),
		LibbyAudio:     q.Get("libby_audio"),
	}
	if len(f.Catalogs) == 1 {
		f.CatalogID, f.Catalogs = f.Catalogs[0], nil
	}
	if len(f.Events) == 1 { // one event: its own filter and order
		f.Event, f.Events = f.Events[0], nil
	}
	s.seasonFilter(&f, q.Get("season"))
	if f.Collection > 0 {
		f.MatchThemes, f.MatchAny = s.collectionThemes(f.Collection, auth.UserFrom(r))
	}
	books, total, err := s.Store.ListBooks(f, auth.UserFrom(r))
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if len(f.MatchThemes) > 0 {
		s.addMatches(books, f.MatchThemes, f.MatchAny)
	} else {
		s.addTopThemes(books)
	}
	if books == nil {
		books = []store.Book{}
	}
	for i := range books {
		store.HideFamily(auth.UserFrom(r), &books[i]) // a friend's own book may have family copies too
	}
	writeJSON(w, http.StatusOK, map[string]any{"books": books, "total": total})
}

func (s *Server) handleGetBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	u := auth.UserFrom(r)
	b, err := s.Store.BookByID(id, u)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	copies, err := s.Store.BookCopies(id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if !u.IsAdmin() {
		for i := range copies {
			copies[i].Path = "" // don't expose server paths to restricted users
		}
	}
	if u.IsFriend() {
		copies = s.friendCopies(u, copies) // her own copies only, never the family's
	}
	_, downloadable := delivery.BestFile(copies, false)
	notes, err := s.Store.BookNotes(id, u)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	b.OldRules = store.OldRating(b)
	headsUp := s.Store.HeadsUp(u, b)
	out := map[string]any{"book": b, "heads_up": headsUp, "copies": copies, "downloadable": downloadable, "notes": notes,
		"my_delete_request": s.Store.MyDeleteRequest(id, u.ID), "my_wish": s.Store.MyWish(id, u.ID), "owned": s.Store.Owned(id),
		"has_audio": s.Store.HasFormat(id, "audio"), "has_ebook": s.Store.HasFormat(id, "ebook"),
		"my_audio_wish": s.Store.MyWishFormat(id, u.ID, "audio"), "my_ebook_wish": s.Store.MyWishFormat(id, u.ID, "ebook"),
		"my_cover_report": s.Store.MyCoverReport(id, u.ID), "editable_catalogs": s.editableCatalogs(copies, u),
		"collections": s.Store.BookCollections(id, u), "my_rating": s.Store.RatingOf(u.ID, id),
		"read": s.Store.HasRead(u.ID, id), "finished_on": s.Store.FinishedOn(u.ID, id), "last_read": s.Store.LastReadDay(u.ID, id)}
	if u.IsFriend() { // nothing about the family's copies, shelves or wishes
		out["downloadable"], out["has_audio"], out["has_ebook"], out["collections"] = false, false, false, []any{}
		out["owned"] = len(copies) > 0
	}
	if owned, _ := out["owned"].(bool); !owned && mayAddFree(u) { // public domain: the window offers to add the free copy to the library
		if s.freeKnown(b.Title, b.Author) { // from what is known at once; the window asks again by itself when it is not
			out["free"] = true
		}
	}
	if p, ok := s.Store.ReadingProgress(u.ID)[id]; ok {
		out["my_progress"] = p // from their e-reader's sync
	}
	if u.Role == store.RoleAdmin || u.Role == store.RoleEditor {
		out["calibre_web_url"] = s.Store.Setting(store.KeyCalibreWebURL) // "Open in Calibre-Web" links
		if ai, ok := s.Store.DeepAI(); ok {
			out["big_model"] = ai.Models[0] // "Re-rate with the big model"
		}
		out["box_state"] = s.Store.BoxState(id)             // a box set: "found" (split it?) or "split"
		out["ask_level"] = s.Store.LevelToAsk(u, id) != nil // at its end the web reader asks whether the level was right
	}
	writeJSON(w, http.StatusOK, out)
}

// handleDownload streams the best on-disk copy (used by KOReader / manual sync).
func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	if _, err := s.Store.BookByID(id, auth.UserFrom(r)); err != nil {
		writeStoreErr(w, err)
		return
	}
	if r.URL.Query().Get("format") == "audio" {
		s.serveAudioDownload(w, r)
		return
	}
	copies, err := s.Store.BookCopies(id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	best, ok := delivery.BestFile(copies, false)
	if !ok || !s.insideCalibre(best.Path) {
		writeErr(w, http.StatusNotFound, "no downloadable file on this server")
		return
	}
	f, err := os.Open(best.Path)
	if err != nil {
		writeErr(w, http.StatusNotFound, "file unavailable")
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		writeErr(w, http.StatusNotFound, "file unavailable")
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="`+sanitizeFilename(filepath.Base(best.Path))+`"`)
	http.ServeContent(w, r, "", st.ModTime(), f)
}

// insideCalibre guards against serving anything outside the library mount.
func (s *Server) insideCalibre(p string) bool {
	rel, err := filepath.Rel(filepath.Clean(s.Cfg.CalibreDir), filepath.Clean(p))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func sanitizeFilename(n string) string {
	return strings.Map(func(r rune) rune {
		if r == '"' || r == '\\' || r < 32 {
			return '_'
		}
		return r
	}, n)
}

func (s *Server) handleAnalyzeBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	b, err := s.Store.BookByID(id, nil)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if b.Status == "processing" {
		writeErr(w, http.StatusConflict, "analysis already in progress")
		return
	}
	s.Worker.Enqueue(true, id)
	writeJSON(w, http.StatusAccepted, map[string]any{"queued": id})
}

// handleBookFacets returns the genre, fiction/nonfiction, author and series
// choices for the library filters (only books the viewer may see).
func (s *Server) handleBookFacets(w http.ResponseWriter, r *http.Request) {
	f, err := s.Store.Facets(auth.UserFrom(r))
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

// queryIDs reads a comma-separated list of ids (at most 50).
func queryIDs(r *http.Request, key string) []int64 {
	var out []int64
	for _, p := range strings.Split(r.URL.Query().Get(key), ",") {
		if n, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64); err == nil && n > 0 && len(out) < 50 {
			out = append(out, n)
		}
	}
	return out
}
