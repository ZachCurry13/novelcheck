package facts

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/challenge"
)

// A theme is what a book is about when it is part of at least About of the book; between Some and About the book has
// some of it; less is a passing mention and doesn't count. Tropes show up in fewer parts, so TropeShare is enough.
const (
	About      = 0.40
	Some       = 0.10
	TropeShare = 0.15
)

// Person is someone in a part of a book.
type Person struct {
	Name string `json:"name"`
	Who  string `json:"who"`
}

// UnmarshalJSON also takes a bare name ("Mira"), which small models often give instead of {"name", "who"}. Anything else (a
// number, a list) becomes a person without a name, which Parse leaves out: it must not cost the rest of the answer.
func (p *Person) UnmarshalJSON(b []byte) error {
	var name string
	if json.Unmarshal(b, &name) == nil {
		*p = Person{Name: name}
		return nil
	}
	type plain Person
	_ = json.Unmarshal(b, (*plain)(p))
	return nil
}

// tagList is the AI's list of heavy scenes; one word (or "sex, violence") without the list around it counts too. Any other
// form is no answer at all: a heavy scene must not go missing without a word.
type tagList []string

func (l *tagList) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		*l = strings.Split(one, ",")
		return nil
	}
	if json.Unmarshal(b, (*[]string)(l)) != nil {
		return errors.New("unclear heavy scenes") // not the decoder's own error, which Parse forgives
	}
	return nil
}

// Part is what the AI found reading one part (its themes are read separately, see themes.go).
type Part struct {
	Recap  string   `json:"recap"`
	People []Person `json:"people"`
	Themes []string `json:"themes"`
	Heavy  []string `json:"heavy"` // sex, violence, death, abuse, self_harm
	When   string   `json:"-"`     // the holiday or season it is in the story, with proof on the page (see when.go)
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
 "heavy": ["any of: sex, violence, death, abuse, self_harm"],
 "when": {"key": "the holiday or season it is in the story right now: ` + strings.Join(Calendar, ", ") + `, or none", "clue": "5 to 15 words copied exactly from the passage that show it: decorations, weather, the date"}}
For "heavy", only what happens on the page in this passage.
List only people who appear or are important here (at most 6).`
}

// NotesSchema is the notes' shape for an AI that can be held to it, in the instruction's order and with room for all that
// Parse keeps: without limits a small model can go on listing the people of a crowded passage until its answer is cut off.
// Heavy scenes and seasons are any short words, not a list to choose from: held to the five heavy keys, a small model that
// means "panic" says "abuse". Parse drops the words it doesn't know.
func NotesSchema() json.RawMessage {
	return json.RawMessage(`{"type": "object", "required": ["recap", "people", "heavy", "when"], "properties": {
"recap": {"type": "string", "maxLength": 600},
"people": {"type": "array", "maxItems": 6, "items": {"type": "object", "required": ["name", "who"], "properties": {
	"name": {"type": "string", "maxLength": 60}, "who": {"type": "string", "maxLength": 100}}}},
"heavy": {"type": "array", "maxItems": 10, "items": {"type": "string", "maxLength": 30}},
"when": {"type": "object", "required": ["key", "clue"], "properties": {
	"key": {"type": "string", "maxLength": 30}, "clue": {"type": "string", "maxLength": 160}}}}}`)
}

// Join is the notes on two halves of a passage as one, with no more people than any other passage has: the list of a book's
// source notes would fill its who's who.
func (p Part) Join(q Part) Part {
	p.Recap += " " + q.Recap
	for _, x := range q.People {
		if len(p.People) < 6 && !slices.ContainsFunc(p.People, func(o Person) bool { return o.Name == x.Name }) {
			p.People = append(p.People, x)
		}
	}
	p.Heavy = known(append(p.Heavy, q.Heavy...), func(string) bool { return true })
	p.When = cmp.Or(p.When, q.When)
	return p
}

// Parse reads the AI's notes on a passage, keeping only characters whose name is in it.
func Parse(out, passage string) (Part, error) {
	a, z := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if a < 0 || z <= a {
		return Part{}, errors.New("no JSON")
	}
	var raw struct {
		Recap  string   `json:"recap"`
		People []Person `json:"people"`
		Heavy  tagList  `json:"heavy"`
		When   struct {
			Key  string `json:"key"`
			Clue string `json:"clue"`
		} `json:"when"`
	}
	var odd *json.UnmarshalTypeError // a number where the list of people should be, say: that field stays empty, the others count
	if err := json.Unmarshal([]byte(out[a:z+1]), &raw); err != nil && !errors.As(err, &odd) {
		return Part{}, err
	}
	p := Part{Recap: raw.Recap, People: raw.People, Heavy: raw.Heavy}
	if k := strings.ToLower(strings.TrimSpace(raw.When.Key)); isCalendar(k) && challenge.QuoteIn(raw.When.Clue, []string{passage}) {
		p.When = k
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
			out[strings.TrimSuffix(k, Minor)] += float64(words[i]) / float64(total)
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
