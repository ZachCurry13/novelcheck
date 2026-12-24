package facts

import (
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
