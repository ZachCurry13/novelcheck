package main

// The exam: books set aside before the final settings were picked, with their answers written before any model read
// them. Run once on 2026-12-08 (themes failed), so pick new books before the next claim. Never tune on these. 9001 is "The Adventure of the Blue Carbuncle" cut out of book 1661 (a mystery that
// happens at Christmas).
//
// Passing (fixed in advance): at least 90% of the expected themes found, at least 90% of claimed themes expected or
// fair, title and author right on 90% of books, 90% of the main characters found, false spice alarms under 10%.

type exam struct {
	truth
	fair []string
}

var examBooks = map[string]exam{
	"74":   {truth{"The Adventures of Tom Sawyer", "Twain", []string{"adventure", "friendship", "small_town"}, []string{"christmas", "space", "magic", "winter", "college"}, []string{"Tom", "Huck", "Becky", "Polly"}}, []string{"summer", "coming_of_age", "school", "mystery", "family", "historical", "survival"}},
	"236":  {truth{"The Jungle Book", "Kipling", []string{"animals", "adventure"}, []string{"christmas", "space", "college", "wedding", "halloween"}, []string{"Mowgli", "Baloo", "Bagheera", "Shere"}}, []string{"survival", "friendship", "family", "found_family", "coming_of_age", "revenge", "sea", "war"}},
	"36":   {truth{"The War of the Worlds", "Wells", []string{"war", "survival"}, []string{"christmas", "school", "wedding", "sports", "college"}, []string{"Ogilvy", "artilleryman", "curate"}}, []string{"adventure", "city", "historical", "grief", "space", "countryside", "summer"}},
	"521":  {truth{"Robinson Crusoe", "Defoe", []string{"survival", "adventure"}, []string{"christmas", "school", "space", "magic", "college"}, []string{"Crusoe", "Friday"}}, []string{"sea", "faith", "historical", "animals", "farm", "friendship", "coming_of_age"}},
	"16":   {truth{"Peter Pan", "Barrie", []string{"fantasy_world", "adventure", "magic"}, []string{"christmas", "war", "space", "college", "halloween"}, []string{"Peter", "Wendy", "Hook", "Tinker"}}, []string{"family", "friendship", "quest", "sea", "animals", "coming_of_age", "found_family"}},
	"2852": {truth{"The Hound of the Baskervilles", "Doyle", []string{"mystery", "countryside"}, []string{"christmas", "school", "space", "wedding", "sports"}, []string{"Holmes", "Watson", "Henry", "Stapleton"}}, []string{"friendship", "revenge", "adventure", "historical", "family", "survival", "animals", "autumn"}},
	"910":  {truth{"White Fang", "London", []string{"animals", "survival"}, []string{"christmas", "school", "space", "wedding", "magic"}, []string{"Fang", "Scott", "Beaver", "Kiche"}}, []string{"winter", "adventure", "coming_of_age", "friendship", "found_family", "countryside", "family", "revenge"}},
	"721":  {truth{"The Birds' Christmas Carol", "Wiggin", []string{"christmas", "family"}, []string{"halloween", "summer", "war", "space", "sea", "magic"}, []string{"Carol", "Ruggles"}}, []string{"birthday", "grief", "winter", "friendship", "faith", "music", "books", "food"}},
	"9001": {truth{"The Adventure of the Blue Carbuncle", "Doyle", []string{"mystery", "christmas"}, []string{"halloween", "summer", "school", "sea", "magic", "war"}, []string{"Holmes", "Peterson", "Ryder", "Baker"}}, []string{"winter", "city", "historical", "friendship", "food", "animals", "heist"}},
}

func init() {
	for id, e := range examBooks {
		books[id], fine[id] = e.truth, e.fair
	}
}
