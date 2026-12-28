package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Series on the e-readers: the next book when one is finished, and a series in the order to read it.

type nextBook struct {
	pluginBook
	Have     bool   `json:"have"`               // false: the family has no file of it to download
	Filename string `json:"filename,omitempty"` // the file, when the book is on the reader that asks
	Place    string `json:"place"`              // "#4", or "The Lost Logs #2" from a series that belongs to this one
	N        int    `json:"n"`                  // the how manieth of the list in the order to read it, and of how many
	Of       int    `json:"of"`
}

// nextInSeries is the book to read after this one: of its series, or of one that belongs with it (novellas, a sequel series).
func (s *Server) nextInSeries(u *store.User, book *store.Book, device string) *nextBook {
	if strings.TrimSpace(book.Series) == "" {
		return nil
	}
	_, list, err := s.Store.SeriesInOrder(book.Series, u)
	at := slices.IndexFunc(list, func(b store.SeriesBook) bool { return b.ID == book.ID })
	if err != nil || at < 0 {
		return nil
	}
	id := store.NextAfter(list, at)
	i := slices.IndexFunc(list, func(b store.SeriesBook) bool { return b.ID == id })
	if i < 0 {
		return nil
	}
	b := &list[i]
	device = strings.TrimSpace(device)
	next := &nextBook{Place: b.Place, N: i + 1, Of: len(list), Filename: s.Store.DeviceFile(u.ID, device, b.ID)}
	if next.pluginBook, next.Have = s.pluginBookFor(&b.Book); !next.Have {
		next.pluginBook = bareBook(&b.Book)
	}
	next.calls(s.Store.OwnTitles(u.ID, device))
	return next
}

// handlePluginSeries: GET /kosync/plugin/series/{id}?device=name: the series of a book with those that belong with it, in the
// order to read them. Each book has its place, what the person did with it, and what a search result has.
func (s *Server) handlePluginSeries(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	id, _ := pathID(r, "id")
	b, err := s.Store.BookByID(id, u)
	if err != nil || strings.TrimSpace(b.Series) == "" {
		kosyncJSON(w, http.StatusNotFound, map[string]string{"message": "that book isn't part of a series"})
		return
	}
	name, list, err := s.Store.SeriesInOrder(b.Series, u)
	if err != nil {
		kosyncJSON(w, http.StatusInternalServerError, map[string]string{"message": "could not list the series"})
		return
	}
	books := make([]store.Book, len(list))
	for i := range list {
		books[i] = list[i].Book
	}
	known := map[int64]pluginHit{}
	for _, h := range s.hitsWith(u, r.URL.Query().Get("device"), books, true) {
		known[h.ID] = h
	}
	type row struct {
		pluginHit
		Place string `json:"place"`
		Mine  string `json:"mine"` // finished, reading, queued or ""
	}
	rows := make([]row, len(list))
	for i, b := range list {
		h, ok := known[b.ID]
		if !ok { // not in the library: its page has a way to ask for it
			h = pluginHit{pluginBook: bareBook(&b.Book), NoFile: true}
		}
		rows[i] = row{h, b.Place, b.MyStatus}
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"name": name, "next": store.NextInSeries(list), "books": rows})
}
