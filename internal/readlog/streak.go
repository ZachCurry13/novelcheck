package readlog

import "time"

// Streak counts the days in a row, ending today, on which someone read at least goal seconds (any reading when
// goal is 0). A today that isn't met yet doesn't break it: the streak then ends yesterday.
func Streak(byDay map[string]int64, today time.Time, goal int64) int {
	met := func(d time.Time) bool {
		v := byDay[d.Format("2006-01-02")]
		return v > 0 && v >= goal
	}
	d := today
	if !met(d) {
		d = d.AddDate(0, 0, -1)
	}
	n := 0
	for ; met(d) && n < 3660; d = d.AddDate(0, 0, -1) {
		n++
	}
	return n
}
