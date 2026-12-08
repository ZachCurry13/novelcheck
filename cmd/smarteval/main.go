// smarteval measures what a model gets right when NovelCheck reads real books: themes (against known answers),
// main characters, title and author from the first pages, and false spice alarms. It uses the app's own reading
// code. Not part of the app: run by hand on Project Gutenberg EPUBs saved as <id>.epub.
//
//	go run ./cmd/smarteval -dir ./books -model qwen2.5:7b -ids 46,55
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/llm"
)

func main() {
	dir := flag.String("dir", ".", "folder with <id>.epub")
	model := flag.String("model", "qwen2.5:7b", "model")
	base := flag.String("url", "http://localhost:11434/v1", "OpenAI-style address")
	ids := flag.String("ids", "46,55,120,45,514,1342", "books to read, in order")
	spiceOnly := flag.Bool("spice-only", false, "only check for false spice alarms")
	every := flag.Int("spice-every", 5, "check spice on every Nth part")
	themesOnly := flag.Bool("themes-only", false, "only the theme passages: no recaps, characters or spice")
	dump := flag.String("dump", "", "also write each book's theme shares and the theme passages' recaps to this folder")
	flag.Parse()
	client := llm.New("openai", *base, "", true)
	askAs := func(schema map[string]any, system, user string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if schema != nil {
			ctx = llm.WithSchema(ctx, schema)
		}
		out, _, err := client.Complete(ctx, *model, system, user)
		return out, err
	}
	ask := func(system, user string) (string, error) { return askAs(nil, system, user) }
	if *spiceOnly {
		for _, id := range strings.Split(*ids, ",") {
			if sections, err := epub.Read(filepath.Join(*dir, id+".epub")); err == nil {
				tried, high := spice(sections, books[id], *every, ask)
				fmt.Printf("%s: spice alarms %d of %d parts checked\n", books[id].title, high, tried)
			}
		}
		return
	}
	for _, id := range strings.Split(*ids, ",") {
		t, path := books[id], filepath.Join(*dir, id+".epub")
		sections, err := epub.Read(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, id, err)
			continue
		}
		start := time.Now()
		fm, _ := epub.Front(path)
		out, err := ask(llm.IdentifySystem, llm.IdentifyUser(fm.Title, fm.Author, fm.Publisher, fm.TitlePage, fm.CopyrightPage, fm.Opening))
		got, perr := llm.ParseIdentity(out)
		fmt.Printf("== %s\nAI title %q author %q certain %v (title right %v, author right %v) err %v %v\n", t.title, got.Title, got.Author, got.Certain,
			strings.Contains(strings.ToLower(got.Title), strings.ToLower(strings.TrimPrefix(t.title, "The "))), strings.Contains(got.Author, t.author), err, perr)
		system := facts.System("English")
		parts := deepread.Split(sections, deepread.WordsToFit(4096, max(len(system), len(facts.AskSystem()))))
		sampled := facts.Sample(len(parts))
		var words []int
		var themes [][]string
		people := map[string]bool{}
		bad := 0
		var recaps []string
		whens := make([]string, len(parts))
		for i, p := range parts {
			if sampled[i] {
				found, err := passageThemes(askAs, p.Text)
				if err != nil {
					bad++
					fmt.Fprintln(os.Stderr, err)
				}
				words, themes = append(words, p.Words), append(themes, found)
				if *dump != "" {
					out, _ := ask(system, fmt.Sprintf("Book: %s\n%s\n\nPassage:\n%s", t.title, p.Label, p.Text))
					f, _ := facts.Parse(out, p.Text)
					recaps = append(recaps, f.Recap)
				}
			}
			if !*themesOnly {
				if out, err := ask(system, fmt.Sprintf("Book: %s\n%s\n\nPassage:\n%s", t.title, p.Label, p.Text)); err == nil {
					f, err := facts.Parse(out, p.Text)
					whens[i] = f.When
					if err != nil {
						bad++
					}
					for _, x := range f.People {
						people[strings.ToLower(x.Name)] = true
					}
				}
			}
			fmt.Fprintf(os.Stderr, "%s part %d/%d %s\n", id, i+1, len(parts), time.Since(start).Round(time.Second))
		}
		tried, high := 0, 0
		if !*themesOnly {
			tried, high = spice(sections, t, *every, ask)
		}
		shares := facts.Shares(words, themes)
		backdrop := facts.Backdrop(whens)
		clues := map[string]int{}
		for _, w := range whens {
			clues[w]++
		}
		fmt.Printf("set in: %v (clues %v of %d parts)\n", backdrop, clues, len(parts))
		for _, k := range backdrop {
			shares[k] = max(shares[k], facts.About)
		}
		var found []string
		for _, k := range facts.Keys() {
			if shares[k] > 0 {
				found = append(found, fmt.Sprintf("%s %.0f%%", k, shares[k]*100))
			}
		}
		if *dump != "" {
			raw, _ := json.Marshal(map[string]any{"title": t.title, "shares": shares, "set": backdrop, "matches": facts.Matches(words, themes, backdrop), "recaps": recaps, "about": t.about, "fine": fine[id], "not": t.not})
			_ = os.WriteFile(filepath.Join(*dump, id+".json"), raw, 0o600)
		}
		is := func(k string) bool { return facts.Level(k, shares[k]) == "about" }
		var missed, wrong []string
		for _, k := range t.about {
			if !is(k) {
				missed = append(missed, k)
			}
		}
		for _, k := range t.not {
			if is(k) {
				wrong = append(wrong, k)
			}
		}
		var about, unexpected []string
		for _, k := range facts.Keys() {
			if is(k) {
				about = append(about, k)
				if !slices.Contains(t.about, k) && !slices.Contains(fine[id], k) {
					unexpected = append(unexpected, k)
				}
			}
		}
		named := slices.DeleteFunc(slices.Clone(t.people), func(n string) bool {
			for p := range people {
				if strings.Contains(p, strings.ToLower(n)) {
					return false
				}
			}
			return true
		})
		fmt.Printf("parts %d (unusable %d), %s\nabout: %v\nall shares: %s\nexpected found %d/%d (missed %v)\nrightly absent %d/%d (wrongly in %v)\nthemes claimed %d, neither expected nor fair %v\ncharacters %d/%d\nspice alarms %d of %d parts checked\n",
			len(parts), bad, time.Since(start).Round(time.Minute), about, strings.Join(found, ", "), len(t.about)-len(missed), len(t.about), missed,
			len(t.not)-len(wrong), len(t.not), wrong, len(about), unexpected, len(named), len(t.people), high, tried)
	}
}
