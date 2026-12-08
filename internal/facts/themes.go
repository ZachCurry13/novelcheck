package facts

import (
	"encoding/json"
	"errors"
	"strings"
)

// Themes are read in two steps, from passages spread over the book: first a yes or no for every theme, then a stricter
// second look at each yes. Measured with cmd/smarteval; one pass named far too many themes that weren't there.

// ThemeSamples is how many passages of a book are looked at for themes.
const ThemeSamples = 12

// Sample says which of n parts are looked at for themes: all of them, or ThemeSamples spread evenly.
func Sample(n int) map[int]bool {
	out := map[int]bool{}
	k := min(n, ThemeSamples)
	for i := range k {
		out[(2*i+1)*n/(2*k)] = true
	}
	return out
}

// AskSystem is the first step: yes or no for every theme.
func AskSystem() string {
	var b strings.Builder
	b.WriteString(`You are tagging one passage of a novel for a family library. For EVERY key below answer true or false.
True only if it is a real part of what happens in this passage: where it happens, the occasion, or what the people are doing and caring about.
A word mentioned in passing, a memory, a comparison or a plan for later is false.
Reply with JSON only: one object with every key, each true or false.
Keys:
`)
	for _, t := range Themes {
		b.WriteString(t.Key + ": " + t.Label + "\n")
	}
	return b.String()
}

// CheckSystem is the second step.
const CheckSystem = `You check theme tags on one passage of a novel. For each suggested theme answer exactly one of:
"main"  - the passage is largely about it, or takes place in it
"minor" - it is there, but only a small part of the passage
"no"    - it is not really there (a word, a memory, a comparison or a plan is "no")
Be strict: many suggestions are wrong or minor. Reply with JSON only, one entry per theme.`

// CheckUser lists the first step's themes with the passage.
func CheckUser(passage string, keys []string) string {
	var b strings.Builder
	b.WriteString("Passage:\n" + passage + "\n\nSuggested themes:\n")
	for _, k := range keys {
		b.WriteString(k + ": " + Label(k) + "\n")
	}
	return b.String()
}

// schema is a JSON shape with one entry, of the given kind, for every key.
func schema(keys []string, kind map[string]any) map[string]any {
	props := map[string]any{}
	for _, k := range keys {
		props[k] = kind
	}
	return map[string]any{"type": "object", "properties": props, "required": keys}
}

// AskSchema and CheckSchema hold the AI to the answer's shape, where the server can.
func AskSchema() map[string]any { return schema(Keys(), map[string]any{"type": "boolean"}) }

func CheckSchema(keys []string) map[string]any {
	return schema(keys, map[string]any{"type": "string", "enum": []string{"main", "minor", "no"}})
}

func object(out string) (map[string]any, error) {
	a, z := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if a < 0 || z <= a {
		return nil, errors.New("no JSON")
	}
	var m map[string]any
	return m, json.Unmarshal([]byte(out[a:z+1]), &m)
}

// ParseAsk is the themes the first step said yes to, in the list's order.
func ParseAsk(out string) ([]string, error) {
	m, err := object(out)
	if err != nil {
		return nil, err
	}
	yes, known := []string{}, 0
	for _, k := range Keys() {
		v, ok := m[k].(bool)
		if ok {
			known++
		}
		if v {
			yes = append(yes, k)
		}
	}
	if known < len(Themes)/2 {
		return nil, errors.New("most themes got no yes or no")
	}
	return yes, nil
}

// ParseCheck keeps the asked themes the second step found there: "main", or "minor" marked with Minor.
func ParseCheck(out string, keys []string) ([]string, error) {
	m, err := object(out)
	if err != nil {
		return nil, err
	}
	kept, answered := []string{}, 0
	for _, k := range keys {
		v, _ := m[k].(string)
		switch strings.ToLower(v) {
		case "main":
			kept = append(kept, k)
			answered++
		case "minor":
			kept = append(kept, k+Minor)
			answered++
		case "no":
			answered++
		}
	}
	if answered == 0 {
		return nil, errors.New("no theme was judged")
	}
	return kept, nil
}
