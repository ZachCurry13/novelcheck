package api

import (
	"context"
	"slices"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// bookSubjects is what the library already calls the book: the file's subject headings, Calibre's tags and
// Hardcover readers' moods. Capped, since it all comes from outside.
func bookSubjects(path string, b *store.Book) []string {
	all := epub.Subjects(path)
	all = append(all, strings.Split(b.Tags+","+b.HCMoods+","+b.Genres, ",")...)
	var out []string
	for _, s := range all {
		if r := []rune(strings.TrimSpace(s)); len(r) > 0 && len(out) < 30 {
			if t := string(r[:min(len(r), 80)]); !slices.ContainsFunc(out, func(o string) bool { return strings.EqualFold(o, t) }) {
				out = append(out, t)
			}
		}
	}
	return out
}

// reviewThemes is the final review (see facts.Vote); it changes shares and returns the themes that won.
func (s *Server) reviewThemes(ctx context.Context, ais []store.AIConfig, id int64, subjects, recaps []string, shares map[string]float64) ([]string, error) {
	if len(subjects) == 0 {
		return nil, nil
	}
	var said [2][]string
	for i, notes := range [][]string{nil, recaps} {
		_, err := llm.Ask(llm.Whole(llm.WithSchema(ctx, facts.AskSchema())), s.Store, themeModels(ais), id, facts.ReviewSystem, facts.ReviewUser(subjects, notes, shares), func(out string) (e error) {
			said[i], e = facts.ParseAsk(out)
			return
		})
		if err != nil {
			return nil, err
		}
	}
	return facts.Vote(shares, said[0], said[1]), nil
}
