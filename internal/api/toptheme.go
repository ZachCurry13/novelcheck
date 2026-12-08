package api

import (
	"math"

	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A read book's cover carries one tag: the theme it is about that matches best (a tie goes to the list's order, so
// Christmas comes before winter). Collections show their own match bar instead.
func (s *Server) addTopThemes(books []store.Book) {
	ids := make([]int64, len(books))
	for i := range books {
		ids[i] = books[i].ID
	}
	have := s.Store.ThemesOf(ids)
	for i := range books {
		var top *store.BookTheme
		for _, k := range facts.Keys() {
			t, ok := have[books[i].ID][k]
			if !ok || facts.Level(k, t.Share) != "about" {
				continue
			}
			if pct := int(math.Round(min(t.Match, 1) * 100)); top == nil || pct > top.Percent {
				top = &store.BookTheme{Key: k, Label: facts.Label(k), Percent: pct}
			}
		}
		books[i].Theme = top
	}
}
