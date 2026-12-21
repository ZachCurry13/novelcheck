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
		{"a bonus excerpt is another book's", []Section{{"Bonus Excerpt: The Next One", words(20)}, {"Prologue", words(300)}}, 4, "Bonus Excerpt: The Next One"},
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

// The end of the book itself must never be dropped: a rating that misses it is too low, and nobody would know.
func TestTrimBackMatterKeepsTheBook(t *testing.T) {
	ch := func(title, lead string, n int) Section { return Section{title, lead + words(n)} }
	six := func(change func(s []Section)) []Section {
		s := []Section{ch("Chapter One", "", 4000), ch("Chapter Two", "", 4000), ch("Chapter Three", "", 4000),
			ch("Chapter Four", "", 4000), ch("Chapter Five", "", 4000), ch("Chapter Six", "", 4000)}
		if change != nil {
			change(s)
		}
		return s
	}
	for name, s := range map[string][]Section{
		"a bonus epilogue after Also by":                append(six(nil), ch("Also by the Author", "", 100), ch("Bonus Epilogue", "", 3000)),
		"a bonus scene":                                 append(six(nil), ch("Bonus Scene", "", 3000)),
		"a chapter that opens with a quoted journal":    six(func(s []Section) { s[4].Text = "An excerpt from the captain's journal\n" + s[4].Text }),
		"unnumbered chapters that all open with quotes": {ch("Dawn", "An excerpt from the captain's log\n", 9000), ch("Dusk", "An excerpt from the captain's log\n", 6000)},
		"a chapter called Coming Next":                  six(func(s []Section) { s[4].Title = "Coming Next" }),
		"a box set's second book after the first's thanks": {ch("Chapter 1", "", 20000), ch("Chapter 2", "", 20000),
			ch("Acknowledgments", "", 200), ch("Chapter 1", "", 10000), ch("Chapter 2", "", 10000)},
		"an anthology with About the Author after each story": {ch("Snow", "", 8000), ch("About the Author", "", 90), ch("Ice", "", 8000),
			ch("About the Author", "", 90), ch("Frost", "", 8000), ch("About the Author", "", 90), ch("Thaw", "", 8000), ch("About the Author", "", 90)},
	} {
		if kept, title, cut := TrimBackMatter(s); len(kept) != len(s) {
			t.Errorf("%s: kept %d of %d sections, cut %d words at %q", name, len(kept), len(s), cut, title)
		}
	}
	// "Also by" on the front pages says nothing about the end of the book
	front := append([]Section{ch("Also by the Author", "", 60)}, append(six(nil), ch("Also by the Author", "", 60), ch("Chapter One", "", 4000))...)
	if kept, title, _ := TrimBackMatter(front); len(kept) != 7 || title != "Also by the Author" {
		t.Errorf("Also by at both ends: kept %d, cut at %q", len(kept), title)
	}
	// a sample whose numbers start again is still cut, whatever number this book ended on
	s := append(six(nil), ch("Keep Reading", "", 20), ch("Chapter One", "", 5000))
	if kept, title, _ := TrimBackMatter(s); len(kept) != 6 || title != "Keep Reading" {
		t.Errorf("a sample after Keep Reading: kept %d, cut at %q", len(kept), title)
	}
}

func TestChapterNo(t *testing.T) {
	for in, want := range map[string]int{"Chapter 12": 12, "12. The Fall": 12, "CHAPTER TWENTY-ONE": 21, "Thirty": 30, "Epilogue": 0, "Part Two": 0, "": 0, "Chapter": 0} {
		if got := chapterNo(in); got != want {
			t.Errorf("chapterNo(%q) = %d, want %d", in, got, want)
		}
	}
}
