// Package suggest picks books from the family's library for one reader:
// the next book in a series they're reading, more by authors they read, and
// books whose descriptions are like theirs, while a 👎 pushes similar books
// down. The matching is free and instant; depending on the admin's setting
// the AI then picks the best of this shortlist (see service.go).
package suggest

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Pick is a suggested library book and why.
type Pick struct {
	Book   store.SuggestBook
	Score  float64
	Reason string // "Next in Discworld after Mort", "More by …", "Like …"
}

const (
	minScore  = 1.0 // weaker matches aren't worth showing
	perSeries = 1   // only the next unread book of a series
	perAuthor = 3
	ruledOut  = 1000 // a 👎 said "not this author / series / this spicy"
)

// Rank scores pool against the reader's signals and returns the best n.
// family counts how many other people read each book; it's what suggestions
// fall back on while the reader has nothing on your Nightstand yet.
func Rank(pool []store.SuggestBook, signals []store.SuggestSignal, family map[int64]int, n int) []Pick {
	docs := make([]string, 0, len(pool)+len(signals))
	for _, b := range pool {
		docs = append(docs, text(b))
	}
	for _, s := range signals {
		docs = append(docs, text(s.SuggestBook))
	}
	c := newCorpus(docs)
	sigs := make([]keyed, len(signals))
	uses := map[string][]use{}
	liked := false
	for i, s := range signals {
		sigs[i] = withKeys(s.SuggestBook)
		for w, x := range c.vector(len(pool) + i) {
			uses[w] = append(uses[w], use{i, x})
		}
		liked = liked || s.Weight > 0
	}

	usual := usualSpice(signals)
	alike := make([]float64, len(signals)) // how much each signal's words are like the book's: the cosine of their vectors
	var picks []Pick
	for i, book := range pool {
		b := withKeys(book)
		clear(alike)
		for w, x := range c.vector(i) {
			for _, u := range uses[w] {
				alike[u.signal] += x * u.weight
			}
		}
		total, best, reason := 0.0, 0.0, ""
		for j, s := range signals {
			if s.Weight < 0 {
				total -= dislike(b, sigs[j], s, alike[j])
				continue
			}
			m, why := match(b, sigs[j], alike[j])
			if m == 0 {
				continue
			}
			w := m * s.Weight / 3
			total += w
			if w > best {
				best, reason = w, why
				if s.Days > 0 && s.Days <= quickDays && strings.HasPrefix(why, "Like ") {
					reason = fmt.Sprintf("%s, which you finished in %s", why, plural(s.Days, "day"))
				}
			}
		}
		if f := family[b.ID]; f > 0 {
			if !liked {
				total, reason = float64(f)+minScore, "Popular in your family"
			} else if total > 0 {
				total += 0.3 * float64(f)
			}
		}
		if usual >= 0 && b.Spice > usual+1 && b.Spice >= 2 {
			total *= 0.6 // well above the pepper level this reader usually finishes
		}
		if total < minScore {
			continue
		}
		if reason == "" {
			reason = "Matches what you read"
		}
		picks = append(picks, Pick{book, total, reason})
	}
	slices.SortFunc(picks, func(a, b Pick) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Book.SeriesIndex, b.Book.SeriesIndex), strings.Compare(a.Book.Title, b.Book.Title))
	})
	return diverse(picks, n)
}

// keyed is a book with its series and author as they are compared: a library times a reading history is a million pairs, so
// these are worked out once per book.
type keyed struct {
	store.SuggestBook
	series, author string
}

func withKeys(b store.SuggestBook) keyed { return keyed{b, seriesKey(b.Series), authorKey(b.Author)} }

// use says that a signal uses a word, and what it weighs there.
type use struct {
	signal int
	weight float64
}

// match is how strongly book b resembles signal s, whose words are sim alike.
func match(b, s keyed, sim float64) (float64, string) {
	m, why := 0.0, ""
	if b.series != "" && b.series == s.series {
		switch d := b.SeriesIndex - s.SeriesIndex; {
		case d > 0 && d <= 1:
			m, why = 10, "Next in "+b.Series+" after "+s.Title
		case d > 1:
			m, why = 1.5, "Later in "+b.Series
		default:
			m, why = 2, "Also in "+b.Series
		}
	}
	if b.author != "" && b.author == s.author {
		m += 3
		if why == "" {
			why = "More by " + firstAuthor(b.Author)
		}
	}
	if sim > 0.06 {
		m += 8 * sim
		if why == "" {
			why = "Like " + s.Title
		}
	}
	if m > 0 && b.Spice >= 0 && s.Spice >= 0 && b.Spice-s.Spice <= 1 && s.Spice-b.Spice <= 1 {
		m += 0.5 // a similar pepper level
	}
	return m, why
}

// dislike is how much a 👎 on s counts against book b, by the reason given
// in "Why not?": the author, series or pepper level rule those books out;
// "not my kind of story" drops books described alike. Without a reason it's
// a light nudge, so one 👎 doesn't outweigh a series someone is reading.
func dislike(b, book keyed, s store.SuggestSignal, sim float64) float64 {
	switch s.Reason {
	case "author":
		if b.author != "" && b.author == book.author {
			return ruledOut
		}
	case "series":
		if b.series != "" && b.series == book.series {
			return ruledOut
		}
	case "story": // the themes: books described alike
		return 15 * sim
	case "spicy":
		if b.Spice >= 0 && s.Spice >= 0 && b.Spice >= s.Spice {
			return ruledOut
		}
	case "", "notwant", "disliked": // weights -1 and -2
		m, _ := match(b, book, sim)
		return m * -s.Weight / 3
	}
	return 0
}

// diverse keeps the best n, with at most perSeries books from one series
// and perAuthor from one author.
func diverse(picks []Pick, n int) []Pick {
	series, authors := map[string]int{}, map[string]int{}
	out := make([]Pick, 0, n)
	for _, p := range picks {
		sk, ak := seriesKey(p.Book.Series), authorKey(p.Book.Author)
		if (sk != "" && series[sk] >= perSeries) || (ak != "" && authors[ak] >= perAuthor) {
			continue
		}
		series[sk]++
		authors[ak]++
		if out = append(out, p); len(out) == n {
			break
		}
	}
	return out
}

func text(b store.SuggestBook) string { return b.Title + " " + b.Series + " " + b.Description }

func seriesKey(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// authorKey is the first author's surname, as NovelCheck matches authors.
func authorKey(a string) string { return strings.TrimPrefix(store.NormKey("", a), "|") }

func firstAuthor(a string) string {
	first, _, _ := strings.Cut(a, " & ")
	return strings.TrimSpace(first)
}
