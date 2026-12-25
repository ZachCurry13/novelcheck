package facts

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode"
)

// lookAnswers are what the second step chooses from: also what is often taken for a heavy scene. Asked for a yes or no
// instead, a small AI says yes to nearly everything.
var lookAnswers = [][2]string{
	{"sex", "two people have sex, make love or spend the night together, also when the text looks away"},
	{"kissing", "only kissing, desire, undressing or nakedness, no sex"},
	{"killed", "someone is killed"},
	{"attack", "someone attacks or injures a person or an animal"},
	{"cruelty", "a person with power over someone beats, locks up, starves or terrorizes them"},
	{"quarrel", "only threats, shouting, a quarrel, teasing or broken things"},
	{"accident", "an accident, a game or a sport"},
	{"dies", "someone dies, has just died or is found dead"},
	{"ill", "someone is ill or hurt, or nearly dies"},
	{"earlier", "a death or a crime from long ago is remembered or talked about"},
	{"self", "someone hurts or kills themselves on purpose, or tries to"},
	{"sad", "someone is sad or afraid"},
	{"nothing", "none of these"},
}

// LookSystem is the second step, asked about the text Around a quote.
func LookSystem() string {
	var b strings.Builder
	b.WriteString("You sort short passages from books. First say in one plain sentence what happens in the passage. Then choose the one, two or three answers that describe best what really happens to the people in it, while we read:\n")
	for _, a := range lookAnswers {
		b.WriteString(a[0] + ": " + a[1] + "\n")
	}
	return b.String() + `Reply with JSON only: {"happens": "...", "best": ["..."]}`
}

// LookSchema is the second step's shape.
func LookSchema() json.RawMessage {
	var names []string
	for _, a := range lookAnswers {
		names = append(names, `"`+a[0]+`"`)
	}
	return json.RawMessage(`{"type": "object", "required": ["happens", "best"], "properties": {"happens": {"type": "string", "maxLength": 200},
"best": {"type": "array", "minItems": 1, "maxItems": 3, "items": {"type": "string", "enum": [` + strings.Join(names, ", ") + `]}}}}`)
}

// ParseLook is what the second step chose.
func ParseLook(out string) ([]string, error) {
	m, err := object(out)
	if err != nil {
		return nil, err
	}
	list, _ := m["best"].([]any)
	var best []string
	for _, v := range list {
		a, _ := v.(string)
		if slices.ContainsFunc(lookAnswers, func(x [2]string) bool { return x[0] == a }) {
			best = append(best, a)
		}
	}
	if len(best) == 0 {
		return nil, errors.New("nothing was chosen")
	}
	return best, nil
}

// Settled is what really happens at a place where the first step suspected something: the suspected kind, unless the look
// saw nothing of the sort, and what else the look says. Its third answer can't add anything: a small AI likes to fill up all
// three. Without a look (no usable answer) the suspicion stands.
func Settled(suspected string, look []string) []string {
	if len(look) == 0 {
		return []string{suspected}
	}
	saw := func(list, answers []string) bool {
		return slices.ContainsFunc(list, func(a string) bool { return slices.Contains(answers, a) })
	}
	var out []string
	for _, k := range heavyKinds {
		if saw(k.is, look[:min(2, len(look))]) || k.key == suspected && (saw(k.is, look) || saw(k.near, look)) {
			out = append(out, k.key)
		}
	}
	return out
}

// Around is the place a quote from words[from:to] of a book is from, or "" if it isn't there. It comes with 120 words of the
// book on either side, also beyond from and to: a scene that was cut in two is seen whole. A small AI copies loosely, so a
// few of its words in a row are enough.
func Around(words []string, from, to int, quote string) string {
	const around = 120
	var in []string
	var at []int
	for i := from; i < to; i++ {
		if w := letters(words[i]); w != "" {
			in, at = append(in, w), append(at, i)
		}
	}
	q := strings.Fields(quote)
	for i := range q {
		q[i] = letters(q[i])
	}
	q = slices.DeleteFunc(q, func(w string) bool { return w == "" })
	for _, n := range []int{8, 6, 5, 4, 3} {
		for start := 0; start+n <= len(q); start++ {
			for i := 0; i+n <= len(in); i++ {
				if slices.Equal(in[i:i+n], q[start:start+n]) {
					return strings.Join(words[max(0, at[i]-around):min(len(words), at[i]+len(q)+around)], " ")
				}
			}
		}
	}
	return ""
}

// letters is a word without its punctuation and capitals.
func letters(w string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, w)
}
