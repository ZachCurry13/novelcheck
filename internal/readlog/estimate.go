// Package readlog works out estimated sittings for the reading log from synced places, for readers that send only
// where you are (an Xteink, the Kindle app), never how long you read.
package readlog

import (
	"math"

	"github.com/zachcurry13/novelcheck/internal/store"
)

const (
	joinGap   = 20 * 60 // places synced this close together, same book and device, are one sitting
	nearSit   = 20 * 60 // a place this close to a measured sitting of the same book is that sitting, not another
	minMove   = 0.002   // smaller moves are not reading
	maxJump   = 0.30    // a bigger move is a jump (skipping ahead), so no time is guessed for it
	minuteCap = 1.0     // the guess never says more time than passed between the two places
)

// Estimate turns synced places into estimated sittings that ended between from and to. pace gives seconds per
// percent of a book from measured reading (0 = unknown: the time is left out), pages a book's page count (0 = unknown).
// Places near a measured sitting of the same book are left out, so nothing is counted twice.
func Estimate(marks []store.ReadingMark, measured []store.ReadingSession, from, to int64,
	pace func(bookID int64) float64, pages func(bookID int64) int) []store.ReadingSession {
	type open struct {
		s       store.ReadingSession
		startAt int64 // when the place it started from was synced
	}
	last := map[int64]store.ReadingMark{} // the newest place per book, any device
	cur := map[int64]*open{}
	var out []store.ReadingSession
	flush := func(o *open) {
		if o == nil || o.s.EndedAt < from || o.s.ToPct-o.s.FromPct < minMove {
			return
		}
		move := o.s.ToPct - o.s.FromPct
		if p := pace(*o.s.BookID); p > 0 && move <= maxJump {
			secs := move * 100 * p
			secs = math.Min(secs, minuteCap*float64(o.s.EndedAt-o.startAt))
			o.s.Seconds = int64(secs)
		}
		o.s.StartedAt = o.s.EndedAt - o.s.Seconds
		if n := pages(*o.s.BookID); n > 0 {
			o.s.Pages = int(math.Round(move * float64(n)))
		}
		out = append(out, o.s)
	}
	for _, m := range marks {
		if m.At >= to {
			break
		}
		prev, seen := last[m.BookID]
		last[m.BookID] = m
		if !seen || covered(measured, m) {
			flush(cur[m.BookID])
			delete(cur, m.BookID)
			continue
		}
		if o := cur[m.BookID]; o != nil && o.s.Device == m.Device && m.At-o.s.EndedAt <= joinGap && m.Pct >= o.s.ToPct {
			o.s.EndedAt, o.s.ToPct = m.At, m.Pct
			continue
		}
		flush(cur[m.BookID])
		id := m.BookID
		cur[m.BookID] = &open{s: store.ReadingSession{Source: "sync", BookID: &id, Device: m.Device, EndedAt: m.At,
			FromPct: prev.Pct, ToPct: m.Pct, Estimated: true}, startAt: prev.At}
	}
	for _, o := range cur {
		flush(o)
	}
	return out
}

// covered: a measured sitting of the same book was going on around the time this place was synced. A day's total with no
// clock time (an Xteink's, stored at noon) covers its whole day.
func covered(measured []store.ReadingSession, m store.ReadingMark) bool {
	for _, s := range measured {
		lo, hi := s.StartedAt-nearSit, s.EndedAt+nearSit
		if s.WholeDay {
			lo, hi = s.StartedAt-12*3600, s.StartedAt+12*3600
		}
		if s.BookID != nil && *s.BookID == m.BookID && m.At >= lo && m.At <= hi {
			return true
		}
	}
	return false
}
