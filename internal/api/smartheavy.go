package api

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"math"
	"slices"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Heavy scenes are looked for when a book has been read, with questions of their own (see facts.FindSystem). It takes about
// as long as the reading did.

// smartNext is what to do next, and with which book: read it, or look through it for heavy scenes. The books on a Nightstand
// are looked through as soon as they are read, the others when there is nothing left to read. nil: nothing to do.
func (s *Server) smartNext() (do func(context.Context, int64, []store.AIConfig, int) (int, error), id int64) {
	check, soon, left := s.Store.NextToCheck()
	read, more := s.Store.NextToRead()
	switch {
	case left && (soon || !more):
		return s.smartCheckBook, check
	case more:
		return s.smartReadBook, read
	}
	return nil, 0
}

// smartCheckBook looks through a read book for heavy scenes, part by part. An error and leave mean the same as for
// smartReadBook. What the AI has no usable answer for is noted, so that the book's page can say it, and the rest is still
// looked through, unless that happens in more than a quarter of the book: then it is left for the next start.
func (s *Server) smartCheckBook(ctx context.Context, id int64, ais []store.AIConfig, leave int) (int, error) {
	b, _, sections, err := s.smartText(id)
	if err != nil || len(sections) == 0 {
		return 0, err
	}
	body, _, _ := epub.TrimBackMatter(sections) // versions before 2.1.104 also read the sample of another book after it
	var words []string
	for _, sc := range body {
		words = append(words, strings.Fields(sc.Text)...)
	}
	total := float64(epub.Words(sections))
	place := func(at float64) int { return min(int(math.Round(at*total)), len(words)) }
	parts, bad := s.Store.BookParts(id), 0
	for i, p := range parts {
		if p.Recap == "" || p.Checked != "" {
			continue
		}
		smartStatus("Checking “"+b.Title+"” for heavy scenes", i, len(parts), "")
		var found []string
		var why error
		checked, from := store.Yes, place(p.From)
		for _, to := range facts.Pieces(words, from, max(from, place(p.To))) {
			got, err := s.heavyScenes(ctx, ais, b, p.Label, words, from, to)
			from = to
			if found = append(found, got...); err == nil {
				continue
			}
			if why = err; unusable(err) {
				checked = store.NoUse
			} else if i == leave && answered(err) {
				checked = store.NoAnswer
				break // the same router may keep the server from the AI for a while now
			} else {
				return i, err
			}
		}
		slices.Sort(found)
		if err := s.Store.SaveHeavy(id, p.Idx, strings.Join(slices.Compact(found), ","), checked); err != nil {
			return i, err
		}
		if checked != store.Yes {
			log.Printf("smart library: book %d, part %d of %d: not all of it could be checked for heavy scenes (%s): %.250s", id, i+1, len(parts), checked, why)
			if bad++; bad > max(2, len(parts)/4) {
				s.Store.FactsError(id, fmt.Sprintf("no usable answer about heavy scenes in %d of %d parts", bad, len(parts)))
				return 0, nil
			}
		}
		if !s.Store.SettingBool(store.KeySmartRead) {
			return 0, nil // switched off: what was looked through so far is kept
		}
	}
	return 0, nil
}

// heavyPlace is where in a book something heavy is. It doesn't say what happens there, so it is safe to show ahead.
type heavyPlace struct {
	From float64  `json:"from"`
	To   float64  `json:"to"`
	What []string `json:"what"`
}

// heavyPlaces are the places of a book's heavy scenes, and of what couldn't be read or checked, and how far the book was
// looked through (0: not yet, 1: to the end).
func heavyPlaces(parts []store.BookPart) ([]heavyPlace, float64) {
	places, checkedTo := []heavyPlace{}, 1.0
	for _, p := range parts {
		var what []string
		switch {
		case p.Why == store.NotTheBook:
			what = []string{"what looks like a sample of another book (not checked)"}
		case p.Recap == "":
			what = []string{"a part the AI couldn't read"}
		case p.Checked == "": // an older version may have put something there: it was wrong too often to show
			checkedTo = min(checkedTo, p.From)
		default:
			for _, k := range splitList(p.Heavy) {
				what = append(what, facts.HeavyLabel(k))
			}
			if p.Checked != store.Yes {
				what = append(what, "a part the AI couldn't check")
			}
		}
		if len(what) > 0 {
			places = append(places, heavyPlace{p.From, p.To, what})
		}
	}
	return places, checkedTo
}

// heavyScenes are the heavy scenes in words[from:to] of a book: where the AI says there is one, a second question about just
// that place decides. Without a usable answer the first question is asked about halves, as for the notes.
func (s *Server) heavyScenes(ctx context.Context, ais []store.AIConfig, b *store.Book, label string, words []string, from, to int) ([]string, error) {
	if from == to {
		return nil, nil
	}
	text := strings.Join(words[from:to], " ")
	user := fmt.Sprintf("Book: %s by %s\n%s\n\nPassage:\n%s", b.Title, b.Author, label, text)
	var marks []facts.Mark
	_, err := llm.Ask(llm.Whole(llm.WithSchema(ctx, facts.FindSchema())), s.Store, ais, b.ID, facts.FindSystem, user, func(out string) (e error) {
		marks, e = facts.ParseFind(out)
		return
	})
	if first, _, ok := deepread.Halve(deepread.Part{Text: text}); ok && unusable(err) {
		found, err := s.heavyScenes(ctx, ais, b, label, words, from, from+first.Words)
		if err != nil {
			return found, err
		}
		more, err := s.heavyScenes(ctx, ais, b, label, words, from+first.Words, to)
		return append(found, more...), err
	}
	if err != nil {
		return nil, err
	}
	var found []string
	looks := map[string][]string{} // two kinds often name the same place
	for _, m := range marks {
		at := cmp.Or(facts.Around(words, from, to, m.Quote), text)
		if _, done := looks[at]; !done {
			if _, err := llm.Ask(llm.WithSchema(ctx, facts.LookSchema()), s.Store, ais, b.ID, facts.LookSystem(), "Passage:\n"+at, func(out string) (e error) {
				looks[at], e = facts.ParseLook(out)
				return
			}); err != nil && !unusable(err) {
				return found, err
			}
		}
		found = append(found, facts.Settled(m.Key, looks[at])...)
	}
	return found, nil
}
