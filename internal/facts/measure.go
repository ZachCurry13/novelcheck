package facts

import (
	"strings"
	"unicode"
)

// Measure counts a text's words and its reading level (the Flesch-Kincaid school grade, roughly the US grade whose
// readers manage it). No AI: sentence length and syllables.
func Measure(text string) (words int, grade float64) {
	sentences, syllables := 0, 0
	for _, f := range strings.Fields(text) {
		w := strings.TrimFunc(f, func(r rune) bool { return !unicode.IsLetter(r) })
		if w == "" {
			continue
		}
		words++
		syllables += syllableCount(strings.ToLower(w))
		if endsSentence(f) {
			sentences++
		}
	}
	if words == 0 {
		return 0, 0
	}
	sentences = max(sentences, 1)
	grade = 0.39*float64(words)/float64(sentences) + 11.8*float64(syllables)/float64(words) - 15.59
	return words, max(0, min(grade, 18))
}

func endsSentence(word string) bool {
	end := strings.TrimRight(word, `"'”’)`)
	return strings.HasSuffix(end, ".") || strings.HasSuffix(end, "!") || strings.HasSuffix(end, "?")
}

func syllableCount(w string) int {
	n, prev := 0, false
	for _, r := range w {
		v := strings.ContainsRune("aeiouy", r)
		if v && !prev {
			n++
		}
		prev = v
	}
	if strings.HasSuffix(w, "e") && !strings.HasSuffix(w, "le") && n > 1 {
		n--
	}
	return max(n, 1)
}
