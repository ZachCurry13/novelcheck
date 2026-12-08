package facts

import (
	"slices"
	"strings"
)

// How well a book matches a theme, 0 to 1, for collections: the passages where it is central count fully, ones where
// it is only in the background a third. A story set at that time never drops below SetFloor (Die Hard at Christmas).

const (
	Minor    = "~" // marks a passage's theme as only background ("christmas~")
	SetFloor = 0.20
)

// Matches works out every theme's match from the sampled passages and the times the book is set in.
func Matches(words []int, themes [][]string, set []string) map[string]float64 {
	total := 0
	for _, w := range words {
		total += w
	}
	out := map[string]float64{}
	for i, list := range themes {
		for _, k := range list {
			weight := 1.0
			if bare, ok := strings.CutSuffix(k, Minor); ok {
				k, weight = bare, 1.0/3
			}
			if total > 0 {
				out[k] += weight * float64(words[i]) / float64(total)
			}
		}
	}
	for _, k := range set {
		out[k] = max(out[k], SetFloor)
	}
	return out
}

// SetNote says when a book is set, for a book whose match alone wouldn't say why it is in a collection.
func SetNote(key string) string {
	switch {
	case slices.Contains([]string{"winter", "spring", "summer", "autumn"}, key):
		return "Set in " + key
	case isCalendar(key):
		return "Set at " + Label(key)
	}
	return ""
}
