package facts

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/challenge"
)

// A theme is what a book is about when it is part of at least About of the book; between Some and About the book has
// some of it; less is a passing mention and doesn't count. Tropes show up in fewer parts, so TropeShare is enough.
const (
	About      = 0.25
	Some       = 0.10
	TropeShare = 0.12
)

// Person is someone in a part of a book.
type Person struct {
	Name string `json:"name"`
	Who  string `json:"who"`
}

// Part is what the AI found reading one part.
type Part struct {
	Recap  string   `json:"recap"`
	People []Person `json:"people"`
	Themes []string `json:"themes"`
	Heavy  []string `json:"heavy"` // sex, violence, death, abuse, self_harm
}

var heavyKeys = map[string]string{"sex": "a sex scene", "violence": "violence", "death": "a death", "abuse": "abuse", "self_harm": "self-harm or suicide"}

// HeavyLabel is a heavy key in plain words.
func HeavyLabel(k string) string { return heavyKeys[k] }

// System is the instruction for reading one part.
func System(lang string) string {
	return `You are making notes on one passage of a book for a family library. Write in ` + lang + `.
Reply with JSON only:
{"recap": "2 or 3 plain sentences on what happens in this passage, naming who does it. No opinions.",
 "people": [{"name": "name as used in the book", "who": "under 12 words: who they are, as known by this passage"}],
 "themes": [{"key": "a key from the list below", "quote": "5 to 20 words copied exactly from the passage that show it"}],
 "heavy": ["any of: sex, violence, death, abuse, self_harm"]}
For "themes", pick a key ONLY when it is a real part of what happens in this passage: the setting, the occasion or what the scene is about.
A word mentioned in passing, a memory, a comparison or a plan for later is NOT enough. Most passages have only a few.
A theme without a quote copied word for word from the passage is thrown away.
For "heavy", only what happens on the page in this passage.
List only people who appear or are important here (at most 6).
Theme keys: ` + strings.Join(Keys(), ", ")
}

// Parse reads the AI's answer about a passage, keeping only what the passage itself bears out: known theme keys
// with a real quote, and characters whose name is in it.
func Parse(out, passage string) (Part, error) {
	a, z := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if a < 0 || z <= a {
		return Part{}, errors.New("no JSON")
	}
	var raw struct {
		Recap  string   `json:"recap"`
		People []Person `json:"people"`
		Themes []struct {
			Key   string `json:"key"`
			Quote string `json:"quote"`
		} `json:"themes"`
		Heavy []string `json:"heavy"`
	}
	if err := json.Unmarshal([]byte(out[a:z+1]), &raw); err != nil {
		return Part{}, err
	}
	p := Part{Recap: raw.Recap, People: raw.People, Heavy: raw.Heavy}
	for _, t := range raw.Themes {
		if challenge.QuoteIn(t.Quote, []string{passage}) { // no real words from the passage, no theme
			p.Themes = append(p.Themes, t.Key)
		}
	}
	if p.Recap = strings.TrimSpace(p.Recap); p.Recap == "" {
		return Part{}, errors.New("no recap")
	}
	p.Recap = clip(p.Recap, 600)
	people := p.People[:0]
	for _, x := range p.People {
		if x.Name = clip(strings.TrimSpace(x.Name), 60); x.Name != "" && len(people) < 6 && named(passage, x.Name) {
			x.Who = clip(strings.TrimSpace(x.Who), 100)
			people = append(people, x)
		}
	}
	p.People = people
	p.Themes = known(p.Themes, func(k string) bool { return Label(k) != "" })
	p.Heavy = known(p.Heavy, func(k string) bool { return heavyKeys[k] != "" })
	return p, nil
}

// named: some word of the name ("Mr. Darcy": Darcy) is in the passage.
func named(passage, name string) bool {
	low := strings.ToLower(passage)
	for _, w := range strings.Fields(strings.ToLower(name)) {
		if len(w) >= 3 && w != "the" && w != "mr." && w != "mrs." && strings.Contains(low, strings.Trim(w, `.,'"`)) {
			return true
		}
	}
	return false
}

func known(list []string, ok func(string) bool) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, k := range list {
		if k = strings.ToLower(strings.TrimSpace(k)); ok(k) && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// Shares is how much of the book (by words) each theme is part of, from the parts' themes and word counts.
func Shares(words []int, themes [][]string) map[string]float64 {
	total := 0
	for _, w := range words {
		total += w
	}
	out := map[string]float64{}
	if total == 0 {
		return out
	}
	for i, list := range themes {
		for _, k := range list {
			out[k] += float64(words[i]) / float64(total)
		}
	}
	return out
}

// Level says what a share of a theme means: "about", "some" or "" (a passing thing).
func Level(key string, share float64) string {
	for _, t := range Themes {
		if t.Key == key && t.Group == "Tropes" {
			if share >= TropeShare {
				return "about"
			}
			return ""
		}
	}
	switch {
	case share >= About:
		return "about"
	case share >= Some:
		return "some"
	}
	return ""
}
