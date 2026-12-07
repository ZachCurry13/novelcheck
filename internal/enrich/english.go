package enrich

import "strings"

// A description from another edition can be in another language (a German edition's text for an English book).
// LooksEnglish tells English text by its common small words: enough of them, and more than German, French or
// Spanish ones. It is a rough check for picking between descriptions, not a language detector.
func LooksEnglish(text string) bool {
	en := map[string]bool{"the": true, "and": true, "of": true, "to": true, "a": true, "in": true, "is": true, "her": true, "his": true,
		"she": true, "he": true, "with": true, "that": true, "for": true, "but": true, "when": true, "who": true, "their": true, "they": true}
	other := map[string]bool{"und": true, "der": true, "die": true, "das": true, "ist": true, "sie": true, "ihre": true, "ein": true, "eine": true,
		"nicht": true, "mit": true, "dem": true, "des": true, "le": true, "la": true, "les": true, "et": true, "est": true, "une": true,
		"el": true, "los": true, "las": true, "y": true, "que": true, "una": true, "con": true, "por": true, "het": true, "een": true, "van": true}
	var e, o, n int
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !(r >= 'a' && r <= 'z' || r > 127) }) {
		n++
		if en[w] {
			e++
		} else if other[w] {
			o++
		}
	}
	return n > 0 && e*100/n >= 8 && e > o
}
