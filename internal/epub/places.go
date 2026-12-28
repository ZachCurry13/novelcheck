package epub

import (
	"archive/zip"
	"bytes"
	"errors"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// Places is where every paragraph of an EPUB is. KOReader, and the readers that sync with it, name a place by the way to it:
// "/body/DocFragment[12]/body/div/p[7]/text().0" is the start of the seventh paragraph in the twelfth file. Another copy of the
// book may not have that paragraph, and KOReader opens its first page when it is sent to one that isn't there.
type Places struct {
	spots []spot
	by    map[step]int // the spot a step leads to; with nth 0: how many of that name there are
	total int          // letters in the book
}

type step struct {
	in   int // the spot it starts from (-1: the book)
	name string
	nth  int
}

type spot struct {
	step
	from, to int  // letters before it, and before what follows it
	own      bool // it holds text itself, not only in blocks inside it
	length   int  // a stretch of text: how many characters
	first    bool // and it is the first of its paragraph
}

// text is what KOReader calls a stretch of text between two elements.
const text = "text()"

// inline are the elements inside a line of text.
var inline = set("a abbr b bdi bdo big br cite code data del dfn em font i ins kbd label mark q rp rt ruby s samp small span strike strong sub sup time tt u var")

func set(words string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(words) {
		out[w] = true
	}
	return out
}

// ReadPlaces maps an EPUB.
func ReadPlaces(file string) (*Places, error) {
	zr, err := zip.OpenReader(file)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	parts, err := spine(zr.File)
	if err != nil {
		return nil, err
	}
	p := &Places{by: map[step]int{}}
	for i, f := range parts {
		if raw, err := readAll(f); err == nil {
			p.part(i+1, headRE.ReplaceAllString(string(raw), ""))
		}
	}
	if p.total == 0 {
		return nil, errors.New("no readable text in this EPUB")
	}
	return p, nil
}

// part adds the book's nth file.
func (p *Places) part(n int, doc string) {
	z := html.NewTokenizer(strings.NewReader(doc))
	var open []int // the elements being read, from the body in
	add := func(at step) {
		p.by[at] = len(p.spots)
		p.spots = append(p.spots, spot{step: at, from: p.total, to: p.total})
	}
	for {
		switch kind := z.Next(); kind {
		case html.ErrorToken:
			p.shut(open, 0)
			return
		case html.TextToken:
			if len(open) == 0 {
				continue
			}
			words := z.Text()
			in, n := open[len(open)-1], letters(words)
			p.by[step{in, text, 0}]++ // KOReader counts the white space between two "<br/>" too
			if n == 0 {
				continue
			}
			add(step{in, text, p.by[step{in, text, 0}]})
			p.total += n
			at := &p.spots[len(p.spots)-1]
			at.to, at.length, at.first = p.total, utf8.RuneCount(bytes.Join(bytes.Fields(words), []byte(" "))), p.first(open)
		case html.StartTagToken, html.SelfClosingTagToken:
			raw, _ := z.TagName()
			name := string(raw)
			switch {
			case len(open) > 0:
				in := open[len(open)-1]
				p.by[step{in, name, 0}]++
				add(step{in, name, p.by[step{in, name, 0}]})
			case name == "body":
				add(step{-1, "DocFragment", n})
			default:
				continue
			}
			if kind == html.SelfClosingTagToken {
				z.NextIsNotRawText() // "<title/>": what follows isn't in it
			} else { // one that is never closed, even a "<br>", has what follows inside it for KOReader
				open = append(open, len(p.spots)-1)
			}
		case html.EndTagToken:
			raw, _ := z.TagName()
			for i := len(open) - 1; i >= 0; i-- {
				if name := p.spots[open[i]].name; name == string(raw) || i == 0 && string(raw) == "body" {
					open = p.shut(open, i)
					break
				}
			}
			if len(open) == 0 && string(raw) == "body" {
				return
			}
		}
	}
}

// first says whether a text is the first one of its paragraph, the innermost block.
func (p *Places) first(open []int) bool {
	for _, at := range slices.Backward(open) {
		if s := &p.spots[at]; !inline[s.name] {
			had := s.own
			s.own = true
			return !had
		}
	}
	return false
}

// shut ends the elements from the ith on.
func (p *Places) shut(open []int, i int) []int {
	for _, at := range open[i:] {
		p.spots[at].to = p.total
	}
	return open[:i]
}

func letters(b []byte) int {
	n := 0
	for _, r := range string(b) {
		if !unicode.IsSpace(r) {
			n++
		}
	}
	return n
}

var stepRE = regexp.MustCompile(`^([A-Za-z][\w:-]*|text\(\))(?:\[(\d{1,6})\])?(?:\.(\d{1,7}))?$`)

// IsPlace says whether a name is one KOReader gives a place in an EPUB.
func IsPlace(name string) bool {
	return strings.HasPrefix(name, "/body") && strings.Contains(name, "/DocFragment[")
}

var unnumbered = regexp.MustCompile(`^([^\[\].]+)(\.\d+)?$`)

// Numbered writes a place with a number at every step, also where there is only one of a kind: ".../div[1]/p[7]/text()[1].0". An
// Xteink's own sync writes them so.
func Numbered(place string) string {
	steps := strings.Split(place, "/")
	for i := 4; i < len(steps); i++ { // after "/body/DocFragment[12]/body"
		steps[i] = unnumbered.ReplaceAllString(steps[i], "$1[1]$2")
	}
	return strings.Join(steps, "/")
}

// At says how far into the book (0 to 1) a place is, and where its paragraph ends; ok is false when the book doesn't have it.
func (p *Places) At(place string) (from, to float64, ok bool) {
	in, chars := -1, 0
	for i, s := range strings.Split(strings.TrimPrefix(place, "/"), "/") {
		m := stepRE.FindStringSubmatch(s)
		if m == nil || (i == 0 || i == 2) && m[1] != "body" || i == 1 && m[1] != "DocFragment" {
			return 0, 0, false
		}
		if i == 0 || i == 2 {
			continue
		}
		nth, _ := strconv.Atoi(m[2])
		at, found := p.by[step{in, m[1], max(nth, 1)}]
		if !found && m[1] == text {
			break // the paragraph will do
		}
		if !found {
			return 0, 0, false
		}
		in = at
		chars, _ = strconv.Atoi(m[3])
	}
	if in < 0 {
		return 0, 0, false
	}
	s := p.spots[in]
	if s.length > 0 {
		s.from += min(chars, s.length) * (s.to - s.from) / s.length
	}
	return float64(s.from) / float64(p.total), float64(s.to) / float64(p.total), true
}

// Near names the paragraph that far into the book, the way KOReader does. Where none begins within 2 percent of it, as in a
// book without paragraphs, it is the character in the text.
func (p *Places) Near(fraction float64) string {
	want, best, line := int(math.Round(fraction*float64(p.total))), -1, -1
	for i, s := range p.spots {
		if s.from > want {
			break
		}
		if s.name == text {
			line = i
			if s.first {
				best = i
			}
		}
	}
	chars := 0
	if best < 0 || want-p.spots[best].from > p.total/50 {
		if best = line; best < 0 {
			return ""
		}
		s := p.spots[best]
		chars = min((min(want, s.to)-s.from)*s.length/(s.to-s.from), 8000) // KOReader cuts a text of more than 8192 characters in pieces
	}
	path := "." + strconv.Itoa(chars)
	for at := best; ; at = p.spots[at].in {
		s := p.spots[at]
		if s.in < 0 {
			return "/body/DocFragment[" + strconv.Itoa(s.nth) + "]/body" + path
		}
		name := "/" + s.name
		if p.by[step{s.in, s.name, 0}] > 1 { // KOReader numbers only elements with brothers of the same name
			name += "[" + strconv.Itoa(s.nth) + "]"
		}
		path = name + path
	}
}
