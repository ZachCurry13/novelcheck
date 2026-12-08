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
		if i >= 28 {
			t = append(t, "winter") // the last 30%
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
		"themes":[{"key":"Quest","quote":"to join their long quest"},{"key":"quest","quote":"ran after the dwarves"},{"key":"dragons","quote":"a dragon slept on the gold"},{"key":"nonsense","quote":"to join their long quest"},{"key":"war"}],
		"heavy":["violence","spoilers"]} y`, passage)
	if err != nil || p.Recap != "Bilbo leaves." || len(p.People) != 1 || !slices.Equal(p.Themes, []string{"quest"}) || !slices.Equal(p.Heavy, []string{"violence"}) {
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
