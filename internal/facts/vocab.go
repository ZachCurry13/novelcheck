// Package facts is what NovelCheck learns by reading a book once: per part a recap, the people, the themes that are
// really part of what happens there, and heavy content; and for the whole book how much of it each theme covers.
// Collections, search and the book page use these instead of reading the book again.
package facts

import "strings"

// Theme is one thing a book can be about. The list is fixed so a book's answers can be compared and searched.
// Aliases are the words people use for it in a collection's or a challenge square's description.
type Theme struct {
	Key, Label, Group string
	Aliases           []string
}

var Themes = []Theme{
	{"christmas", "Christmas", "Holidays", []string{"christmas", "xmas", "advent", "santa"}},
	{"halloween", "Halloween", "Holidays", []string{"halloween", "trick or treat"}},
	{"thanksgiving", "Thanksgiving", "Holidays", []string{"thanksgiving"}},
	{"easter", "Easter", "Holidays", []string{"easter", "lent"}},
	{"valentines", "Valentine's Day", "Holidays", []string{"valentine"}},
	{"new_year", "New Year", "Holidays", []string{"new year"}},
	{"birthday", "Birthdays", "Holidays", []string{"birthday"}},
	{"wedding", "Weddings", "Holidays", []string{"wedding", "marriage plot"}},
	{"winter", "Winter and snow", "Seasons", []string{"winter", "snow"}},
	{"spring", "Spring", "Seasons", []string{"spring"}},
	{"summer", "Summer", "Seasons", []string{"summer", "beach"}},
	{"autumn", "Autumn", "Seasons", []string{"autumn", "fall season", "harvest"}},
	{"school", "School", "Settings", []string{"school", "boarding school", "academy"}},
	{"college", "College", "Settings", []string{"college", "university", "campus"}},
	{"small_town", "Small town", "Settings", []string{"small town", "village"}},
	{"city", "Big city", "Settings", []string{"city"}},
	{"sea", "At sea", "Settings", []string{"sea", "ocean", "ship", "sailing", "pirate"}},
	{"space", "In space", "Settings", []string{"space", "spaceship", "planet"}},
	{"fantasy_world", "Another world", "Settings", []string{"fantasy world", "kingdom", "another world"}},
	{"countryside", "Farm and countryside", "Settings", []string{"farm", "countryside", "ranch"}},
	{"historical", "Long ago", "Settings", []string{"historical", "long ago", "regency", "victorian", "medieval"}},
	{"war", "War", "Themes", []string{"war", "battle", "soldier"}},
	{"grief", "Grief and loss", "Themes", []string{"grief", "loss", "mourning"}},
	{"friendship", "Friendship", "Themes", []string{"friendship", "friends"}},
	{"family", "Family", "Themes", []string{"family", "parents", "siblings"}},
	{"magic", "Magic", "Themes", []string{"magic", "witch", "wizard", "spell"}},
	{"dragons", "Dragons", "Themes", []string{"dragon"}},
	{"animals", "Animals and pets", "Themes", []string{"animal", "pet", "dog", "cat", "horse"}},
	{"sports", "Sports", "Themes", []string{"sport", "hockey", "baseball", "football", "soccer"}},
	{"music", "Music", "Themes", []string{"music", "band", "singer"}},
	{"food", "Food and baking", "Themes", []string{"food", "baking", "bakery", "cooking", "cafe"}},
	{"books", "Books and libraries", "Themes", []string{"library", "bookshop", "bookstore", "loves to read"}},
	{"mystery", "A mystery to solve", "Themes", []string{"mystery", "detective", "murder mystery"}},
	{"survival", "Survival", "Themes", []string{"survival", "stranded", "wilderness"}},
	{"faith", "Faith", "Themes", []string{"faith", "god", "church", "catholic", "christian", "prayer"}},
	{"adventure", "Adventure", "Themes", []string{"adventure", "journey", "expedition"}},
	{"game", "A game or competition", "Themes", []string{"game", "competition", "tournament", "contest"}},
	{"enemies_to_lovers", "Enemies to lovers", "Tropes", []string{"enemies to lovers", "enemies-to-lovers", "rivals to lovers"}},
	{"friends_to_lovers", "Friends to lovers", "Tropes", []string{"friends to lovers", "friends-to-lovers"}},
	{"slow_burn", "Slow burn", "Tropes", []string{"slow burn", "slow-burn"}},
	{"second_chance", "Second chance", "Tropes", []string{"second chance"}},
	{"fake_dating", "Fake dating", "Tropes", []string{"fake dating", "fake relationship"}},
	{"grumpy_sunshine", "Grumpy and sunshine", "Tropes", []string{"grumpy", "sunshine"}},
	{"forced_proximity", "Stuck together", "Tropes", []string{"forced proximity", "only one bed", "stuck together"}},
	{"love_triangle", "Love triangle", "Tropes", []string{"love triangle"}},
	{"found_family", "Found family", "Tropes", []string{"found family", "found-family"}},
	{"chosen_one", "Chosen one", "Tropes", []string{"chosen one"}},
	{"quest", "A quest", "Tropes", []string{"quest"}},
	{"heist", "A heist", "Tropes", []string{"heist"}},
	{"revenge", "Revenge", "Tropes", []string{"revenge"}},
	{"coming_of_age", "Coming of age", "Tropes", []string{"coming of age", "coming-of-age", "growing up"}},
}

// Label is a theme's name ("" if unknown).
func Label(key string) string {
	for _, t := range Themes {
		if t.Key == key {
			return t.Label
		}
	}
	return ""
}

// Keys are every theme key, in order.
func Keys() []string {
	out := make([]string, len(Themes))
	for i, t := range Themes {
		out[i] = t.Key
	}
	return out
}

// Match finds the themes a description asks for ("cozy Christmas romances", "a book set in winter"), by whole words.
func Match(text string) []string {
	hay := " " + strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !(r >= 'a' && r <= 'z' || r == '-') }), " ") + " "
	var out []string
	for _, t := range Themes {
		for _, a := range t.Aliases {
			if strings.Contains(hay, " "+a+" ") || strings.Contains(hay, " "+a+"s ") || strings.Contains(hay, " "+a+"es ") {
				out = append(out, t.Key)
				break
			}
		}
	}
	return out
}
