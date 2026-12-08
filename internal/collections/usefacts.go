package collections

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// withFacts lets what NovelCheck learned reading books decide, for themes on its list (Christmas, winter, enemies to
// lovers…): books really about it join the candidates, and a read book where it's only a passing thing (or absent)
// is left out, whatever its description says. Books not read yet stay as they were.
func withFacts(st *store.Store, theme string, books []store.Book, exclude []int64, limit int) []store.Book {
	keys := facts.Match(theme)
	if len(keys) == 0 {
		return books
	}
	have := map[int64]bool{}
	out := []store.Book{}
	for _, k := range keys {
		for _, id := range st.ThemeBooks(k, facts.TropeShare, limit) {
			if have[id] || slices.Contains(exclude, id) || !fits(st.ThemeShares(id), theme, keys) || !st.Owned(id) {
				continue
			}
			if b, err := st.BookByID(id, nil); err == nil {
				have[id] = true
				out = append(out, *b)
			}
		}
	}
	for _, b := range books {
		if f, ok := st.Facts(b.ID); have[b.ID] || ok && f.DoneAt > 0 && !fits(st.ThemeShares(b.ID), theme, keys) {
			continue
		}
		out = append(out, b)
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// fits: the book is really about what is asked ("some" of a theme is not enough). Every theme named must be there
// ("Christmas in a small town"); a description that says "or" needs only one of them.
func fits(shares map[string]float64, theme string, keys []string) bool {
	either := strings.Contains(" "+strings.ToLower(theme)+" ", " or ")
	for _, k := range keys {
		if got := facts.Level(k, shares[k]) == "about"; got == either {
			return got
		}
	}
	return !either
}

// factsNote tells the AI what reading the book found: its main themes and how much of the book each is.
func factsNote(st *store.Store, id int64) string {
	shares := st.ThemeShares(id)
	var list []string
	for k, v := range shares {
		if facts.Level(k, v) != "" {
			list = append(list, fmt.Sprintf("%s %d%%", facts.Label(k), int(v*100)))
		}
	}
	if len(list) == 0 {
		return ""
	}
	sort.Strings(list)
	return " | share of the book, from reading it: " + strings.Join(list, ", ")
}
