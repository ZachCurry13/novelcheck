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

// bare is a name in small letters without an article in front, spaces and signs.
func bare(s string) string { return noLetters.ReplaceAllString(SortTitle(s), "") }

// OnlyPlace says whether a title is no more than a place in a series: "The Lost Logs # 10" in "Tidewater: The Lost Logs".
func OnlyPlace(title, series string, number float64) bool {
	m := inSeries.FindStringSubmatch(strings.TrimSpace(title))
	return m != nil && m[3] == "" && toNumber(m[2]) == number && strings.HasSuffix(bare(series), bare(m[1]))
}

// cutPart cuts a title behind its first colon or dash (rest "" when it has none).
func cutPart(s string) (part, rest string) {
	if at := partEnd.FindStringIndex(s); at != nil {
		return s[:at[0]], s[at[1]:]
	}
	return s, ""
}
