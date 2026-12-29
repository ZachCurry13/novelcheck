package api

import (
	"cmp"
	"context"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// What a box set holds. Its own table of contents knows best, then Hardcover's list of the series it is named after; an AI is
// only asked when neither says, as a small one makes up titles for a series it doesn't know.

// boxContents lists the books inside a set and says where from: "contents" (its file), "hardcover" or "ai".
func (s *Server) boxContents(ctx context.Context, box store.BoxSet) (found []store.BoxEntry, from string, err error) {
	if s.Deep != nil {
		if path, ok := s.Deep.EPUBFor(box.BookID); ok {
			if titles, _ := epub.Books(path); len(titles) >= 2 {
				first, _ := boxRange(cmp.Or(box.Full, box.Title))
				for i, t := range titles {
					found = append(found, store.BoxEntry{Title: t, Number: float64(max(first, 1) + i)})
				}
				return found, "contents", nil
			}
		}
	}
	if found = s.setFromSeries(ctx, box); len(found) >= 2 {
		return found, "hardcover", nil
	}
	book, err := s.Store.BookByID(box.BookID, nil)
	if err != nil {
		return nil, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	_, err = llm.Ask(ctx, s.Store, s.Store.AIConfigs(), box.BookID, llm.BoxContentsSystem,
		llm.BoxContentsUser(cmp.Or(box.Full, box.Title), box.Author, box.Series, book.Description), func(out string) error {
			var perr error
			found, perr = llm.ParseBoxContents(out)
			return perr
		})
	if err != nil {
		return nil, "", errors.New("the AI couldn't answer: " + err.Error())
	}
	return found, "ai", nil
}

// setFromSeries is Hardcover's list of the set's series, cut to the books its title counts ("Books 1-3", "Trilogy").
func (s *Server) setFromSeries(ctx context.Context, box store.BoxSet) []store.BoxEntry {
	token := s.Store.RatingsToken()
	if token == "" || authorUnknown(box.Author) {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	title := cmp.Or(box.Full, box.Title)
	first, last := boxRange(title)
	if last == 0 {
		last = boxCount(title)
	}
	hc := &hardcover.Client{Token: token, URL: hardcoverURL}
	for _, name := range setNames(title, box.Series) {
		list, err := hc.SeriesBooks(ctx, name, box.Author)
		if err != nil && !errors.Is(err, hardcover.ErrLanguages) {
			return nil
		}
		var found []store.BoxEntry
		for _, b := range list {
			if b.Title != "" && (last == 0 || b.Position == math.Trunc(b.Position) && b.Position >= float64(first) && b.Position <= float64(last)) {
				found = append(found, store.BoxEntry{Title: b.Title, Number: b.Position, Series: name})
			}
		}
		if len(found) >= 2 {
			return found
		}
	}
	return nil
}

var (
	setLead = regexp.MustCompile(`(?i)^(?:the\s+)?complete\s+`)
	setWord = regexp.MustCompile(`(?i)[\s,:;(\[–—-]+(?:(?:the\s+)?complete|box(?:ed)?[\s-]*set|boxset|omnibus|bundle|duology|trilogy|quartet|quintet|hexalogy|collection|series|saga|books?\s+\d+|\d+[\s-]*books?|\d+\s*in\s*1)\b.*$`)
)

// setNames are the names a set's series may have at Hardcover, the likeliest first: "The Tidewater Series: Books 1-3" may be
// "The Tidewater Series", "The Tidewater" or "Tidewater".
func setNames(title, series string) (out []string) {
	name := strings.TrimSpace(setWord.ReplaceAllString(setLead.ReplaceAllString(title, ""), ""))
	before, _, _ := strings.Cut(name, ":")
	seen := map[string]bool{"": true}
	for _, n := range []string{series, name, before, strings.TrimPrefix(before, "The "), before + " Series"} {
		if key := norm(n); !seen[key] && key != "series" && !store.LooksLikeBoxSet(n) {
			seen[key], out = true, append(out, strings.TrimSpace(n))
		}
	}
	return out
}

var boxCountWords = map[string]int{"duology": 2, "trilogy": 3, "quartet": 4, "quintet": 5, "hexalogy": 6}
var boxNumBooks = regexp.MustCompile(`(?i)\b(\d+)\s*[-\s]?(?:books?|novels?|stories)\b|\b(\d+)\s*in\s*1\b`)
var boxNumbers = regexp.MustCompile(`(?i)books?\s+(\d+)\s*(?:[-–—]|to|through)\s*(?:book\s+)?(\d+)`)

// boxRange is the numbers a set's title gives ("Books 4-6", "Book 1 to Book 8"; 0, 0 when it gives none).
func boxRange(title string) (first, last int) {
	if m := boxNumbers.FindStringSubmatch(title); m != nil {
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		if b > a && b-a < 30 {
			return a, b
		}
	}
	return 0, 0
}

// boxCount is how many books a box set's title says it holds (0 when it does not say).
func boxCount(title string) int {
	if first, last := boxRange(title); last > 0 {
		return last - first + 1
	}
	low := strings.ToLower(title)
	for w, n := range boxCountWords {
		if strings.Contains(low, w) {
			return n
		}
	}
	if m := boxNumBooks.FindStringSubmatch(title); m != nil {
		n, _ := strconv.Atoi(m[1] + m[2])
		if n >= 2 && n < 30 {
			return n
		}
	}
	return 0
}
