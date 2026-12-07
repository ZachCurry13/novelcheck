package readlog

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestEstimate(t *testing.T) {
	const day = 1_000_000
	id := func(n int64) *int64 { return &n }
	marks := []store.ReadingMark{
		{BookID: 1, Device: "Xteink", Pct: 0.40, At: day - 3600}, // last night: the starting point
		{BookID: 1, Device: "Xteink", Pct: 0.43, At: day + 100},  // synced partway through the sitting
		{BookID: 1, Device: "Xteink", Pct: 0.46, At: day + 1020}, // and when it ended, 15 min later
		{BookID: 2, Device: "Xteink", Pct: 0.10, At: day + 2000},
		{BookID: 2, Device: "Xteink", Pct: 0.60, At: day + 2600}, // a jump: half the book in ten minutes
		{BookID: 3, Device: "KOReader", Pct: 0.20, At: day + 3000},
		{BookID: 3, Device: "KOReader", Pct: 0.25, At: day + 5000}, // KOReader measured this one itself
		{BookID: 4, Device: "Xteink", Pct: 0.05, At: day + 6000},
		{BookID: 4, Device: "Xteink", Pct: 0.08, At: day + 7000}, // no measured pace for this book
	}
	measured := []store.ReadingSession{{BookID: id(3), StartedAt: day + 3100, EndedAt: day + 4900}}
	pace := func(b int64) float64 { return map[int64]float64{1: 170, 2: 170, 3: 170}[b] } // seconds per percent
	pages := func(b int64) int { return map[int64]int{1: 400}[b] }
	got := Estimate(marks, measured, day, day+86400, pace, pages)
	by := map[int64]store.ReadingSession{}
	for _, s := range got {
		by[*s.BookID] = s
	}
	if len(got) != 3 {
		t.Fatalf("want books 1, 2 and 4, got %+v", got)
	}
	one := by[1]
	if one.FromPct != 0.40 || one.ToPct != 0.46 || one.Seconds != 1020 || one.Pages != 24 || !one.Estimated || one.EndedAt != day+1020 {
		t.Fatalf("two syncs in one sitting are one session: 6%% at 170 s per percent, 24 of 400 pages: %+v", one)
	}
	if by[2].Seconds != 0 {
		t.Fatalf("a jump gets no guessed time: %+v", by[2])
	}
	if _, ok := by[3]; ok {
		t.Fatal("a place during a measured sitting is that sitting, not another")
	}
	if by[4].Seconds != 0 || by[4].Pages != 0 {
		t.Fatalf("no pace and no page count: the move is shown, no time: %+v", by[4])
	}
}
