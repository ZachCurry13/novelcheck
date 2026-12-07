package challenge

import "testing"

// Squares worded the way shared challenge boards word them get a sensible rule.
func TestGuess(t *testing.T) {
	for prompt, want := range map[string]string{
		"A book that is part of a series":                       "series",
		"A standalone book":                                     "standalone",
		"A book that is heavy to hold or 500+ pages":            "long",
		"A book with a one-word title":                          "oneword",
		"A book by an author you love":                          "loved_author",
		"A book with an author you 'just met' or is new to you": "new_author",
		"A thriller book":                                       "genre:mystery",
		"A comedy or a book that made you laugh":                "genre:humor",
		"A YA book or a story about coming of age":              "genre:ya",
		"A book with pictures in it":                            "genre:graphic",
		"A book featuring a battle or a fight":                  "content:fights|war|weapons",
		"A book featuring death or the afterlife":               "content:death_grief|graphic_deaths|murder",
		"A book with a pink cover or includes something sweet":  "cover:pink",
		"A book with a black or grey cover":                     "cover:black|grey",
		"A book with a gold or purple cover":                    "cover:gold|purple",
		"A book with a tropical or summery cover":               "cover:colorful",
		"A book with a hat on the cover":                        "pick",
		"A book that made you happy":                            "pick",
		"A book you read in the dark":                           "pick",
		"A book that will stay in your heart":                   "pick",
		"A book featuring a pet":                                "theme",
		"A book set in winter":                                  "theme",
		"A book featuring an unlikely friendship":               "theme",
		"A book with a map":                                     "theme",
	} {
		if got := Guess(prompt); got != want {
			t.Errorf("%q: got %q, want %q", prompt, got, want)
		}
		if !Known(Guess(prompt)) {
			t.Errorf("%q: %q is not a rule the select offers", prompt, Guess(prompt))
		}
	}
}

func TestFits(t *testing.T) {
	b := Book{Title: "Dune", Author: "Frank Herbert", Series: "Dune", Pages: 612, Genres: ",scifi,", Content: []string{"war"}, Colors: []string{"gold"}, AuthorRead: 0}
	for rule, want := range map[string]bool{"series": true, "standalone": false, "long": true, "oneword": true, "new_author": true,
		"loved_author": false, "genre:scifi": true, "genre:ya": false, "content:fights|war|weapons": true, "cover:gold|purple": true,
		"cover:pink": false, "pick": false, "theme": false} {
		if Fits(rule, b) != want {
			t.Errorf("%s: want %v", rule, want)
		}
	}
	if Fits("oneword", Book{Title: "The Hobbit"}) || !Fits("oneword", Book{Title: "Circe: A Novel"}) {
		t.Error("one-word title counts the words before a subtitle")
	}
}
