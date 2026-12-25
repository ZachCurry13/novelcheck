package facts

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// One Christmas page in a long book is not a Christmas book; a good part of it is.
func TestThresholds(t *testing.T) {
	words := []int{}
	themes := [][]string{}
	for i := 0; i < 40; i++ {
		words = append(words, 2000)
		t := []string{}
		if i == 7 {
			t = append(t, "christmas") // one passage
		}
		if i >= 22 {
			t = append(t, "winter") // the last 45%
		}
		if i >= 35 {
			t = append(t, "halloween") // 12.5%
		}
		themes = append(themes, t)
	}
	s := Shares(words, themes)
	if Level("christmas", s["christmas"]) != "" || Level("winter", s["winter"]) != "about" || Level("halloween", s["halloween"]) != "some" {
		t.Fatalf("shares %v", s)
	}
}

func TestMatchAndParse(t *testing.T) {
	if got := Match("Cozy Christmas romances with a small town and only one bed"); !slices.Equal(got, []string{"christmas", "small_town", "forced_proximity"}) {
		t.Fatalf("match: %v", got)
	}
	if got := Match("A book featuring dragons set in winter"); !slices.Equal(got, []string{"winter", "dragons"}) {
		t.Fatalf("match: %v", got)
	}
	if got := Match("seashore warmth"); len(got) != 0 {
		t.Fatalf("whole words only: %v", got)
	}
	passage := "At dawn Bilbo ran after the dwarves to join their long quest."
	p, err := Parse(`x {"recap":"Bilbo leaves.","people":[{"name":"Mr. Bilbo","who":"a hobbit"},{"name":"Gandalf"},{"name":""}]} y`, passage)
	if err != nil || p.Recap != "Bilbo leaves." || len(p.People) != 1 {
		t.Fatalf("parse: %+v %v", p, err)
	}
	if _, err := Parse(`{"recap":""}`, passage); err == nil {
		t.Fatal("no recap is not an answer")
	}
}

func TestMeasure(t *testing.T) {
	_, easy := Measure(strings.Repeat("The cat sat on the mat. The dog ran to the log. ", 20))
	w, hard := Measure(strings.Repeat("Extraordinary circumstances necessitated considerable deliberation regarding institutional responsibilities. ", 20))
	if w != 140 && w != 160 || easy > 2 || hard < 12 {
		t.Fatalf("words %d easy %.1f hard %.1f", w, easy, hard)
	}
}

// A small model may list people as plain names; that is read, not thrown away as an error.
func TestParsePeopleAsPlainNames(t *testing.T) {
	passage := "Mira walked with Orin through the wood."
	p, err := Parse(`{"recap": "Mira and Orin walk.", "people": ["Mira", {"name": "Orin", "who": "the keeper"}]}`, passage)
	if err != nil || len(p.People) != 2 || p.People[0].Name != "Mira" || p.People[1].Who != "the keeper" {
		t.Fatalf("%+v %v", p, err)
	}
}

// People or a date of the wrong kind cost only themselves: the recap and the good entries are kept. An answer without a
// recap, or cut off halfway, is still no answer.
func TestParseKeepsWhatIsUsable(t *testing.T) {
	passage := "Mira walked with Orin through the wood on Christmas morning."
	for in, want := range map[string]string{ // people | when
		`"people": [1, 2]`: "|",
		`"people": 3, "when": {"key": "christmas", "clue": "on Christmas morning"}`: "|christmas",
		`"people": [7, {"name": "Orin", "who": 12}, ["Mira"], {"name": 4}, "Mira"]`: "Orin,Mira|",
		`"people": {"Mira": "a girl"}, "when": "none"`:                              "|",
	} {
		p, err := Parse(`{"recap": "They walk.", `+in+`}`, passage)
		names := []string{}
		for _, x := range p.People {
			names = append(names, x.Name)
		}
		if got := strings.Join(names, ",") + "|" + p.When; err != nil || p.Recap != "They walk." || got != want {
			t.Errorf("%s: got %q %v, want %q", in, got, err, want)
		}
	}
	for _, in := range []string{`{"recap": 5, "people": []}`, `{"people": []}`, `{"recap": "They walk.", "people": [{"name": "Mi}`, `no notes`} {
		if _, err := Parse(in, passage); err == nil {
			t.Errorf("%s: that is not an answer", in)
		}
	}
}

// The answer's form is valid, starts with the recap (the model writes in the form's order), and leaves room for the longest
// season.
func TestNotesSchemaLeavesRoom(t *testing.T) {
	var form struct {
		Required   []string
		Properties struct {
			When struct {
				Properties struct{ Key struct{ MaxLength int } }
			}
		}
	}
	raw := NotesSchema()
	if err := json.Unmarshal(raw, &form); err != nil {
		t.Fatal(err)
	}
	for _, k := range Calendar {
		if len(k) > form.Properties.When.Properties.Key.MaxLength {
			t.Errorf("%q is cut off", k)
		}
	}
	recap := strings.Index(string(raw), `"recap": {`)
	if len(form.Required) != 3 || recap < 0 || recap > strings.Index(string(raw), `"people": {`) {
		t.Errorf("%s", raw)
	}
	if p, err := Parse(`{"recap": "They walk.", "people": [], "when": {"key": "none", "clue": ""}}`, "They walk."); err != nil || p.When != "" {
		t.Errorf("none is nothing: %+v %v", p, err)
	}
}

// The notes on two halves are put together: the first season with proof counts, and the people are as many as any passage may
// have, each once.
func TestJoin(t *testing.T) {
	a := Part{Recap: "Mira waits.", People: []Person{{Name: "Mira"}}}
	b := Part{Recap: "Orin comes.", People: []Person{{Name: "Mira"}, {Name: "Orin"}}, When: "winter"}
	p := a.Join(b)
	if p.Recap != "Mira waits. Orin comes." || len(p.People) != 2 || p.When != "winter" {
		t.Errorf("%+v", p)
	}
	for _, n := range strings.Fields("Ada Bert Cora Dov Elsa Finn") {
		b.People = append(b.People, Person{Name: n})
	}
	if b.When = "summer"; p.Join(b).When != "winter" || len(p.Join(b).People) != 6 {
		t.Errorf("%+v", p.Join(b))
	}
}
