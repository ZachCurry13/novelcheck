package main

type truth struct {
	title, author      string
	about, not, people []string
}

// Known answers for well-known books. Themes not listed either way are shown but not scored.
var books = map[string]truth{
	"46":   {"A Christmas Carol", "Dickens", []string{"christmas", "winter"}, []string{"halloween", "summer", "school", "sea", "space", "wedding", "sports"}, []string{"Scrooge", "Marley", "Cratchit", "Fred"}},
	"55":   {"The Wonderful Wizard of Oz", "Baum", []string{"fantasy_world", "adventure", "friendship", "magic", "quest"}, []string{"christmas", "school", "wedding", "winter", "sports", "space", "war"}, []string{"Dorothy", "Scarecrow", "Woodman", "Lion"}},
	"120":  {"Treasure Island", "Stevenson", []string{"sea", "adventure"}, []string{"christmas", "school", "wedding", "magic", "space", "sports", "college"}, []string{"Jim", "Silver", "Livesey", "Smollett"}},
	"45":   {"Anne of Green Gables", "Montgomery", []string{"school", "friendship", "countryside"}, []string{"christmas", "sea", "war", "space", "magic", "halloween"}, []string{"Anne", "Marilla", "Matthew", "Diana"}},
	"514":  {"Little Women", "Alcott", []string{"family"}, []string{"christmas", "sea", "space", "war", "magic", "sports", "halloween"}, []string{"Jo", "Meg", "Beth", "Amy", "Laurie"}},
	"1342": {"Pride and Prejudice", "Austen", []string{"family", "wedding"}, []string{"christmas", "war", "magic", "sea", "space", "school", "sports"}, []string{"Elizabeth", "Darcy", "Bingley", "Jane"}},
	// A second set, its answers written before any model read them (so the settings can't have been tuned to it).
	"113": {"The Secret Garden", "Burnett", []string{"friendship", "countryside", "spring"}, []string{"christmas", "sea", "war", "space", "school", "halloween", "sports"}, []string{"Mary", "Colin", "Dickon"}},
	"345": {"Dracula", "Stoker", []string{"mystery", "friendship"}, []string{"christmas", "sports", "space", "school", "thanksgiving", "farm", "college"}, []string{"Mina", "Harker", "Helsing", "Lucy"}},
	"215": {"The Call of the Wild", "London", []string{"animals", "survival", "winter", "adventure"}, []string{"christmas", "school", "wedding", "space", "magic", "college", "music"}, []string{"Buck", "Thornton", "Spitz"}},
	"146": {"A Little Princess", "Burnett", []string{"school", "friendship"}, []string{"sea", "war", "space", "sports", "halloween", "farm", "dragons"}, []string{"Sara", "Minchin", "Becky", "Ermengarde"}},
	"164": {"Twenty Thousand Leagues", "Verne", []string{"sea", "adventure"}, []string{"christmas", "school", "wedding", "magic", "space", "halloween", "farm"}, []string{"Nemo", "Aronnax", "Conseil", "Ned"}},
	"289": {"The Wind in the Willows", "Grahame", []string{"friendship", "animals", "countryside"}, []string{"school", "wedding", "war", "space", "christmas", "college", "sports"}, []string{"Mole", "Rat", "Toad", "Badger"}},
}

// Themes that would also be fair for a book: claimed ones outside these and the expected count as mistakes.
var fine = map[string][]string{
	"46":   {"grief", "family", "friendship", "food", "faith", "city", "historical"},
	"55":   {"animals", "found_family"},
	"120":  {"coming_of_age", "historical", "survival", "revenge", "quest"},
	"45":   {"coming_of_age", "family", "small_town", "books", "found_family", "farm"},
	"514":  {"coming_of_age", "friendship", "books", "grief", "wedding", "historical"},
	"1342": {"friendship", "small_town", "countryside", "coming_of_age", "historical", "enemies_to_lovers", "slow_burn"},
	"113":  {"family", "coming_of_age", "animals", "summer", "magic", "grief", "historical", "found_family"},
	"345":  {"adventure", "quest", "wedding", "grief", "faith", "animals", "city", "historical", "sea", "revenge", "survival"},
	"215":  {"friendship", "coming_of_age", "revenge", "historical", "found_family"},
	"146":  {"city", "grief", "family", "found_family", "coming_of_age", "books", "birthday", "historical", "winter", "food"},
	"164":  {"survival", "animals", "historical", "mystery", "quest", "revenge", "friendship"},
	"289":  {"adventure", "summer", "spring", "winter", "autumn", "food", "found_family", "quest"},
}
