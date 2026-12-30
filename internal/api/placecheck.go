package api

import (
	"fmt"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

const placeCheckMax = 40 // files tried for one report

// writePlaceCheck tries what a reader would get that opens a book now, for every file whose place was synced in the last two
// months and for the library's own file of the same books. Where a reader wouldn't be sent to the newest place it says why: known
// here, it can be put right before someone opens the book there and is somewhere else.
func (s *Server) writePlaceCheck(b *strings.Builder) {
	tried, bad := 0, []string{}
	users, _ := s.Store.ListUsers()
	for i := range users {
		u, done := &users[i], map[string]bool{"": true}
		try := func(p store.SyncedPlace, document, reader string, xteink bool) {
			if done[document] || tried == placeCheckMax {
				return
			}
			done[document] = true
			tried++
			if _, why, _ := s.place(u, document, xteink); strings.HasPrefix(why, "its own place:") {
				bad = append(bad, fmt.Sprintf("%s · #%d %s · %s: %s", u.Username, p.BookID, p.Title, reader, why))
			}
		}
		for _, p := range s.Store.PlacesSince(u.ID, time.Now().AddDate(0, -2, 0).Unix()) {
			// The day tells an old copy from the one being read.
			try(p, p.Document, s.Store.DeviceName(u.ID, p.Device)+", last read "+time.Unix(p.At, 0).UTC().Format(time.DateTime), store.IsXteinkSync(p.Device))
			if file, _ := s.fileOf("", p.BookID); file != "" {
				try(p, s.Store.FingerprintOf(file), "a new copy on an Xteink", true)
			}
		}
	}
	fmt.Fprintf(b, "\n\n== Books being read: files that would not open at the newest place (%d of %d tried) ==\n", len(bad), tried)
	for _, l := range bad {
		fmt.Fprintln(b, l)
	}
}
