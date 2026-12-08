package main

import "github.com/zachcurry13/novelcheck/internal/facts"

// passageThemes is the app's two theme steps (internal/api/smartthemes.go) for one passage.
func passageThemes(ask func(schema map[string]any, system, user string) (string, error), passage string) ([]string, error) {
	out, err := ask(facts.AskSchema(), facts.AskSystem(), "Passage:\n"+passage)
	if err != nil {
		return nil, err
	}
	yes, err := facts.ParseAsk(out)
	if err != nil || len(yes) == 0 {
		return nil, err
	}
	if out, err = ask(facts.CheckSchema(yes), facts.CheckSystem, facts.CheckUser(passage, yes)); err != nil {
		return nil, err
	}
	return facts.ParseCheck(out, yes)
}
