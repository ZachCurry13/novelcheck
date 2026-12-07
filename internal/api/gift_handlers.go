package api

import (
	"errors"
	"net/http"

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
	writeJSON(w, http.StatusOK, map[string]any{"gifts": list, "me": u.ID})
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
