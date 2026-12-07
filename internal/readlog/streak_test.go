package readlog

import (
	"testing"
	"time"
)

func TestStreak(t *testing.T) {
	today := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	days := map[string]int64{"2026-12-06": 300, "2026-12-05": 1500, "2026-12-04": 1300, "2026-12-03": 100, "2026-12-02": 2000}
	if got := Streak(days, today, 1200); got != 2 {
		t.Fatalf("today not met yet doesn't break it; 3 Dec under the goal ends it: %d", got)
	}
	if got := Streak(days, today, 0); got != 5 {
		t.Fatalf("with no goal, any reading counts: %d", got)
	}
	if got := Streak(map[string]int64{}, today, 0); got != 0 {
		t.Fatalf("no reading: %d", got)
	}
}
