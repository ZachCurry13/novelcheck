package api

import (
	"context"

	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// passageThemes reads one passage's themes in two steps (see facts.AskSystem).
func (s *Server) passageThemes(ctx context.Context, ais []store.AIConfig, id int64, passage string) ([]string, error) {
	ais = themeModels(ais)
	var yes []string
	if _, err := llm.Ask(llm.Whole(llm.WithSchema(ctx, facts.AskSchema())), s.Store, ais, id, facts.AskSystem(), "Passage:\n"+passage, func(out string) (e error) {
		yes, e = facts.ParseAsk(out)
		return
	}); err != nil || len(yes) == 0 {
		return nil, err
	}
	var kept []string
	_, err := llm.Ask(llm.Whole(llm.WithSchema(ctx, facts.CheckSchema(yes))), s.Store, ais, id, facts.CheckSystem, facts.CheckUser(passage, yes), func(out string) (e error) {
		kept, e = facts.ParseCheck(out, yes)
		return
	})
	return kept, err
}
