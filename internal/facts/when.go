package facts

import "slices"

// A story can take place at Christmas without being about it (Die Hard is a Christmas movie). So every passage read
// also says which holiday or season it is right then in the story, and a book whose clues point to one is set then.

// Calendar is what a passage can be set at.
var Calendar = []string{"christmas", "halloween", "thanksgiving", "easter", "valentines", "new_year", "winter", "spring", "summer", "autumn"}

func isCalendar(k string) bool { return slices.Contains(Calendar, k) }

// Christmas and New Year stories are winter stories too, so those clues don't argue with each other.
func agrees(clue, key string) bool {
	if clue == key {
		return true
	}
	wintry := func(k string) bool { return k == "winter" || k == "christmas" || k == "new_year" }
	return key == "winter" && wintry(clue)
}

// Backdrop is when a book is set, from each part's clue ("" for none): a time counts when at least 2 parts and 15% of
// all parts show it, and it is most of the clues that could argue with it. One Christmas chapter in a year is neither.
func Backdrop(whens []string) []string {
	var out []string
	for _, key := range Calendar {
		for_, against := 0, 0
		for _, w := range whens {
			switch {
			case w == "":
			case agrees(w, key):
				for_++
			case (key == "christmas" || key == "new_year") && w == "winter": // a snowy page doesn't say it isn't Christmas
			default:
				against++
			}
		}
		if for_ >= 2 && for_*100 >= len(whens)*15 && for_*10 >= (for_+against)*6 {
			out = append(out, key)
		}
	}
	return out
}
