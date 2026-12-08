package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/facts"
)

// review is the app's final review (internal/api/smartreview.go), with the file's subject headings only.
func review(ask func(schema map[string]any, system, user string) (string, error), path string, recaps []string, shares map[string]float64) error {
	subjects := epub.Subjects(path)
	if len(subjects) == 0 {
		return nil
	}
	var said [2][]string
	for i, notes := range [][]string{nil, recaps} {
		out, err := ask(facts.AskSchema(), facts.ReviewSystem, facts.ReviewUser(subjects, notes, shares))
		if err == nil {
			said[i], err = facts.ParseAsk(out)
		}
		if err != nil {
			return err
		}
	}
	facts.Vote(shares, said[0], said[1])
	return nil
}

// scoreThemes prints how the book's themes compare with the known answers.
func scoreThemes(t truth, id string, shares map[string]float64) {
	is := func(k string) bool { return facts.Level(k, shares[k]) == "about" }
	missed := slices.DeleteFunc(slices.Clone(t.about), is)
	wrong := slices.DeleteFunc(slices.Clone(t.not), func(k string) bool { return !is(k) })
	var about, unexpected []string
	for _, k := range facts.Keys() {
		if is(k) {
			about = append(about, k)
			if !slices.Contains(t.about, k) && !slices.Contains(fine[id], k) {
				unexpected = append(unexpected, k)
			}
		}
	}
	fmt.Printf("about: %v\nexpected found %d/%d (missed %v)\nrightly absent %d/%d (wrongly in %v)\nthemes claimed %d, neither expected nor fair %v\n",
		about, len(t.about)-len(missed), len(t.about), missed, len(t.not)-len(wrong), len(t.not), wrong, len(about), unexpected)
}

// replay runs only the final review on a -dump file from an earlier read.
func replay(ask func(schema map[string]any, system, user string) (string, error), dump, epubPath, id string) {
	var d struct {
		Shares map[string]float64 `json:"shares"`
		Recaps []string           `json:"recaps"`
	}
	raw, err := os.ReadFile(dump)
	if err == nil {
		err = json.Unmarshal(raw, &d)
	}
	if err == nil {
		err = review(ask, epubPath, d.Recaps, d.Shares)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, id, err)
		return
	}
	fmt.Println("== " + books[id].title)
	scoreThemes(books[id], id, d.Shares)
}
