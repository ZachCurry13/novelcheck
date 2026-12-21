package deepread

import (
	"fmt"

	"github.com/zachcurry13/novelcheck/internal/epub"
)

// readBody reads a book's EPUB without its back matter (a preview of the next book, "Also by"), so a sample of another
// book is never scored as part of this one.
func readBody(path string) ([]epub.Section, error) {
	sections, err := epub.Read(path)
	if err != nil {
		return nil, err
	}
	sections, _, _ = epub.TrimBackMatter(sections)
	return sections, nil
}

// leftOut is a note of what readBody dropped at the end of the file, so a parent can see that and read it there.
func (r *Runner) leftOut(bookID int64) (Note, bool) {
	path, ok := r.EPUBFor(bookID)
	if !ok {
		return Note{}, false
	}
	sections, err := epub.Read(path)
	if err != nil {
		return Note{}, false
	}
	body, title, cut := epub.TrimBackMatter(sections)
	if cut == 0 {
		return Note{}, false
	}
	from := epub.Words(body)
	return Note{Label: title, Note: fmt.Sprintf("about %d words", cut), From: from, To: from + cut, LeftOut: true}, true
}
