// smarteval measures what a model gets right when NovelCheck reads real books: themes (against known answers),
// main characters, title and author from the first pages, and false spice alarms. It uses the app's own reading
// code. Not part of the app: run by hand on Project Gutenberg EPUBs saved as <id>.epub.
//
//	go run ./cmd/smarteval -dir ./books -model qwen2.5:7b -ids 46,55
package main

import (
	"context"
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

type truth struct {
	title, author      string
	about, not, people []string
}

// Known answers for well-known books. Themes not listed either way are shown but not scored.
var books = map[string]truth{
	"46":   {"A Christmas Carol", "Dickens", []string{"christmas", "winter"}, []string{"halloween", "summer", "school", "sea", "space", "wedding", "sports"}, []string{"Scrooge", "Marley", "Cratchit", "Fred"}},
	"55":   {"The Wonderful Wizard of Oz", "Baum", []string{"fantasy_world", "adventure", "friendship", "magic", "quest"}, []string{"christmas", "school", "wedding", "winter", "sports", "space", "war"}, []string{"Dorothy", "Scarecrow", "Woodman", "Lion"}},
	"120":  {"Treasure Island", "Stevenson", []string{"sea", "adventure"}, []string{"christmas", "school", "wedding", "magic", "space", "sports", "college"}, []string{"Jim", "Silver", "Livesey", "Smollett"}},
	"45":   {"Anne of Green Gables", "Montgomery", []string{"school", "friendship", "countryside"}, []string{"christmas", "sea", "war", "space", "magic", "halloween"}, []string{"Anne", "Marilla", "Matthew", "Diana"}},
	"514":  {"Little Women", "Alcott", []string{"family"}, []string{"christmas", "sea", "space", "war", "magic", "sports", "halloween"}, []string{"Jo", "Meg", "Beth", "Amy", "Laurie"}},
	"1342": {"Pride and Prejudice", "Austen", []string{"family", "wedding"}, []string{"christmas", "war", "magic", "sea", "space", "school", "sports"}, []string{"Elizabeth", "Darcy", "Bingley", "Jane"}},
}

func main() {
	dir := flag.String("dir", ".", "folder with <id>.epub")
	model := flag.String("model", "qwen2.5:7b", "model")
	base := flag.String("url", "http://localhost:11434/v1", "OpenAI-style address")
	ids := flag.String("ids", "46,55,120,45,514,1342", "books to read, in order")
	spiceOnly := flag.Bool("spice-only", false, "only check for false spice alarms")
	every := flag.Int("spice-every", 5, "check spice on every Nth part")
	sampleTo := flag.String("sample", "", "only save 5 passages per book and the answers to this folder")
	flag.Parse()
	client := llm.New("openai", *base, "", true)
	ask := func(system, user string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		out, _, err := client.Complete(ctx, *model, system, user)
		return out, err
	}
	if *spiceOnly {
		for _, id := range strings.Split(*ids, ",") {
			if sections, err := epub.Read(filepath.Join(*dir, id+".epub")); err == nil {
				tried, high := spice(sections, books[id], *every, ask)
				fmt.Printf("%s: spice alarms %d of %d parts checked\n", books[id].title, high, tried)
			}
		}
		return
	}
	if *sampleTo != "" {
		sample(*dir, *sampleTo, strings.Split(*ids, ","), 5, ask)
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
		parts := deepread.Split(sections, deepread.WordsToFit(4096, len(system)))
		words, themes := make([]int, len(parts)), make([][]string, len(parts))
		people := map[string]bool{}
		bad := 0
		for i, p := range parts {
			words[i] = p.Words
			var f facts.Part
			ok := false
			for try := 0; try < 2 && !ok; try++ {
				if out, err := ask(system, fmt.Sprintf("Book: %s\n%s\n\nPassage:\n%s", t.title, p.Label, p.Text)); err == nil {
					if f, err = facts.Parse(out, p.Text); err == nil {
						ok = true
					}
				}
			}
			if !ok {
				bad++
			}
			themes[i] = f.Themes
			for _, x := range f.People {
				people[strings.ToLower(x.Name)] = true
			}
			fmt.Fprintf(os.Stderr, "%s part %d/%d %s\n", id, i+1, len(parts), time.Since(start).Round(time.Second))
		}
		tried, high := spice(sections, t, *every, ask)
		shares := facts.Shares(words, themes)
		var found []string
		for _, k := range facts.Keys() {
			if shares[k] > 0 {
				found = append(found, fmt.Sprintf("%s %.0f%%", k, shares[k]*100))
			}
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
		var about []string
		for _, k := range facts.Keys() {
			if is(k) {
				about = append(about, k)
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
		fmt.Printf("parts %d (unusable %d), %s\nabout: %v\nall shares: %s\nexpected found %d/%d (missed %v)\nrightly absent %d/%d (wrongly in %v)\ncharacters %d/%d\nspice alarms %d of %d parts checked\n",
			len(parts), bad, time.Since(start).Round(time.Minute), about, strings.Join(found, ", "), len(t.about)-len(missed), len(t.about), missed,
			len(t.not)-len(wrong), len(t.not), wrong, len(named), len(t.people), high, tried)
	}
}
