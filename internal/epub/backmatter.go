package epub

import (
	"regexp"
	"strconv"
	"strings"
)

// A section that starts a sample of another book, an advert or an author's page.
var (
	backTitleRE = regexp.MustCompile(`(?i)^(an? )?(excerpt|sneak peek|preview|bonus (chapter|content|material|story|scene)s?|also by|other books|books by|about the author|acknowledg|newsletter|coming (soon|next)|keep reading|continue (reading|the (story|series))|read (more|on)|up next|the (story|adventure|saga) continues)`)
	backTextRE  = regexp.MustCompile(`(?i)(an? excerpt from|sneak peek|a preview of|preview of|read the first chapter|continue (reading )?the (story|series)|the next book in)`)
)

// TrimBackMatter drops the end of a book that is not the book: a preview chapter of the next one, "Also by", "About the
// author". It cuts at the first such section in the last 40% of the words, and only when what it drops is at most 40% of the
// book, so a chapter that happens to be called "Preview" in the middle is left alone. It returns the sections kept, the
// title of the first section cut ("" if none) and how many words were cut.
// shortcut: only titles and the first 200 characters are looked at; a preview with neither is still read, and the part
// instructions (an "other book" answer) are the second line of defence.
func TrimBackMatter(sections []Section) ([]Section, string, int) {
	total := Words(sections)
	at := 0
	for i, s := range sections {
		n := len(strings.Fields(s.Text))
		if i > 0 && at*10 >= total*6 && isBackMatter(s) {
			if cut := total - at; cut*10 <= total*4 {
				title := s.Title
				if title == "" {
					title = "a section at " + strconv.Itoa(at*100/max(total, 1)) + "%"
				}
				return sections[:i], title, cut
			}
			return sections, "", 0
		}
		at += n
	}
	return sections, "", 0
}

func isBackMatter(s Section) bool {
	if backTitleRE.MatchString(strings.TrimSpace(s.Title)) {
		return true
	}
	head := s.Text
	if r := []rune(head); len(r) > 200 {
		head = string(r[:200])
	}
	return backTextRE.MatchString(head)
}
