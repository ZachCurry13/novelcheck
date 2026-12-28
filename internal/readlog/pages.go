package readlog

import (
	"math"

	"github.com/zachcurry13/novelcheck/internal/store"
)

const pageTime = 8 // fewer seconds a page than this is a jump, not reading

// Pages works out what an Xteink leaves out: it counts the seconds spent in a book by the day, and no pages. How far its place
// moved between two syncs is that part of the book's pages, shared out over the days it was read on in between. list holds all
// its sittings, marks all synced places, both oldest first; mine says which readers are Xteinks. The answer is by the sitting's
// SID, without the ones nothing is known about.
func Pages(list []store.ReadingSession, marks []store.ReadingMark, mine func(device string) bool, pages func(bookID int64) int) map[string]int {
	moved, days := map[string]float64{}, map[int64][]store.ReadingSession{}
	timed := map[int64][]int64{} // when a book's timed sittings began: they say how far they went themselves
	for _, r := range list {
		if r.Source != store.XteinkSource || r.BookID == nil {
			continue
		}
		if r.WholeDay {
			days[*r.BookID] = append(days[*r.BookID], r)
		} else if r.ToPct > r.FromPct {
			moved[r.SID] = r.ToPct - r.FromPct
			timed[*r.BookID] = append(timed[*r.BookID], r.StartedAt)
		}
	}
	last := map[int64]store.ReadingMark{} // the newest place per book, on any reader
	for _, m := range marks {
		prev, seen := last[m.BookID]
		last[m.BookID] = m
		move := m.Pct - prev.Pct
		if !seen || !mine(m.Device) || move < minMove || move > maxJump {
			continue
		}
		on, secs := readOn(days[m.BookID], prev.At, m.At, timed[m.BookID])
		for _, d := range on {
			moved[d.SID] += move * float64(d.Seconds) / float64(secs)
		}
	}
	out := map[string]int{}
	for _, r := range list {
		if move := moved[r.SID]; move > 0 {
			if n := int(math.Round(move * float64(pages(*r.BookID)))); n > 0 && r.Seconds >= int64(n)*pageTime {
				out[r.SID] = n
			}
		}
	}
	return out
}

// readOn is the days a place moved on, and their seconds: the ones that began after the place before, or else the day they share.
func readOn(days []store.ReadingSession, prev, at int64, timed []int64) (on []store.ReadingSession, secs int64) {
	const half = 12 * 3600 // a day's total stands at its noon
	for _, after := range []bool{true, false} {
		for _, d := range days {
			from, to := d.StartedAt-half, d.StartedAt+half
			if from < at && (from > prev || !after && to > prev) && !within(timed, from, to) {
				on, secs = append(on, d), secs+d.Seconds
			}
		}
		if len(on) > 0 {
			break
		}
	}
	return on, secs
}

func within(times []int64, from, to int64) bool {
	for _, t := range times {
		if t >= from && t < to {
			return true
		}
	}
	return false
}
