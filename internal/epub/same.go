package epub

import (
	"errors"
	"strings"
	"unicode"
)

// SameText says whether two EPUBs are the same book, whatever their titles and however they are laid out: samples of each are
// looked for in the other. Both ways, as a set has all of each of its books, but no book has most of its set. A few chapters of
// the next book at the end of one of them do no harm.
func SameText(a, b string) (bool, error) {
	x, err := plainText(a)
	if err != nil {
		return false, err
	}
	y, err := plainText(b)
	if err != nil {
		return false, err
	}
	return shared(x, y) >= 0.7 && shared(y, x) >= 0.7, nil
}

const samples, sampleSize = 50, 40

// shared is how much of a is in b.
func shared(a, b string) float64 {
	found := 0
	for i := range samples {
		if at := i * (len(a) - sampleSize) / (samples - 1); strings.Contains(b, a[at:at+sampleSize]) {
			found++
		}
	}
	return float64(found) / samples
}

// plainText is a book's text in small letters and digits only.
func plainText(file string) (string, error) {
	sections, err := Read(file)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	for _, s := range sections {
		for _, r := range s.Text {
			if unicode.IsLetter(r) || unicode.IsNumber(r) {
				out.WriteRune(unicode.ToLower(r))
			}
		}
	}
	if out.Len() < samples*sampleSize {
		return "", errors.New("too little text to compare")
	}
	return out.String(), nil
}
