package api

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/delivery"
	"github.com/zachcurry13/novelcheck/internal/genres"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The KOReader plugin's library search: look a book up by any words, see what
// it is (rating, summary), download it to the e-reader and/or put it on the
// Nightstand. Kids' rules apply exactly as everywhere else.

const pluginHitLimit = 30

type pluginHit struct {
	pluginBook
	NoFile bool   `json:"no_file,omitempty"` // in the library but with nothing to download here (an audiobook, a paper copy): search still lists it
	Queue  string `json:"queue,omitempty"`   // the status on the Nightstand, when it is there
}

// pluginBookFor describes a library book for the plugin; false when there is
// nothing to download (no file NovelCheck can send).
func (s *Server) pluginBookFor(b *store.Book) (pluginBook, bool) {
	copies, _ := s.Store.BookCopies(b.ID)
	best, ok := delivery.BestFile(copies, false)
	if !ok || !s.insideCalibre(best.Path) {
		return pluginBook{}, false
	}
	format := strings.ToLower(best.Format)
	var size int64
	if st, err := os.Stat(best.Path); err == nil {
		size = st.Size()
	}
	pb := bareBook(b)
	pb.Format, pb.Size, pb.URL = format, size, "/kosync/plugin/book/"+strconv.FormatInt(b.ID, 10)+"/"+fileName(b.Title, format)
	for _, k := range genres.Split(b.Genres) {
		if l := genres.Label(k); l != "" && len(pb.Genres) < 3 {
			pb.Genres = append(pb.Genres, l)
		}
	}
	return pb, true
}

// bareBook is what e-readers show of a book without a file to download.
func bareBook(b *store.Book) pluginBook {
	pb := pluginBook{ID: b.ID, Title: b.Title, Short: b.ShortTitle(), Author: b.Author, Level: b.SpiceLevel, Stars: b.HCRating, Series: b.Series}
	if b.Series != "" && b.SeriesIndex > 0 {
		pb.Series += " #" + strconv.FormatFloat(b.SeriesIndex, 'f', -1, 64)
	}
	return pb
}

// on says whether the reader that asks has the book and as which file (here: store.OnDevice), and what it calls it when that is
// another title (own: store.OwnTitles).
func (pb *pluginBook) on(own map[int64]store.DeviceName, here map[int64]string) {
	if n, ok := own[pb.ID]; ok {
		pb.Own = &n
	}
	pb.Filename, pb.OnDevice = here[pb.ID]
}

// hits turns books into search results marked with what the person has already.
func (s *Server) hits(u *store.User, device string, books []store.Book) []pluginHit {
	return s.hitsWith(u, device, books, false)
}

// hitsWith is hits; withNoFile also keeps books of the library that have no file to download (search shows them, with their page).
func (s *Server) hitsWith(u *store.User, device string, books []store.Book, withNoFile bool) []pluginHit {
	queued, own, here := map[int64]string{}, s.Store.OwnTitles(u.ID, device), s.Store.OnDevice(u.ID, device)
	if items, err := s.Store.ListQueue(u.ID, false); err == nil {
		for _, it := range items {
			queued[it.BookID] = it.Status
		}
	}
	out := []pluginHit{}
	for i := range books {
		pb, ok := s.pluginBookFor(&books[i])
		if !ok {
			if !withNoFile || !s.Store.Owned(books[i].ID) {
				continue
			}
			pb = bareBook(&books[i])
		}
		pb.Status = queued[books[i].ID]
		pb.on(own, here)
		out = append(out, pluginHit{pluginBook: pb, NoFile: !ok, Queue: queued[books[i].ID]})
	}
	return out
}

// handlePluginSearch: GET /kosync/plugin/search?q=words&device=name.
func (s *Server) handlePluginSearch(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) < 2 {
		kosyncJSON(w, http.StatusOK, map[string]any{"books": []pluginHit{}})
		return
	}
	books, _, err := s.Store.ListBooks(store.BookFilter{Query: q, Limit: pluginHitLimit * 2, Sort: "title"}, u)
	if err != nil {
		kosyncJSON(w, http.StatusInternalServerError, map[string]string{"message": "search failed"})
		return
	}
	res := s.hitsWith(u, r.URL.Query().Get("device"), books, true)
	if len(res) > pluginHitLimit {
		res = res[:pluginHitLimit]
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"books": res})
}

