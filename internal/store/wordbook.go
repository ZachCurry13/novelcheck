package store

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// A book as the words of its title, author and series, and how well a text fits them (wordmatch.go looks through the library).

type words map[string]bool

type wordBook struct {
	id     int64
	titles [][]string // its title, and what is left of it without a series name in front ("The Lost Letters: The Lighthouse")
	people []words    // each author's names, without initials
	series words
	index  float64
}

var (
	wordRe    = regexp.MustCompile(`[a-z]+|[0-9]+(?:\.[0-9]+)?`)
	andRe     = regexp.MustCompile(`[;&]| and `)
	storeCode = regexp.MustCompile(`\b[A-Z0-9]{20,}\b`) // Amazon's code at the end of a file name

	articles   = wordSet("the", "a", "an")
	smallWords = wordSet(strings.Fields("the a an of and or in to by for with")...)
	packaging  = wordSet(strings.Fields("vol volume book bk no novel edition enhanced illustrated unabridged netflix tie retail epub azw mobi pdf kfx ebook")...)
	numerals   = strings.Fields("zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty")
)

func wordSet(ws ...string) words {
	out := words{}
	for _, w := range ws {
		out[w] = true
	}
	return out
}

// wordsOf is a text's words in small letters without accents ("Gudrún's" gives "gudruns").
func wordsOf(s string) []string {
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) || r == '\'' || r == '’' {
			return -1
		}
		return r
	}, norm.NFD.String(strings.ToLower(s)))
	return wordRe.FindAllString(strings.ReplaceAll(s, "&", " and "), -1)
}

func namesOf(author string) (people []words) {
	for _, p := range andRe.Split(author, -1) {
		if ws := slices.DeleteFunc(wordsOf(p), func(w string) bool { return len(w) == 1 }); len(ws) > 0 {
			people = append(people, wordSet(ws...))
		}
	}
	return people
}

func newWordBook(id int64, title, author, series string, index float64) wordBook {
	b := wordBook{id: id, titles: [][]string{wordsOf(title)}, people: namesOf(author), series: wordSet(wordsOf(series)...), index: index}
	for _, sep := range subtitleSeps {
		if front, rest, ok := strings.Cut(title, sep); ok && !slices.ContainsFunc(wordsOf(front), func(w string) bool { return !smallWords[w] && !b.series[w] }) {
			b.titles = append(b.titles, wordsOf(rest))
		}
	}
	return b
}

// by says whether one of the people is an author of the book, with or without middle names.
func (b wordBook) by(people []words) bool {
	within := func(a, b words) bool {
		for w := range a {
			if !b[w] {
				return false
			}
		}
		return true
	}
	for _, p := range people {
		if slices.ContainsFunc(b.people, func(q words) bool { return within(p, q) || within(q, p) }) {
			return true
		}
	}
	return false
}

func (b wordBook) hasName(w string) bool {
	return slices.ContainsFunc(b.people, func(p words) bool { return p[w] })
}

// numberOf reads "4" and "four".
func numberOf(w string) (float64, bool) {
	if i := slices.Index(numerals, w); i >= 0 {
		return float64(i), true
	}
	n, err := strconv.ParseFloat(w, 64)
	return n, err == nil
}

// foreign says whether a word is none of the book's: not its author, series, number or packaging. last: it ends the text, and a
// file name may have cut it short ("The Salt Road The Tide").
func (b wordBook) foreign(w string, last bool) bool {
	if n, ok := numberOf(w); ok {
		return b.index == 0 || n != b.index
	}
	if last && len(w) > 2 {
		for s := range b.series {
			if strings.HasPrefix(s, w) {
				return false
			}
		}
	}
	return len(w) > 1 && !smallWords[w] && !packaging[w] && !b.series[w] && !b.hasName(w)
}

// sameWord allows one wrong, missing or extra letter in words of five letters or more ("Gudrn" is "Gudrun").
func sameWord(a, b string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(a) < 5 || len(b)-len(a) > 1 || a[0] <= '9' {
		return a == b
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if len(a) == len(b) {
		return a[min(i+1, len(a)):] == b[min(i+1, len(b)):]
	}
	return a[i:] == b[i+1:]
}

// fit is how well a text's words name the book: 0 not at all, -1 perhaps, otherwise more for a longer title. named: the author
// field beside the text is the book's author.
func (b wordBook) fit(ws []string, named bool) int {
	perhaps := 0
	for _, title := range b.titles {
		if len(title) > 1 && articles[title[0]] {
			title = title[1:] // "Glass Harbor, The"
		}
		for at := 0; len(title) > 0 && at+len(title) <= len(ws); at++ {
			end := at + len(title)
			if !slices.EqualFunc(ws[at:end], title, sameWord) {
				continue
			}
			exact, weight, rest, author := slices.Equal(ws[at:end], title), 0, 0, named
			for i, w := range ws {
				switch {
				case i >= at && i < end:
					if !smallWords[w] {
						weight++
					}
				case b.foreign(w, i == len(ws)-1):
					rest++
				case len(w) > 3 && b.hasName(w):
					author = true
				}
			}
			switch {
			case rest == 0 && (weight > 1 || named && exact):
				if exact {
					return 2*weight + 1
				}
				return 2 * weight
			case exact && (rest == 0 || weight > 1 && author): // one word and no author ("The Lighthouse"), or more than the title
				perhaps = -1
			}
			break
		}
	}
	if perhaps == 0 && named && b.index > 0 { // "Tidewater Chronicles 2"
		nums, others := 0, 0
		for _, w := range ws {
			if n, ok := numberOf(w); ok && n == b.index {
				nums++
			} else if !smallWords[w] && !packaging[w] && !b.series[w] {
				others++
			}
		}
		if nums == 1 && others == 0 {
			return 1
		}
	}
	return perhaps
}
