package api

import (
	"math"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A collection about themes on the list shows how well each read book matches, best first.

// collectionThemes are the themes a collection asks for, and whether any one of them is enough ("or").
func (s *Server) collectionThemes(id int64, u *store.User) (keys []string, any bool) {
	c, err := s.Store.CollectionByID(id, u)
	if err != nil {
		return nil, false
	}
	text := c.Theme
	if len(facts.Match(text)) == 0 {
		text = c.Name + " " + c.Description
	}
	return facts.Match(text), strings.Contains(" "+strings.ToLower(text)+" ", " or ")
}

// addMatches puts each read book's match (a percent) on it. Several themes: the average, or the best with "or".
func (s *Server) addMatches(books []store.Book, keys []string, any bool) {
	for i := range books {
		if f, ok := s.Store.Facts(books[i].ID); !ok || f.DoneAt == 0 {
			continue
		}
		have := s.Store.MatchesOf(books[i].ID)
		sum, best, note := 0.0, 0.0, ""
		for _, k := range keys {
			m := have[k]
			sum, best = sum+m.Match, max(best, m.Match)
			if m.Set && note == "" {
				note = facts.SetNote(k)
			}
		}
		v := sum / float64(len(keys))
		if any {
			v = best
		}
		pct := int(math.Round(min(v, 1) * 100))
		books[i].Match = &pct
		if pct < 60 {
			books[i].SetNote = note
		}
	}
}
