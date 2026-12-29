package api

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/zachcurry13/novelcheck/internal/enrich"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Box sets by themselves: NovelCheck finds out what a box set holds (boxcontents.go) and, when it is sure, splits it into its
// books: sure means the title says how many books are inside, that many were found, and (when the AI named them) each one is a
// real book by that author. Anything less is only filled in for a parent to confirm. A split can be undone.
// It runs with the same switch as reading the first pages of unsure books ("Identify books").

const boxTried = 7 * 24 * time.Hour // a box set that could not be settled is looked at again after a week

// BoxLoop looks at waiting box sets every half hour.
func (s *Server) BoxLoop(ctx context.Context) {
	s.reopenLostSets()
	t := time.NewTicker(30 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if s.identifyOn() {
				s.boxOnce(ctx, 4)
			}
		}
	}
}

// reopenLostSets puts split sets back in line, once, that have fewer books than were split out of them: up to 2.1.110 every
// clean-up of the library deleted the books a split had made, while the set itself stayed hidden.
func (s *Server) reopenLostSets() {
	const done = "box_sets_reopened"
	if s.Store.Setting(done) != "" {
		return
	}
	list, err := s.Store.BoxSets()
	if err != nil {
		return
	}
	n := 0
	for _, b := range list {
		have := len(b.Members)
		lost := have < max(2, len(b.Proposal), boxCount(cmp.Or(b.Full, b.Title))) || int(b.Members[have-1].Number) > have
		if b.State == "split" && lost && s.Store.ReopenBoxSet(b.BookID) == nil {
			n++
		}
		_ = s.Store.SetSetting(fmt.Sprintf("box_auto_%d", b.BookID), "") // looked at again soon: there is more to ask than before
	}
	_ = s.Store.SetSetting(done, time.Now().UTC().Format(time.RFC3339))
	if n > 0 {
		log.Printf("box sets: %d had lost books they were split into, and are read again", n)
		s.Store.NotifyRoutine("box-reopened", fmt.Sprintf("%d split box set%s had lost books to a clean-up. They are in the Library again and get split anew; what isn't sure waits for you.", n, map[bool]string{true: "", false: "s"}[n == 1]), "#/admin?tab=cleanup")
	}
}

// boxOnce settles up to limit waiting box sets and says how many it split.
func (s *Server) boxOnce(ctx context.Context, limit int) int {
	if _, err := s.Store.FindBoxSets(); err != nil {
		return 0
	}
	list, err := s.Store.BoxSets()
	if err != nil {
		return 0
	}
	split, filled, tried := 0, 0, 0
	for _, box := range list {
		if box.State != "found" || tried >= limit || ctx.Err() != nil {
			continue
		}
		key := fmt.Sprintf("box_auto_%d", box.BookID)
		if at, err := time.Parse(time.RFC3339, s.Store.Setting(key)); err == nil && time.Since(at) < boxTried {
			continue
		}
		tried++
		_ = s.Store.SetSetting(key, time.Now().UTC().Format(time.RFC3339))
		entries, from, _ := s.boxContents(ctx, box)
		if len(entries) < 2 {
			continue
		}
		if n := boxCount(cmp.Or(box.Full, box.Title)); n == len(entries) && (from != "ai" || s.boxTitlesReal(ctx, entries, box.Author)) {
			if unrated, err := s.Store.SplitBox(box.BookID, entries, "automatic"); err == nil {
				if len(unrated) > 0 && s.Worker != nil {
					s.Worker.Enqueue(true, unrated...)
				}
				split++
				s.Store.NotifyRoutine("box-split", fmt.Sprintf("Split “%s” into its %d books by itself. Undo it under Admin → Library → Box sets if it is wrong.", box.Title, len(entries)), "#/admin?tab=cleanup")
				continue
			}
		}
		if err := s.Store.SetBoxProposal(box.BookID, entries); err == nil {
			filled++ // not sure enough to split: what it found is filled in for a parent to confirm
		}
	}
	if filled > 0 {
		s.Store.NotifyRoutine("box-filled", fmt.Sprintf("%d box set%s read; the books inside are filled in for you to confirm.", filled, map[bool]string{true: "", false: "s"}[filled == 1]), "#/admin?tab=cleanup")
	}
	return split
}

// boxTitlesReal says whether every title is a real book by this author (one NovelCheck has, or Open Library knows).
func (s *Server) boxTitlesReal(ctx context.Context, entries []store.BoxEntry, author string) bool {
	for _, e := range entries {
		if !s.realBook(ctx, enrich.Found{Title: e.Title, Author: author}) {
			return false
		}
	}
	return true
}
