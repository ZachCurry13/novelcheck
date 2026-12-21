package epub

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// maxBack is the most words cut as back matter. A sample of the next book is a few chapters; a box set's next book is longer.
const maxBack = 15000

var (
	// A section that starts a sample of another book, an advert or an author's page.
	backTitleRE = regexp.MustCompile(`(?i)^((an?|the|read|special|exclusive|bonus|free|extended) )*(excerpt|sneak peek|preview|teaser)\b|^(also by|other books|books by|about the author|acknowledg|newsletter|coming (soon|next)|keep reading|continue (reading|the (story|series))|read (more|on)|up next|the (story|adventure|saga) continues)`)
	backTextRE  = regexp.MustCompile(`(?i)(an? excerpt from|sneak peek|a preview of|preview of|read the first chapter|continue (reading )?the (story|series)|the next book in)`)
	// The book's own extras, which belong to its rating.
	ownExtraRE = regexp.MustCompile(`(?i)^(extended |second |final )?epilogue|^(bonus|extra|deleted|alternate|extended) `)
)

// TrimBackMatter drops the end of a file that is not the book: a sample of another one, "Also by", "About the author". It
// cuts at the first such section in the last 40% of the words, unless the book itself goes on after it (goesOn), more than
// maxBack words would go, or the book has such sections all through (an anthology's "About the Author" after each story, a
// journal quoted at the start of chapters). It returns the sections kept, the title of the first one cut ("" if none) and
// how many words were cut.
// shortcut: only headings and the first 200 characters are looked at; a sample with neither is still read, and the part
// instructions (an "other book" answer) are the second line of defense.
func TrimBackMatter(sections []Section) ([]Section, string, int) {
	total := Words(sections)
	at, last := 0, 0 // words so far, and the last chapter number seen
	usualTitle, usualText := false, false
	for i, s := range sections {
		byTitle, byText := backTitleRE.MatchString(strings.TrimSpace(s.Title)), backTextRE.MatchString(head(s.Text))
		late := at*10 >= total*6
		if late && (byTitle && !usualTitle || byText && !usualText) && total-at <= maxBack && !goesOn(sections[i:], last) {
			title := s.Title
			if title == "" {
				title = "a section at " + strconv.Itoa(at*100/max(total, 1)) + "%"
			}
			return sections[:i], title, total - at
		}
		at += len(strings.Fields(s.Text))
		if !late && at*20 >= total { // past the front pages, where "Also by" may stand too
			usualTitle, usualText = usualTitle || byTitle, usualText || byText
		}
		if n := chapterNo(s.Title); n > 0 {
			last = n
		}
	}
	return sections, "", 0
}

// goesOn says the book itself continues in these sections: extras of its own, or a chapter number past the last one. A
// sample of another book starts its numbers again.
func goesOn(rest []Section, last int) bool {
	next := 0
	for _, s := range rest {
		title := strings.TrimSpace(s.Title)
		if ownExtraRE.MatchString(title) && !backTitleRE.MatchString(title) {
			return true
		}
		if next == 0 {
			next = chapterNo(title)
		}
	}
	return last > 0 && next > last
}

func head(text string) string {
	if r := []rune(text); len(r) > 200 {
		return string(r[:200])
	}
	return text
}

var numberWords = map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
	"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16, "seventeen": 17,
	"eighteen": 18, "nineteen": 19, "twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90}

// chapterNo is the number a chapter heading starts with ("Chapter 12", "12. The Fall", "Twenty-One"), or 0.
func chapterNo(title string) int {
	w := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	if len(w) > 0 && w[0] == "chapter" {
		w = w[1:]
	}
	if len(w) == 0 {
		return 0
	}
	if n, err := strconv.Atoi(w[0]); err == nil {
		return n
	}
	n := numberWords[w[0]]
	if n >= 20 && len(w) > 1 && numberWords[w[1]] < 10 {
		n += numberWords[w[1]]
	}
	return n
}
