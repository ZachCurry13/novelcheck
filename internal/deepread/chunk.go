// Package deepread runs Deep Scans: the AI reads a book's whole EPUB in
// parts, notes what each part contains, and the parts are combined into a
// rating that replaces the one guessed from the blurb.
package deepread

import (
	"fmt"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/epub"
)

// Words per part: a local model's part must fit its context window next to
// the instructions and the answer (Ollama's default is 4,096 tokens); cloud
// models take much more at once.
const (
	LocalWordsPerPart = 2000 // the most, with a big enough context
	CloudWordsPerPart = 8000
	// AgentWordsPerPart is for an AI app reading a book through the connector: it can make only about ten tool calls a turn,
	// so fewer, bigger parts finish a novel in one go. Its quality against 8,000 is not measured.
	AgentWordsPerPart = 16000
	minWordsPerPart   = 300
	answerRoom        = 600 // max_tokens of a part's answer
	marginTokens      = 300 // the part's heading, and estimates being rough
)

// WordsToFit is how many words of a part fit a context of contextTokens next
// to instructions of systemChars characters (about 3.5 characters and 1.4
// tokens per word of English prose).
func WordsToFit(contextTokens, systemChars int) int {
	free := contextTokens - systemChars*10/35 - answerRoom - marginTokens
	return max(minWordsPerPart, min(LocalWordsPerPart, free*10/14))
}

// Halve splits a part that was still too long for the AI into two.
func Halve(p Part) (Part, Part, bool) {
	words := strings.Fields(p.Text)
	if len(words) < 2*minWordsPerPart/3 {
		return p, p, false
	}
	mid := len(words) / 2
	a := Part{Label: p.Label + " (a)", Text: strings.Join(words[:mid], " "), Words: mid}
	b := Part{Label: p.Label + " (b)", Text: strings.Join(words[mid:], " "), Words: len(words) - mid}
	return a, b, true
}

// Part is the slice of the book sent to the AI in one call.
type Part struct {
	Label string // e.g. "Chapter 3 – Chapter 5", or "about 40% in"
	Text  string
	Words int
}

// Split groups sections into parts of about size words, keeping chapters
// whole when they fit and cutting longer ones into pieces.
func Split(sections []epub.Section, size int) []Part {
	var parts []Part
	var cur Part
	var titles []string
	total, seen := 0, 0
	for _, s := range sections {
		total += len(strings.Fields(s.Text))
	}
	flush := func() {
		if cur.Words == 0 {
			return
		}
		cur.Label = label(titles, seen-cur.Words, total)
		parts = append(parts, cur)
		cur, titles = Part{}, nil
	}
	for _, s := range sections {
		words := strings.Fields(s.Text)
		if len(words) > size { // a long chapter: its own pieces
			flush()
			for i, n := 0, (len(words)+size-1)/size; i < n; i++ {
				piece := words[i*size : min((i+1)*size, len(words))]
				t := s.Title
				if t != "" {
					t = fmt.Sprintf("%s (%d/%d)", t, i+1, n)
				}
				cur, titles = Part{Text: strings.Join(piece, " "), Words: len(piece)}, []string{t}
				seen += len(piece)
				flush()
			}
			continue
		}
		if cur.Words+len(words) > size {
			flush()
		}
		if cur.Text != "" {
			cur.Text += "\n\n"
		}
		cur.Text += s.Text
		cur.Words += len(words)
		titles = append(titles, s.Title)
		seen += len(words)
	}
	flush()
	return parts
}

// label names a part by its first and last chapter headings, or by how far
// into the book it starts.
func label(titles []string, start, total int) string {
	var named []string
	for _, t := range titles {
		if t != "" {
			named = append(named, t)
		}
	}
	switch len(named) {
	case 0:
		return fmt.Sprintf("about %d%% in", start*100/max(total, 1))
	case 1:
		return named[0]
	default:
		return named[0] + " – " + named[len(named)-1]
	}
}

// Estimate is what a Deep Scan should cost before it starts.
type Estimate struct {
	Words  int `json:"words"`
	Parts  int `json:"parts"`
	Tokens int `json:"tokens"` // prompt + answer tokens, all calls
	Output int `json:"output"` // of which answer tokens
}

// Per call: instructions sent with every part (about 1,600 with the content
// items of v1.19), and the note that comes back.
const (
	promptTokens = 1600
	answerTokens = 180
	wrapUpTokens = 700
)

// EstimateParts sums up the calls for these parts (about 4 tokens per 3 words).
func EstimateParts(parts []Part) Estimate {
	e := Estimate{Parts: len(parts)}
	for _, p := range parts {
		e.Words += p.Words
	}
	e.Output = len(parts)*answerTokens + 100
	e.Tokens = e.Words*4/3 + len(parts)*promptTokens + wrapUpTokens + e.Output
	return e
}
