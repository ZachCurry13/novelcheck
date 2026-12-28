package store

import (
	"errors"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/titles"
)

// AddDeviceBook makes a book from an entry on an e-reader that is not in any
// library ("Add to NovelCheck"): it joins the Looked up list under its tidy
// title and author, so it can be rated, counted in stats and found again. A
// book that NovelCheck already knows, however the file is named, is reused.
func (s *Store) AddDeviceBook(userID int64, ref MatchRef) (int64, error) {
	if id := s.MatchDeviceBook(ref); id > 0 && !s.wrongFor(userID, deviceKey(ref.MD5, ref.Filename), id) {
		return id, nil
	}
	title, author := ref.Title, ref.Authors
	if strings.TrimSpace(title) == "" {
		if gs := titles.FromFilename(ref.Filename); len(gs) > 0 {
			title, author = gs[0].Title, gs[0].Author
		}
	}
	title, author = titles.Clean(TidyBookTitle(title)), calibreNumber.ReplaceAllString(strings.TrimSpace(author), "")
	if title == "" {
		return 0, errors.New("that entry has no title to add")
	}
	if junkAuthors[strings.ToLower(author)] {
		author = ""
	}
	if names := s.AuthorNames(); names[squash(title)] && !names[squash(author)] && author != "" {
		title, author = titles.Clean(author), title // "Jane Austen - Emma.epub" read the wrong way round
	}
	id, err := s.UpsertBook(title, author, "", "")
	if err != nil {
		return 0, err
	}
	cat, err := s.EnsureCatalog(LookedUpCatalog, "custom")
	if err != nil {
		return 0, err
	}
	return id, s.AddCopy(cat, id, "lookup:"+title, "list", "")
}

// MatchDeviceBook finds the book NovelCheck already knows for a file on an e-reader, trying every reading of the
// file name ("Author - Title" and "Title - Author"), then the words in it, without making anything up. 0 means it does
// not know it.
func (s *Store) MatchDeviceBook(ref MatchRef) int64 {
	title, author := strings.TrimSpace(ref.Title), strings.TrimSpace(ref.Authors)
	var tries [][2]string
	if title != "" {
		tries = append(tries, [2]string{title, author})
	}
	for _, g := range titles.FromFilename(ref.Filename) {
		tries = append(tries, [2]string{g.Title, g.Author})
	}
	for _, t := range tries {
		ti, au := titles.Clean(TidyBookTitle(t[0])), calibreNumber.ReplaceAllString(t[1], "") // "Fall of Five, The", "(4006)"
		if junkAuthors[strings.ToLower(au)] {
			au = ""
		}
		if ti == "" {
			continue
		}
		if id := s.MatchBook(ti, au); id > 0 {
			return id
		}
	}
	return s.matchWords([2]string{title, author}, [2]string{wholeName(ref.Filename)})
}

// wholeName is a file's name without its tags: for the words in it, where one part of the name won't do.
func wholeName(filename string) string {
	if gs := titles.FromFilename(filename); len(gs) > 0 {
		return gs[len(gs)-1].Title
	}
	return ""
}
