package api

import (
	"context"
	"fmt"

	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Some passages are too much for a small AI at once: a page of web addresses doesn't fit its context, or its answer is no
// use. The same question would get the same answer again, so it is asked about half the text, down to a hundred words or so.

// partNotes asks for the notes on one part, in halves where it must, and returns the model that answered. A half that can't
// be read costs the part: notes with a hole in them would hide what is missing.
func (s *Server) partNotes(ctx context.Context, ais []store.AIConfig, b *store.Book, system string, p deepread.Part) (got facts.Part, model string, err error) {
	user := fmt.Sprintf("Book: %s by %s\n%s\n\nPassage:\n%s", b.Title, b.Author, p.Label, p.Text)
	model, err = llm.Ask(llm.Whole(llm.WithSchema(ctx, facts.NotesSchema())), s.Store, ais, b.ID, system, user, func(out string) (e error) {
		got, e = facts.Parse(out, p.Text)
		return
	})
	first, second, ok := deepread.Halve(p)
	if !ok || !unusable(err) {
		return got, model, err
	}
	if got, _, err = s.partNotes(ctx, ais, b, system, first); err != nil {
		return got, "", err
	}
	rest, model, err := s.partNotes(ctx, ais, b, system, second)
	return got.Join(rest), model, err
}

// partThemes asks for the themes of one part, or of its first half where it must: the themes come from samples anyway.
func (s *Server) partThemes(ctx context.Context, ais []store.AIConfig, id int64, p deepread.Part) ([]string, error) {
	got, err := s.passageThemes(ctx, ais, id, p.Text)
	if first, _, ok := deepread.Halve(p); ok && unusable(err) {
		return s.partThemes(ctx, ais, id, first)
	}
	return got, err
}
