package api

import (
	"context"
	"log"
	"time"

	"github.com/zachcurry13/novelcheck/internal/epub"
)

// StoryEndLoop finds out where the story ends in the books people are past half of, so that a novella followed by chapters of
// the next book counts as read when its story is. Each file is read once; a check that finds nothing new asks only the database.
func (s *Server) StoryEndLoop(ctx context.Context) {
	for wait := time.Minute; ; wait = 10 * time.Minute {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		s.FindStoryEnds(ctx)
	}
}

// FindStoryEnds is one round of StoryEndLoop.
func (s *Server) FindStoryEnds(ctx context.Context) {
	found := 0
	for _, b := range s.Store.StoryEndsToFind() {
		if ctx.Err() != nil {
			return
		}
		part := 1.0
		if path, ok := s.Deep.EPUBFor(b.BookID); ok {
			if sections, err := epub.Read(path); err == nil {
				if _, _, cut := epub.TrimBackMatter(sections); cut > 0 {
					part = 1 - float64(cut)/float64(epub.Words(sections))
					found++
				}
			}
		}
		s.Store.SaveStoryEnd(b, part)
	}
	if found == 0 {
		return
	}
	n := s.Store.FinishAtStoryEnds()
	log.Printf("story ends: %d books have a sample or the like after the story; %d on a Nightstand were read to there", found, n)
	s.rcache.bump()
}
