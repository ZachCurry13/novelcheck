package suggest

import (
	"fmt"
	"slices"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// A book finished within quickDays (measured from the reading statistics) is one the reader couldn't put down, so it
// says more about what they like than a book that took a month: its weight goes up by half.
const quickDays = 7

// Quick marks the finished signals with the days they took and weighs the quick ones more.
func Quick(signals []store.SuggestSignal, days map[int64]int) {
	for i := range signals {
		s := &signals[i]
		if s.Status != "finished" || s.ID == 0 {
			continue
		}
		if d := days[s.ID]; d > 0 {
			s.Days = d
			if d <= quickDays {
				s.Weight *= 1.5
			}
		}
	}
}

// usualSpice is the pepper level of the books this reader finished, the middle one (-1 with fewer than five rated).
func usualSpice(signals []store.SuggestSignal) int {
	var levels []int
	for _, s := range signals {
		if s.Status == "finished" && s.Spice >= 0 {
			levels = append(levels, s.Spice)
		}
	}
	if len(levels) < 5 {
		return -1
	}
	slices.Sort(levels)
	return levels[len(levels)/2]
}

func plural(n int, one string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %ss", n, one)
}
