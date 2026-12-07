package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Gift lists (Discover → Gift lists): each person's books they would like as presents; the others can mark "I'll
// buy this", which the person it is for never sees.

func (s *Server) handleGifts(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	list, err := s.Store.GiftIdeas(u.ID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if list == nil {
		list = []store.GiftIdea{}
	}
	limits := map[int64]int{}
	for i := range list {
		g := &list[i]
		id := int64(0)
		if g.BookID != nil {
			id = *g.BookID
		} else {
			id = s.Store.MatchBook(g.Title, g.Author)
		}
		if id == 0 {
			continue
		}
		b, err := s.Store.BookByID(id, nil)
		if err != nil || b.SpiceLevel == nil {
			continue
		}
		g.Spice = b.SpiceLevel
		if g.ForUser == u.ID {
			continue
		}
		if _, ok := limits[g.ForUser]; !ok {
			limits[g.ForUser] = s.spiceLimit(g.ForUser)
		}
		g.Above = limits[g.ForUser] >= 0 && *b.SpiceLevel > limits[g.ForUser]
	}
	writeJSON(w, http.StatusOK, map[string]any{"gifts": list, "me": u.ID})
}

// spiceLimit is the most peppers a person chose to see (a kid's limit, or an adult's "hide above"); -1 = no limit.
func (s *Server) spiceLimit(userID int64) int {
	u, err := s.Store.UserByID(userID)
	if err != nil {
		return -1
	}
	return store.ContentPrefsOf(u).HideAbove
}

// handleGiftIdeas: GET /api/gifts/ideas?for= books from that person's wishlist that are within the spice level they
// chose and not on their gift list yet: ideas for a present.
func (s *Server) handleGiftIdeas(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	forID, err := strconv.ParseInt(r.URL.Query().Get("for"), 10, 64)
	if err != nil || forID == u.ID {
		writeErr(w, http.StatusBadRequest, "whose ideas?")
		return
	}
	to, err := s.Store.UserByID(forID)
	if err != nil || to.IsFriend() {
		writeErr(w, http.StatusNotFound, "no such family member")
		return
	}
	limit := store.ContentPrefsOf(to).HideAbove
	listed := map[string]bool{}
	gifts, _ := s.Store.GiftIdeas(u.ID)
	for _, g := range gifts {
		if g.ForUser == forID {
			listed[strings.ToLower(g.Title)] = true
		}
	}
	out := []map[string]any{}
	for _, wsh := range s.Store.WishesWaiting(forID, 50) {
		b, err := s.Store.BookByID(wsh.BookID, to) // their own rules: a kid's limits apply
		if err != nil || listed[strings.ToLower(b.Title)] {
			continue
		}
		if limit >= 0 && (b.SpiceLevel == nil || *b.SpiceLevel > limit) {
			continue // above their level, or not rated yet: not a safe present to suggest
		}
		out = append(out, map[string]any{"book_id": b.ID, "title": b.Title, "author": b.Author, "spice": b.SpiceLevel, "format": wsh.Format})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ideas": out, "limit": limit})
}

func (s *Server) handleAddGift(w http.ResponseWriter, r *http.Request) {
	var b struct {
		BookID int64  `json:"book_id"`
		Title  string `json:"title"`
		Author string `json:"author"`
		Note   string `json:"note"`
	}
	if !readJSON(w, r, &b, 4<<10) {
		return
	}
	u := auth.UserFrom(r)
	var book *int64
	if b.BookID > 0 {
		bk, err := s.Store.BookByID(b.BookID, u)
		if err != nil {
			writeErr(w, http.StatusNotFound, "no such book")
			return
		}
		book, b.Title, b.Author = &bk.ID, bk.Title, bk.Author
	}
	id, err := s.Store.AddGiftIdea(u.ID, book, b.Title, b.Author, b.Note)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) handleRemoveGift(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusNotFound, "no such gift idea")
		return
	}
	s.giftResult(w, s.Store.RemoveGiftIdea(auth.UserFrom(r).ID, id))
}

// handleBuyGift: POST marks "I'll buy this", DELETE takes it back.
func (s *Server) handleBuyGift(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusNotFound, "no such gift idea")
		return
	}
	s.giftResult(w, s.Store.SetGiftBuyer(auth.UserFrom(r).ID, id, r.Method == http.MethodPost))
}

func (s *Server) giftResult(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrGift):
		writeErr(w, http.StatusConflict, "that gift idea isn't there any more, or someone else is buying it")
	case err != nil:
		writeStoreErr(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
