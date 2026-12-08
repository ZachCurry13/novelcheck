package facts

import "testing"

func TestMatches(t *testing.T) {
	words := []int{100, 100, 100, 100, 100, 100}
	rudolph := [][]string{{"christmas"}, {"christmas"}, {"christmas"}, {"christmas"}, {"christmas"}, {"christmas"}}
	if got := Matches(words, rudolph, []string{"christmas"})["christmas"]; got < 0.99 {
		t.Fatalf("all about it: %v", got)
	}
	dieHard := [][]string{{"christmas~"}, {}, {}, {"christmas~"}, {}, {}}
	if got := Matches(words, dieHard, []string{"christmas"})["christmas"]; got != SetFloor {
		t.Fatalf("set at it, not about it: low but not nothing, got %v", got)
	}
	if got := Shares(words, dieHard)["christmas"]; got < 0.33 || got > 0.34 {
		t.Fatalf("a background passage still counts toward the share: %v", got)
	}
}
