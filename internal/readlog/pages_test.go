package readlog

import (
	"maps"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// An Xteink's minutes get the pages its place went on by, on the days they were read. What another reader read, a jump, and a
// move that would be far too fast stay out.
func TestPages(t *testing.T) {
	const day, noon = int64(86400), int64(1_000_000_000)
	id := func(n int64) *int64 { return &n }
	whole := func(sid string, book int64, on, sec int64) store.ReadingSession {
		return store.ReadingSession{Source: "xteink", SID: sid, BookID: id(book), StartedAt: noon + on*day, EndedAt: noon + on*day + sec, Seconds: sec, WholeDay: true}
	}
	list := []store.ReadingSession{
		whole("a1", 1, 0, 1200), whole("a2", 1, 1, 3000), whole("a3", 1, 2, 1000), // the last two are synced in one go
		whole("b1", 2, 0, 600), whole("c1", 3, 0, 60), whole("d1", 4, 0, 900),
		{Source: "xteink", SID: "e1", BookID: id(5), StartedAt: noon, EndedAt: noon + 900, Seconds: 900, FromPct: 0.1, ToPct: 0.15},
		whole("e2", 5, 0, 100), // the rest of that day
		{Source: "app", SID: "f1", BookID: id(1), StartedAt: noon, EndedAt: noon + 60, Seconds: 60, FromPct: 0.1, ToPct: 0.2},
	}
	marks := []store.ReadingMark{
		{BookID: 1, Device: "Kindle", Pct: 0.10, At: noon - 2*day},
		{BookID: 5, Device: "Xteink", Pct: 0.10, At: noon - day},
		{BookID: 2, Device: "Xteink", Pct: 0.20, At: noon - day},
		{BookID: 3, Device: "Xteink", Pct: 0.20, At: noon - day},
		{BookID: 1, Device: "Xteink", Pct: 0.15, At: noon + 3600},
		{BookID: 2, Device: "Kindle", Pct: 0.60, At: noon + 3600}, // read there
		{BookID: 3, Device: "Xteink", Pct: 0.45, At: noon + 3600}, // a quarter of a book in a minute
		{BookID: 4, Device: "Xteink", Pct: 0.50, At: noon + 3600}, // where it began isn't known
		{BookID: 5, Device: "Xteink", Pct: 0.16, At: noon + 3600},
		{BookID: 1, Device: "Xteink", Pct: 0.35, At: noon + 2*day + 3600},
	}
	got := Pages(list, marks, func(d string) bool { return d == "Xteink" }, func(int64) int { return 400 })
	if want := map[string]int{"a1": 20, "a2": 60, "a3": 20, "e1": 20}; !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
