// Package challenge matches books to the squares of a reading challenge board ("a book that is part of a series", "a
// book with a pink cover"). Each square gets a rule guessed from its words, which a person can change: something
// NovelCheck knows (series, page count, genre, what Deep Scan found inside the book, the cover's colors), the AI's
// themed search (for story details only the text can tell), or "I pick" (how the book made you feel).
package challenge

import (
	"strings"
	"unicode"
)

// Rules a square can have, with their plain-words names (the select on a square).
var Rules = []struct{ Key, Label string }{
	{"pick", "I pick the book"},
	{"theme", "The AI looks for it in what the books are about"},
	{"series", "Part of a series"},
	{"standalone", "Not part of a series"},
	{"long", "500 pages or more"},
	{"oneword", "A one-word title"},
	{"loved_author", "An author you've read 3 or more books by"},
	{"new_author", "An author you hadn't read before"},
	{"genre:mystery", "Thriller or mystery"},
	{"genre:humor", "Funny"},
	{"genre:ya", "Young adult or coming of age"},
	{"genre:fantasy", "Fantasy"},
	{"genre:horror", "Horror"},
	{"genre:romance", "Romance"},
	{"genre:graphic", "Has pictures (graphic novel or comic)"},
	{"content:fights|war|weapons", "A battle or a fight (found reading the book)"},
	{"content:death_grief|graphic_deaths|murder", "Death or grief (found reading the book)"},
	{"cover:pink", "Pink cover"},
	{"cover:black|grey", "Black or grey cover"},
	{"cover:gold|purple", "Gold or purple cover"},
	{"cover:colorful", "Colorful cover"},
	{"cover:green", "Green cover"},
	{"cover:blue", "Blue cover"},
}

// Known reports whether rule is one of Rules.
func Known(rule string) bool {
	for _, r := range Rules {
		if r.Key == rule {
			return true
		}
	}
	return false
}

// guesses: words in a square's prompt and the rule they suggest, the first match wins: authors and comedy first,
// then feelings ("made you laugh" is the reader's call), then what NovelCheck can check.
var guesses = []struct {
	words []string
	rule  string
}{
	{[]string{"author you love", "favourite author", "favorite author"}, "loved_author"},
	{[]string{"new to you", "just met", "new author", "debut"}, "new_author"},
	{[]string{"comedy"}, "genre:humor"},
	{[]string{"made you", "you love", "you loved", "your heart", "under a spell", "hypnoti", "in the dark", "desperate", "prepared", "planned",
		"exceeded", "expectation", "shout", "recommended", "reread", "re-read", "gift", "on your shelf", "tbr"}, "pick"},
	{[]string{"standalone", "stand-alone", "stand alone"}, "standalone"},
	{[]string{"series", "sequel"}, "series"},
	{[]string{"500", "heavy", "chunky", "long book"}, "long"},
	{[]string{"one-word", "one word", "single word"}, "oneword"},
	{[]string{"pink cover"}, "cover:pink"},
	{[]string{"black or grey", "black or gray", "black cover", "grey cover", "gray cover", "dark cover"}, "cover:black|grey"},
	{[]string{"gold or purple", "gold cover", "purple cover"}, "cover:gold|purple"},
	{[]string{"colourful cover", "colorful cover", "tropical", "summery", "bright cover", "rainbow"}, "cover:colorful"},
	{[]string{"green cover"}, "cover:green"},
	{[]string{"blue cover"}, "cover:blue"},
	{[]string{"on the cover", "cover"}, "pick"}, // a hat, nature, an animal on the cover: the eye decides
	{[]string{"thriller", "mystery", "detective", "whodunit"}, "genre:mystery"},
	{[]string{"comedy", "laugh", "funny", "humor", "humour"}, "genre:humor"},
	{[]string{"ya ", "young adult", "coming of age", "coming-of-age"}, "genre:ya"},
	{[]string{"horror", "scary"}, "genre:horror"},
	{[]string{"pictures", "illustrat", "graphic novel", "comic"}, "genre:graphic"},
	{[]string{"battle", "fight", "war"}, "content:fights|war|weapons"},
	{[]string{"death", "afterlife", "grief", "dying"}, "content:death_grief|graphic_deaths|murder"},
}

// Guess is the rule a square's words suggest; "theme" (the AI's search) when nothing simpler fits.
func Guess(prompt string) string {
	p := " " + strings.ToLower(strings.Join(strings.FieldsFunc(prompt, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '\''
	}), " ")) + " "
	for _, g := range guesses {
		for _, w := range g.words {
			if strings.Contains(p, w) {
				return g.rule
			}
		}
	}
	return "theme"
}

// Book is what a rule looks at.
type Book struct {
	Title, Author, Series string
	Pages                 int
	Genres                string   // ",fantasy,romance,"
	Content               []string // content item keys
	Colors                []string // the cover's colors, most of the cover first (covercolor.go)
	AuthorRead            int      // books by this author the person had finished before
}

// Fits says whether a book meets a rule that NovelCheck can check by itself (pick and theme never do).
func Fits(rule string, b Book) bool {
	kind, arg, _ := strings.Cut(rule, ":")
	switch kind {
	case "series":
		return strings.TrimSpace(b.Series) != ""
	case "standalone":
		return strings.TrimSpace(b.Series) == ""
	case "long":
		return b.Pages >= 500
	case "oneword":
		return len(strings.Fields(strings.TrimSpace(strings.SplitN(b.Title, ":", 2)[0]))) == 1
	case "loved_author":
		return b.AuthorRead >= 3
	case "new_author":
		return b.Author != "" && b.AuthorRead == 0
	case "genre":
		return strings.Contains(b.Genres, ","+arg+",")
	case "content":
		return anyOf(strings.Split(arg, "|"), b.Content)
	case "cover":
		return len(b.Colors) > 0 && anyOf(strings.Split(arg, "|"), b.Colors)
	}
	return false
}

func anyOf(want, have []string) bool {
	for _, w := range want {
		for _, h := range have {
			if w == h {
				return true
			}
		}
	}
	return false
}