// handlePluginNew: GET /kosync/plugin/new: the newest books in the library.
func (s *Server) handlePluginNew(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	books, _, err := s.Store.ListBooks(store.BookFilter{Limit: pluginHitLimit * 2, Sort: "recent"}, u)
	if err != nil {
		kosyncJSON(w, http.StatusInternalServerError, map[string]string{"message": "could not list books"})
		return
	}
	res := s.hits(u, r.URL.Query().Get("device"), books)
	if len(res) > pluginHitLimit {
		res = res[:pluginHitLimit]
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"books": res})
}

// handlePluginInfo: GET /kosync/plugin/info/{id}: what a book is about, for the details screen.
func (s *Server) handlePluginInfo(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	id, ok := pathID(r, "id")
	if !ok {
		http.NotFound(w, r)
		return
	}
	b, err := s.Store.BookByID(id, u)
	if err != nil {
		if out, ok := s.blockedInfo(u, id); ok {
			kosyncJSON(w, http.StatusOK, out)
			return
		}
		http.NotFound(w, r)
		return
	}
	summary := strings.TrimSpace(b.Blurb)
	if r := []rune(summary); len(r) > 600 {
		summary = string(r[:600]) + "…"
	}
	out := map[string]any{"id": b.ID, "title": b.Title, "author": b.Author, "series": b.Series, "series_index": b.SeriesIndex,
		"level": b.SpiceLevel, "reason": b.SpiceReason, "verdict": b.SummaryVerdict, "summary": summary}
	if pb, ok := s.pluginBookFor(b); ok {
		out["format"], out["size"], out["url"] = pb.Format, pb.Size, pb.URL
	}
	s.moreInfo(u, b, out)
	device := strings.TrimSpace(r.URL.Query().Get("device"))
	out["status"], out["can_look_up"] = b.Status, mayLookUp(u)
	if file, ok := s.Store.OnDevice(u.ID, device)[b.ID]; ok {
		out["on_device"], out["filename"] = true, file
	}
	if t := s.placeThere(s.Store.ProgressFor(u.ID, device), b.ID); t != nil {
		out["there"] = t
	}
	s.requestInfo(u, b, out)
	if _, has := out["url"]; !has && !s.Store.Owned(b.ID) && mayAddFree(u) {
		if s.freeKnown(b.Title, b.Author) {
			out["free"] = true // public domain: the plugin offers to add it to the library
		}
	}
	if items, err := s.Store.ListQueue(u.ID, false); err == nil {
		for _, it := range items {
			if it.BookID == b.ID {
				out["queue"] = it.Status
			}
		}
	}
	kosyncJSON(w, http.StatusOK, out)
}

// handlePluginNightstandRemove: POST /kosync/plugin/nightstand/remove {"book_id": 12} takes a book off the Nightstand (hidden, so the e-reader does not add it back).
func (s *Server) handlePluginNightstandRemove(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		BookID int64 `json:"book_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body); err != nil || body.BookID <= 0 {
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "which book?"})
		return
	}
	if !s.Store.HideQueuedBook(u.ID, body.BookID) {
		kosyncJSON(w, http.StatusNotFound, map[string]string{"message": "that book isn't on your Nightstand"})
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]string{"queue": "removed"})
}

// handlePluginNightstand: POST /kosync/plugin/nightstand {"book_id"} adds a book to the Nightstand.
func (s *Server) handlePluginNightstand(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		BookID int64 `json:"book_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body); err != nil || body.BookID <= 0 {
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "which book?"})
		return
	}
	if _, err := s.Store.BookByID(body.BookID, u); err != nil { // kids' rules still apply
		kosyncJSON(w, http.StatusNotFound, map[string]string{"message": "no such book"})
		return
	}
	if !s.Store.SettingBool(store.KeyModuleQueue) {
		kosyncJSON(w, http.StatusForbidden, map[string]string{"message": "the Nightstand is turned off"})
		return
	}
	if err := s.Store.Enqueue(u.ID, body.BookID); err != nil {
		kosyncJSON(w, http.StatusInternalServerError, map[string]string{"message": "could not add it"})
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]string{"queue": "queued"})
}
