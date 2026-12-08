package facts

import (
	"slices"
	"testing"
)

func TestBackdrop(t *testing.T) {
	// set at Christmas but about something else: a few decorations, the rest silent
	dieHard := []string{"christmas", "", "", "christmas", "", "winter", "", "", "christmas", ""}
	if got := Backdrop(dieHard); !slices.Contains(got, "christmas") || !slices.Contains(got, "winter") {
		t.Fatalf("a story at Christmas: %v", got)
	}
	// a year in a family's life with one Christmas chapter
	aYear := []string{"christmas", "christmas", "winter", "spring", "spring", "summer", "summer", "summer", "autumn", "autumn"}
	if got := Backdrop(aYear); len(got) != 0 {
		t.Fatalf("a whole year is set at no one time: %v", got)
	}
	if got := Backdrop([]string{"christmas", "", "", "", "", "", "", "", "", ""}); len(got) != 0 {
		t.Fatalf("one passing page: %v", got)
	}
	passage := "The tree in the lobby glittered with Christmas lights as the party began."
	p, err := Parse(`{"recap":"A party.","when":{"key":"Christmas","clue":"glittered with Christmas lights"}}`, passage)
	if err != nil || p.When != "christmas" {
		t.Fatalf("when: %q %v", p.When, err)
	}
	if p, _ := Parse(`{"recap":"A party.","when":{"key":"halloween","clue":"pumpkins lined the long hallway"}}`, passage); p.When != "" {
		t.Fatalf("a clue that isn't on the page: %q", p.When)
	}
}
