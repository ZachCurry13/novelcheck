package titles

import (
	"regexp"
	"strings"
)

var (
	partEnd    = regexp.MustCompile(`:\s+|\s+[-–—]\s+`)
	lastNumber = regexp.MustCompile(`[\s,]*(?:#|\bbook\s)?\s*\d+(?:\.\d+)?$`)
	noLetters  = regexp.MustCompile(`[^\pL\pN]+`)
)

// WithoutSeries is a title without its series in front, for a list that names the series anyway: in "Tidewater: The Lost Logs"
// both "The Lost Logs: Low Water" and "Tidewater: The Lost Logs 2: Low Water" are "Low Water". The first book of a series often
// gives it its name ("Low Water: How a Harbor Dried Up"), so there only a part of the series' name goes.
func WithoutSeries(title, series string, index float64) string {
	if series == "" {
		return title
	}
	bare := func(s string) string { return noLetters.ReplaceAllString(SortTitle(s), "") }
	names := map[string]bool{bare(series): index > 1}
	for _, rest := cutPart(series); rest != ""; _, rest = cutPart(rest) {
		names[bare(rest)] = true
	}
	short := title
	for name, rest := cutPart(title); rest != ""; name, rest = cutPart(rest) {
		if hasLetter(rest) && (names[bare(name)] || names[bare(lastNumber.ReplaceAllString(strings.ToLower(name), ""))]) {
			short = rest
		}
	}
	return short
}

// cutPart cuts a title behind its first colon or dash (rest "" when it has none).
func cutPart(s string) (part, rest string) {
	if at := partEnd.FindStringIndex(s); at != nil {
		return s[:at[0]], s[at[1]:]
	}
	return s, ""
}
