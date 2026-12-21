package deepread

import "github.com/zachcurry13/novelcheck/internal/epub"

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
