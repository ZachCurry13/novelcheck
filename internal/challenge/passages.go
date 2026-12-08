package challenge

import (
	"regexp"
	"strings"
	"unicode"
)

// Passages finds where a book's text mentions any of words (whole words, any case) and returns up to max short
// passages around them (about around words on each side), each from a different place in the book, with where
// they are ("Chapter 3"). It is how a story square ("a book with a map") is checked against the book itself.
func Passages(sections []Section, words []string, max, around int) []string {
	var alts []string
	for _, w := range words {
		if w = strings.TrimSpace(strings.ToLower(w)); len(w) >= 3 && len(w) <= 40 {
			alts = append(alts, regexp.QuoteMeta(w))
		}
	}
	if len(alts) == 0 || max <= 0 {
		return nil
	}
	re := regexp.MustCompile(`(?i)\b(` + strings.Join(alts, "|") + `)\b`)
	var out []string
	for _, sec := range sections {
		fields := strings.Fields(sec.Text)
		last := -10 * around
		for i, f := range fields {
			if i-last < 3*around || !re.MatchString(f) && !(i+1 < len(fields) && re.MatchString(f+" "+fields[i+1])) {
				continue
			}
			last = i
			lo, hi := max0(i-around), min(len(fields), i+around)
			p := strings.Join(fields[lo:hi], " ")
			if sec.Title != "" {
				p = sec.Title + ": …" + p + "…"
			} else {
				p = "…" + p + "…"
			}
			out = append(out, p)
			if len(out) == max {
				return out
			}
		}
	}
	return out
}

// Section is a part of a book's text (the epub package's sections, kept apart so this package doesn't read files).
type Section struct {
	Title, Text string
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

// QuoteIn says whether the quote the AI gave is really in the passages (letters and digits compared, so its
// punctuation and spacing don't matter). An answer whose quote isn't there is not taken.
func QuoteIn(quote string, passages []string) bool {
	q := squash(quote)
	if len(q) < 12 {
		return false
	}
	for _, p := range passages {
		if strings.Contains(squash(p), q) {
			return true
		}
	}
	return false
}

func squash(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) { // not curly quotes or dashes: a model retypes them
			b.WriteRune(r)
		}
	}
	return b.String()
}
