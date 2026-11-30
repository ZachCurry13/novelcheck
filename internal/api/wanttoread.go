package api

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Want to read: the books on a person's Hardcover "Want to read" shelf, each matched against the family library: ready to
// download, or free (public domain: one tap adds it), or neither (it can be requested). Nothing is added by itself.

type wantItem struct {
	Title        string `json:"title"`
	Author       string `json:"author"`
	ID           int64  `json:"id,omitempty"` // the library book, when it is there
	InLibrary    bool   `json:"in_library"`
	Downloadable bool   `json:"downloadable"` // the library has a file the plugin and the app can send
	Free         bool   `json:"free"`         // a public-domain copy can be added
	Wished       bool   `json:"wished"`
}

const maxWant = 40

type shelfKept struct {
	at    time.Time
	books []hardcover.Book
}

var shelves sync.Map // person -> the Hardcover shelf as last read

// shelfFor is the person's Hardcover shelf: the one read in the last ten minutes, else read again (Hardcover is slow and limits how
// often it is asked, and every Check a book page asks); when Hardcover does not answer, the last one read, however old.
func (s *Server) shelfFor(ctx context.Context, u *store.User) ([]hardcover.Book, error) {
	if v, ok := shelves.Load(u.ID); ok && time.Since(v.(shelfKept).at) < 10*time.Minute {
		return v.(shelfKept).books, nil
	}
	rctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	books, err := s.hardcoverClient(u.ID).Shelves(rctx)
	if err != nil {
		if v, ok := shelves.Load(u.ID); ok {
			return v.(shelfKept).books, nil
		}
		return nil, err
	}
	shelves.Store(u.ID, shelfKept{time.Now(), books})
	return books, nil
}

// wantList reads the shelf and matches it; connected is false when the person has not connected Hardcover. It never waits for the free
// library: a book's free copy shows once that has been looked up (it is started in the background).
func (s *Server) wantList(ctx context.Context, u *store.User) (items []wantItem, connected bool, err error) {
	if s.Store.HardcoverToken(u.ID) == "" {
		return []wantItem{}, false, nil
	}
	shelf, err := s.shelfFor(ctx, u)
	if err != nil {
		return nil, true, err
	}
	items = []wantItem{}
	for _, b := range shelf {
		if b.Status != hardcover.WantToRead {
			continue
		}
		if len(items) >= maxWant {
			break
		}
		it := wantItem{Title: b.Title, Author: b.Authors}
		if id := s.Store.MatchBook(b.Title, b.Authors); id != 0 && !s.otherAuthor(id, b.Authors) {
			if bk, err := s.Store.BookByID(id, u); err == nil && s.Store.Owned(id) {
				it.ID, it.InLibrary = id, true
				_, it.Downloadable = s.pluginBookFor(bk)
			}
			it.Wished = s.Store.MyWish(id, u.ID) != nil
		}
		if !it.InLibrary && mayAddFree(u) {
			it.Free = s.freeKnown(it.Title, it.Author)
		}
		items = append(items, it)
	}
	return items, true, nil
}

// handleWantToRead: GET /api/me/want-to-read.
func (s *Server) handleWantToRead(w http.ResponseWriter, r *http.Request) {
	items, connected, err := s.wantList(r.Context(), auth.UserFrom(r))
	if err != nil {
		writeErr(w, http.StatusBadGateway, "Hardcover didn't answer: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"connected": connected, "books": items})
}

// handlePluginWant: GET /kosync/plugin/want, the same for the e-reader.
func (s *Server) handlePluginWant(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	items, connected, err := s.wantList(r.Context(), u)
	if err != nil {
		kosyncJSON(w, http.StatusBadGateway, map[string]string{"message": "Hardcover didn't answer: " + err.Error()})
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"connected": connected, "books": items})
}
