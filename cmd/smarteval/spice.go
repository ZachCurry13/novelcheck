package main

import (
	"fmt"

	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/llm"
)

// spice asks the Deep Scan question about every Nth part, sized as the app sizes them (its instructions are long, so
// its parts are much smaller than the smart library's). These classics should never reach 2 peppers.
func spice(sections []epub.Section, t truth, every int, ask func(system, user string) (string, error)) (tried, high int) {
	system := llm.DeepPartSystem(nil)
	parts := deepread.Split(sections, deepread.WordsToFit(4096, len(system)))
	for i := 0; i < len(parts); i += every * 3 {
		out, err := ask(system, llm.DeepPartUser(t.title, t.author, parts[i].Label, i+1, len(parts), parts[i].Text))
		if err != nil {
			fmt.Println("  spice check failed:", err)
			continue
		}
		r, err := llm.ParsePart(out)
		if err != nil {
			fmt.Println("  spice answer unusable:", err)
			continue
		}
		tried++
		if r.Level >= 2 {
			high++
			fmt.Printf("  spice %d at %s: %s\n", r.Level, parts[i].Label, r.Evidence)
		}
	}
	return tried, high
}
