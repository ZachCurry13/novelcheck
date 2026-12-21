package epub

import (
	"strings"
	"testing"
)

func words(n int) string { return strings.TrimSpace(strings.Repeat("word ", n)) }

func TestTrimBackMatter(t *testing.T) {
	story := []Section{{"Chapter 1", words(400)}, {"Chapter 2", words(400)}, {"Chapter 3", words(400)}, {"Epilogue", words(100)}}
	cases := []struct {
		name string
		tail []Section
		kept int
		cut  string
	}{
		{"nothing at the end", nil, 4, ""},
		{"a titled sneak peek", []Section{{"Sneak Peek", words(200)}, {"Chapter One", words(300)}}, 4, "Sneak Peek"},
		{"a preview with no useful title", []Section{{"Chapter One", "An excerpt from THE NEXT ONE\n" + words(200)}}, 4, "Chapter One"},
		{"about the author", []Section{{"About the Author", words(60)}}, 4, "About the Author"},
		{"too much to cut is left alone", []Section{{"Preview", words(1500)}}, 5, ""},
	}
	for _, c := range cases {
		kept, title, _ := TrimBackMatter(append(append([]Section{}, story...), c.tail...))
		if len(kept) != c.kept || title != c.cut {
			t.Errorf("%s: kept %d (%q), want %d (%q)", c.name, len(kept), title, c.kept, c.cut)
		}
	}
	// a chapter called "Preview" early in the book is part of the story
	early := []Section{{"Chapter 1", words(300)}, {"Preview", words(300)}, {"Chapter 3", words(900)}}
	if kept, _, _ := TrimBackMatter(early); len(kept) != 3 {
		t.Errorf("a mid-book chapter called Preview was cut: kept %d", len(kept))
	}
}
