package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/discover"
	"github.com/zachcurry13/novelcheck/internal/safe"
	"github.com/zachcurry13/novelcheck/internal/seasons"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// handleDiscover returns the Discover rows the viewer may see: the outside
// lists (with their content rules; kids never see unrated books) and the
// family's own new and favorite books.
func (s *Server) handleDiscover(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	items, err := s.Store.DiscoverItems(u)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	var newIn, family []store.DiscoverBook
	if !u.IsFriend() { // the family's own books are not a friend's to see
		newIn, _ = s.Store.NewInLibraries(u, 20)
		family, _ = s.Store.FamilyFavorites(u, 20)
	}
	// A friend sees every listed book: none of them is left out as "the family has it".
	rows, owned := discover.Compose(items, newIn, family, u, u.IsFriend() || r.URL.Query().Get("owned") == "1")
	if u.IsFriend() {
		owned = 0
	} else {
		rows = append(s.seasonRows(u), rows...)
	}
	if rows == nil { // the page needs a list, also when nothing suits the person
		rows = []discover.Row{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"rows":       rows,
		"owned":      owned, // listed books the family has, left out unless ?owned=1
		"hardcover":  discover.FromHardcover(rows),
		"has_token":  s.Store.RatingsToken() != "",
		"updated":    s.Store.Setting(store.KeyDiscoverLastRefresh),
		"refreshing": s.Discover != nil && s.Discover.Running(),
	})
}

// seasonRows puts the family's books for the current seasons (at most two
// shelves) at the top of Discover.
func (s *Server) seasonRows(u *store.User) []discover.Row {
	var rows []discover.Row
	for _, se := range seasons.Current(time.Now()) {
		if len(rows) == 2 {
			break
		}
		f := store.BookFilter{Limit: 20, Sort: "recent"}
		s.seasonFilter(&f, se.Key)
		books, _, err := s.Store.ListBooks(f, u)
		if err != nil || len(books) == 0 {
			continue
		}
		row := discover.Row{Key: "season_" + se.Key, Icon: se.Icon, Title: se.Name + " from your libraries"}
		for _, b := range books {
			row.Books = append(row.Books, store.DiscoverBook{Book: b, List: "season", Owned: true, Queued: b.InQueue})
		}
		rows = append(rows, row)
	}
	return rows
}

// handleDiscoverStatus is the admin view: last refresh and how far rating got.
func (s *Server) handleDiscoverStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"updated":    s.Store.Setting(store.KeyDiscoverLastRefresh),
		"result":     s.Store.Setting(store.KeyDiscoverLastResult),
		"has_token":  s.Store.RatingsToken() != "",
		"daily":      s.Store.SettingInt(store.KeyDiscoverDaily),
		"counts":     s.Store.DiscoverCounts(),
		"refreshing": s.Discover != nil && s.Discover.Running(),
	})
}

// handleDiscoverRefresh fetches the lists now, in the background.
func (s *Server) handleDiscoverRefresh(w http.ResponseWriter, r *http.Request) {
	if s.Discover == nil {
		writeErr(w, http.StatusServiceUnavailable, "Discover isn't running")
		return
	}
	if s.Discover.Running() {
		writeErr(w, http.StatusConflict, discover.ErrBusy.Error())
		return
	}
	go func() {
		_ = safe.Run("discover refresh", func() error {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()
			if _, err := s.Discover.Refresh(ctx); err != nil && !errors.Is(err, discover.ErrBusy) {
				log.Printf("discover refresh: %v", err)
			}
			return nil
		})
	}()
	writeJSON(w, http.StatusAccepted, map[string]bool{"started": true})
}
