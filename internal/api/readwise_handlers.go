package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/readwise"
)

// Readwise: GET/PUT /api/me/readwise (status; connect with {"token"} or "" to disconnect), POST /api/me/readwise/send.
// New highlights from an e-reader go by themselves once a token is set.

func (s *Server) readwiseStatus(userID int64) map[string]any {
	return map[string]any{"connected": s.Store.ReadwiseToken(userID) != "", "waiting": s.Store.CountUnsentReadwise(userID)}
}

func (s *Server) handleReadwise(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.readwiseStatus(auth.UserFrom(r).ID))
}

func (s *Server) handleReadwiseConnect(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
	}
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	u := auth.UserFrom(r)
	tok := strings.TrimSpace(body.Token)
	if tok != "" {
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		if err := readwise.Check(ctx, tok); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if err := s.Store.SetReadwiseToken(u.ID, tok); err != nil {
		writeErr(w, http.StatusInternalServerError, "could not save")
		return
	}
	writeJSON(w, http.StatusOK, s.readwiseStatus(u.ID))
}

func (s *Server) handleReadwiseSend(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	if err := s.pushReadwise(r.Context(), u.ID); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.readwiseStatus(u.ID))
}

// pushReadwise sends up to 500 waiting highlights; what goes through is marked sent, the rest waits for next time.
func (s *Server) pushReadwise(ctx context.Context, userID int64) error {
	tok := s.Store.ReadwiseToken(userID)
	if tok == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	list := s.Store.UnsentReadwise(userID, 500)
	items := make([]readwise.Item, len(list))
	for i, u := range list {
		items[i] = u.Item
	}
	n, err := readwise.Send(ctx, tok, items)
	s.Store.MarkReadwiseSent(userID, list[:n])
	return err
}
