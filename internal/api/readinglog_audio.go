package api

import (
	"context"
	"time"

	"github.com/zachcurry13/novelcheck/internal/audiobookshelf"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// listenedBetween is the person's Audiobookshelf listening between from and to, as reading-log sittings. Only for
// someone who linked their own Audiobookshelf account: the server's key would show the admin's listening instead.
// Audiobookshelf not answering leaves the log without it.
func (s *Server) listenedBetween(ctx context.Context, u *store.User, from, to int64) []store.ReadingSession {
	if tok, _ := s.Store.ABSLink(u.ID); tok == "" {
		return nil
	}
	c, ok := s.absFor(u)
	if !ok {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	list, err := c.ListeningSessions(ctx, 100)
	if err != nil {
		return nil
	}
	return audioSessions(list, from, to, s.Store.AudioBookIDs(), func(id int64) bool { _, err := s.Store.BookByID(id, u); return err == nil })
}

// audioSessions turns Audiobookshelf's sessions into sittings: those that ended between from and to, with time
// actually listened, for audiobooks the person may see.
func audioSessions(list []audiobookshelf.Session, from, to int64, ids map[string]int64, visible func(int64) bool) []store.ReadingSession {
	var out []store.ReadingSession
	for _, a := range list {
		end, start := a.UpdatedAt/1000, a.StartedAt/1000
		if end < from || start >= to || a.Listened < 30 {
			continue
		}
		r := store.ReadingSession{Source: "audio", Title: a.Title, Authors: a.Author, Device: "Audiobookshelf",
			StartedAt: start, EndedAt: end, Seconds: int64(a.Listened)}
		if a.Duration > 0 {
			r.FromPct, r.ToPct = min(a.StartTime/a.Duration, 1), min(a.CurrentTime/a.Duration, 1)
		}
		if id, ok := ids[a.ItemID]; ok {
			if !visible(id) {
				continue
			}
			r.BookID = &id
		}
		out = append(out, r)
	}
	return out
}
