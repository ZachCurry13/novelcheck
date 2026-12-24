package facts

import (
	"fmt"
	"slices"
	"strings"
)

// The final review: the AI judges the book as a whole twice, once from its library subjects alone and once with the
// reading notes too. A theme is what the book is about when two of three say so: the passages (Agree of them) and
// those two answers. Measured with cmd/smarteval; a book with no subjects keeps what the passages say.

// Agree is the share of passages that counts as the passages' vote.
const Agree = 0.30

// ReviewSystem asks which themes the whole book is about (answered in AskSchema's shape, read by ParseAsk).
const ReviewSystem = `A family library tags books by theme. You get what the library knows about one book. For EVERY theme listed answer true or false.
True only if the BOOK AS A WHOLE is about it: someone looking for a book about that theme would be glad to be handed this one.
A theme that is only background, a few scenes, or a loose match is false. Most books are about 2 to 5 of these. Reply with JSON only, one entry per theme.`

// ReviewUser is what the library knows. No recaps: the subjects alone.
// shortcut: sized for a 4096-token context (12 recaps), clip the recaps if smaller contexts must work.
func ReviewUser(subjects, recaps []string, shares map[string]float64) string {
	var b strings.Builder
	b.WriteString("Library subjects: " + strings.Join(subjects, "; "))
	if len(recaps) > 0 {
		b.WriteString("\n\nNotes from passages spread over the book:")
		for _, r := range recaps {
			if r != "" {
				b.WriteString("\n- " + clip(r, 600)) // a part read in halves has a longer one
			}
		}
		keys := slices.DeleteFunc(Keys(), func(k string) bool { return shares[k] < 0.08 })
		slices.SortStableFunc(keys, func(x, y string) int { return int((shares[y] - shares[x]) * 1000) })
		for i, k := range keys {
			keys[i] = fmt.Sprintf("%s %.0f%%", k, shares[k]*100)
		}
		b.WriteString("\n\nThemes seen in passages: " + strings.Join(keys, ", "))
	}
	b.WriteString("\n\nThemes:\n")
	for _, t := range Themes {
		b.WriteString(t.Key + ": " + t.Label + "\n")
	}
	return b.String()
}

// Vote settles each theme's share by two of three: winners are raised to "about", losers lowered below it.
// It returns the winners.
func Vote(shares map[string]float64, bySubjects, byNotes []string) []string {
	var won []string
	for _, k := range Keys() {
		votes := 0
		for _, yes := range []bool{shares[k] >= Agree-1e-9, slices.Contains(bySubjects, k), slices.Contains(byNotes, k)} {
			if yes {
				votes++
			}
		}
		line := About
		if t := slices.IndexFunc(Themes, func(t Theme) bool { return t.Key == k }); Themes[t].Group == "Tropes" {
			line = TropeShare
		}
		switch {
		case votes >= 2:
			shares[k] = max(shares[k], About)
			won = append(won, k)
		case shares[k] >= line:
			shares[k] = line - 0.01
		}
	}
	return won
}
