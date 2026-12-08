package challenge

import (
	"strings"
	"testing"
)

func TestPassages(t *testing.T) {
	filler := strings.Repeat("the road went on and on ", 40)
	secs := []Section{
		{Title: "Chapter 1", Text: filler + "Bilbo unrolled the old Map on the table." + filler},
		{Title: "Chapter 2", Text: filler + "no maps here, only a mapmaker's dream" + filler + "the second map was torn" + filler},
	}
	got := Passages(secs, []string{"map", "maps", "x"}, 5, 8)
	if len(got) != 3 || !strings.HasPrefix(got[0], "Chapter 1: …") || !strings.Contains(got[0], "old Map on") {
		t.Fatalf("whole words only, any case, one passage per place: %q", got)
	}
	if strings.Contains(strings.Join(got, " "), "mapmaker's dream the") && len(got) > 3 {
		t.Fatal("mapmaker is not map")
	}
	if !QuoteIn("unrolled the old map!", got) || QuoteIn("a dragon guarded the map", got) || QuoteIn("map", got) {
		t.Fatal("only a real quote of some length counts")
	}
}

// A model often retypes the book's quote marks and dashes: the words are still the book's.
func TestQuoteInIgnoresPunctuation(t *testing.T) {
	book := []string{"“We want that treasure—and we’ll have it,” said Silver."}
	if !QuoteIn("‘We want that treasure, and we'll have it’", book) {
		t.Fatal("same words, other marks")
	}
}
