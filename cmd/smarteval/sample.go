package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/facts"
)

// sample saves n evenly spread passages per book and, apart from them, the model's raw answer and what the app kept,
// so a second reader can tag the passages without seeing the answers.
func sample(dir, out string, ids []string, n int, ask func(system, user string) (string, error)) {
	var passages, answers strings.Builder
	system := facts.System("English")
	for _, id := range ids {
		sections, err := epub.Read(filepath.Join(dir, id+".epub"))
		if err != nil {
			fmt.Fprintln(os.Stderr, id, err)
			continue
		}
		parts := deepread.Split(sections, deepread.WordsToFit(4096, len(system)))
		for k := range n {
			p := parts[(2*k+1)*len(parts)/(2*n)]
			name := fmt.Sprintf("%s-%d", id, k+1)
			fmt.Fprintf(&passages, "\n##### %s (%s)\n%s\n", name, books[id].title, p.Text)
			raw, err := ask(system, fmt.Sprintf("Book: %s\n%s\n\nPassage:\n%s", books[id].title, p.Label, p.Text))
			kept, perr := facts.Parse(raw, p.Text)
			fmt.Fprintf(&answers, "\n##### %s kept=%v err=%v %v\n%s\n", name, kept.Themes, err, perr, raw)
		}
	}
	_ = os.WriteFile(filepath.Join(out, "passages.txt"), []byte(passages.String()), 0o600)
	_ = os.WriteFile(filepath.Join(out, "answers.txt"), []byte(answers.String()), 0o600)
}
