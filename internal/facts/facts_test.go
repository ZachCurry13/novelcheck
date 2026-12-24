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
	p, err := Parse(`x {"recap":"Bilbo leaves.","people":[{"name":"Mr. Bilbo","who":"a hobbit"},{"name":"Gandalf"},{"name":""}],
		"heavy":["violence","spoilers"]} y`, passage)
	if err != nil || p.Recap != "Bilbo leaves." || len(p.People) != 1 || !slices.Equal(p.Heavy, []string{"violence"}) {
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
	p, err := Parse(`{"recap": "Mira and Orin walk.", "people": ["Mira", {"name": "Orin", "who": "the keeper"}], "heavy": []}`, passage)
	if err != nil || len(p.People) != 2 || p.People[0].Name != "Mira" || p.People[1].Who != "the keeper" {
		t.Fatalf("%+v %v", p, err)
	}
}

// People or a date of the wrong kind cost only themselves: the recap, the good entries and the heavy scenes are kept. An
// answer without a recap, cut off halfway, or unclear about heavy scenes is still no answer.
func TestParseKeepsWhatIsUsable(t *testing.T) {
	passage := "Mira walked with Orin through the wood on Christmas morning."
	for in, want := range map[string]string{ // people | heavy | when
		`"people": [1, 2], "heavy": ["death"]`: "|death|",
		`"people": 3, "heavy": ["death"], "when": {"key": "christmas", "clue": "on Christmas morning"}`: "|death|christmas",
		`"people": [7, {"name": "Orin", "who": 12}, ["Mira"], {"name": 4}, "Mira"], "heavy": []`:        "Orin,Mira||",
		`"people": {"Mira": "a girl"}, "heavy": "sex, violence", "when": "none"`:                        "|sex,violence|",
		`"people": [], "heavy": ["abuse", null]`:                                                        "|abuse|",
	} {
		p, err := Parse(`{"recap": "They walk.", `+in+`}`, passage)
		names := []string{}
		for _, x := range p.People {
			names = append(names, x.Name)
		}
		if got := strings.Join(names, ",") + "|" + strings.Join(p.Heavy, ",") + "|" + p.When; err != nil || p.Recap != "They walk." || got != want {
			t.Errorf("%s: got %q %v, want %q", in, got, err, want)
		}
	}
	for _, in := range []string{`{"recap": 5, "people": []}`, `{"people": []}`, `{"recap": "They walk.", "people": [{"name": "Mi}`, `no notes`,
		`{"recap": "They walk.", "heavy": [1, "abuse"]}`, `{"recap": "They walk.", "heavy": {"death": true}}`, `{"recap": "They walk.", "heavy": 2}`} {
		if _, err := Parse(in, passage); err == nil {
			t.Errorf("%s: that is not an answer", in)
		}
	}
}

// The answer's form is valid, starts with the recap (the model writes in the form's order), and leaves room for what the app
// asks for: every heavy scene at once next to words it doesn't know, "none", and the longest season.
func TestNotesSchemaLeavesRoom(t *testing.T) {
	type limits struct{ MaxItems, MaxLength int }
	var form struct {
		Required   []string
		Properties struct {
			Heavy struct {
				limits
				Items limits
			}
			When struct{ Properties struct{ Key limits } }
		}
	}
	raw := NotesSchema()
	if err := json.Unmarshal(raw, &form); err != nil {
		t.Fatal(err)
	}
	heavy := form.Properties.Heavy
	for k := range heavyKeys {
		if len(k) > heavy.Items.MaxLength {
			t.Errorf("%q is cut off", k)
		}
	}
	for _, k := range Calendar {
		if len(k) > form.Properties.When.Properties.Key.MaxLength {
			t.Errorf("%q is cut off", k)
		}
	}
	recap := strings.Index(string(raw), `"recap": {`)
	if heavy.MaxItems < 2*len(heavyKeys) || len(form.Required) != 4 || recap < 0 || recap > strings.Index(string(raw), `"people": {`) {
		t.Errorf("%s", raw)
	}
	if p, err := Parse(`{"recap": "They walk.", "people": [], "heavy": ["none", "panic"], "when": {"key": "none", "clue": ""}}`, "They walk."); err != nil || len(p.Heavy) != 0 || p.When != "" {
		t.Errorf("none is nothing: %+v %v", p, err)
	}
}

// The notes on two halves are put together: nothing heavy is lost or said twice, the first season with proof counts, and the
// people are as many as any passage may have, each once.
func TestJoin(t *testing.T) {
	a := Part{Recap: "Mira waits.", People: []Person{{Name: "Mira"}}, Heavy: []string{"violence"}}
	b := Part{Recap: "Orin comes.", People: []Person{{Name: "Mira"}, {Name: "Orin"}}, Heavy: []string{"death", "violence"}, When: "winter"}
	p := a.Join(b)
	if p.Recap != "Mira waits. Orin comes." || len(p.People) != 2 || !slices.Equal(p.Heavy, []string{"violence", "death"}) || p.When != "winter" {
		t.Errorf("%+v", p)
	}
	for _, n := range strings.Fields("Ada Bert Cora Dov Elsa Finn") {
		b.People = append(b.People, Person{Name: n})
	}
	if b.When = "summer"; p.Join(b).When != "winter" || len(p.Join(b).People) != 6 {
		t.Errorf("%+v", p.Join(b))
	}
}
