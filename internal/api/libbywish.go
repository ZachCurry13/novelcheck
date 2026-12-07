package api

import (
	"context"
	"time"

	"github.com/zachcurry13/novelcheck/internal/libby"
	"github.com/zachcurry13/novelcheck/internal/push"
)

// Library alerts for wishes: each person's open wishes are looked up at their Libby libraries with the library scan;
// one that can be borrowed right now (no wait) brings a notice, at most once every two weeks per wish. Libby's public
// search can't see or place holds, so this is "ready to borrow now", not "your hold is in".

const libbyWishBatch = 15

// libbyWishes checks someone's open wishes; check asks one library about one book.
func (s *Server) libbyWishes(ctx context.Context, userID int64, now time.Time,
	check func(ctx context.Context, key, title, author, media string) (libby.Availability, error), send func(int64, push.Message)) int {
	libs := s.Store.LibbyLibraries(userID)
	sent := 0
	for _, w := range s.Store.WishesWaiting(userID, libbyWishBatch) {
		if ctx.Err() != nil || !s.Store.WishAlertDue(w.ID, now) {
			continue
		}
		media := "ebook"
		if w.Format == "audiobook" {
			media = "audiobook"
		}
		for _, l := range libs {
			a, err := check(ctx, l.Key, w.Title, w.Author, media)
			if err != nil || !a.Available {
				continue
			}
			kind := "e-book"
			if media == "audiobook" {
				kind = "audiobook"
			}
			send(userID, push.Message{Title: "📗 " + w.Title + " is ready to borrow", Body: "As an " + kind + " at " + l.Name + " (on Libby), right now. It may be gone soon.",
				URL: "/#/wishlist", Tag: "libby-wish-" + w.Title, Kind: "answers"})
			s.Store.NoteWishAlert(w.ID, now)
			sent++
			break
		}
	}
	return sent
}
