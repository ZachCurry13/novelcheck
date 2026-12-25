package facts

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Both forms are valid and in the instruction's order (the model writes in the form's order: the quote before the answer),
// and every answer that stands for a heavy scene is one the look can give.
func TestHeavyQuestionsFitTheirForms(t *testing.T) {
	find, look := string(FindSchema()), string(LookSchema())
	for _, form := range []string{find, look} {
		if !json.Valid([]byte(form)) {
			t.Fatalf("not JSON: %s", form)
		}
	}
	at := 0
	for _, k := range heavyKinds {
		here := strings.Index(find, `"`+k.key+`": {"type": "object", "required": ["quote", "answer"], "properties": {"quote"`)
		if here <= at || !strings.Contains(FindSystem, "\n"+k.key+": ") || HeavyLabel(k.key) == "" {
			t.Errorf("%s isn't asked about in its place", k.key)
		}
		at = here
		for _, a := range append(slices.Clone(k.is), k.near...) {
			if !strings.Contains(look, `"`+a+`"`) || !strings.Contains(LookSystem(), "\n"+a+": ") {
				t.Errorf("%s goes by %q, which the look can't say", k.key, a)
			}
		}
	}
}

// Every kind has to be judged, else it is no answer: a scene must not go missing without a word.
func TestParseFind(t *testing.T) {
	answer := func(violence string) string {
		return `Here: {"sex": {"quote": "none", "answer": "no"}, "violence": ` + violence + `, "death": {"quote": "the old king's grave", "answer": "mentioned"},
			"abuse": {"answer": "no"}, "self_harm": {"quote": "", "answer": "no"}}`
	}
	marks, err := ParseFind(answer(`{"quote": "he struck Orin down", "answer": "Happens "}`))
	if err != nil || !slices.Equal(marks, []Mark{{"violence", "he struck Orin down"}}) {
		t.Errorf("%v %v", marks, err)
	}
	if marks, err := ParseFind(answer(`{"quote": "none", "answer": "no"}`)); err != nil || len(marks) != 0 {
		t.Errorf("a quiet passage: %v %v", marks, err)
	}
	for _, bad := range []string{`{"quote": "he struck Orin down"}`, `{"quote": "he struck", "answer": "maybe"}`, `true`, `null`} {
		if marks, err := ParseFind(answer(bad)); err == nil {
			t.Errorf("%s counts as an answer: %v", bad, marks)
		}
	}
	if _, err := ParseFind("I can't help with that."); err == nil {
		t.Error("a refusal is no answer")
	}
}

// The look drops what it saw nothing of, adds what the first step called by another name, and never costs a scene when it
// has no answer.
func TestSettled(t *testing.T) {
	for _, c := range []struct{ suspected, look, want string }{
		{"violence", "quarrel sad", ""},
		{"violence", "killed", "violence death"},
		{"violence", "dies", "death"},
		{"violence", "attack cruelty killed", "violence abuse"},
		{"violence", "sex attack cruelty", "violence"},
		{"sex", "kissing sad sex", "sex"},
		{"violence", "self ill", "self_harm"},
		{"death", "earlier sad", "death"},
		{"death", "sad", ""},
		{"sex", "kissing", ""},
		{"sex", "kissing sex", "sex"},
		{"abuse", "attack", "violence abuse"},
		{"abuse", "quarrel", ""},
		{"self_harm", "ill", "self_harm"},
		{"death", "self", "death self_harm"},
		{"self_harm", "", "self_harm"},
	} {
		if got := strings.Join(Settled(c.suspected, strings.Fields(c.look)), " "); got != c.want {
			t.Errorf("%s, and the look says %q: got %q, want %q", c.suspected, c.look, got, c.want)
		}
	}
	best, err := ParseLook(`{"happens": "He hits Orin.", "best": ["attack", "a fight", 3]}`)
	if err != nil || !slices.Equal(best, []string{"attack"}) {
		t.Errorf("%v %v", best, err)
	}
	for _, bad := range []string{`{"happens": "He hits Orin.", "best": ["a fight"]}`, `{"best": "attack"}`, "no"} {
		if best, err := ParseLook(bad); err == nil {
			t.Errorf("%s counts as an answer: %v", bad, best)
		}
	}
}

// The place of a quote is found though the AI copies loosely, with the text around it as it stands in the book, also when
// the piece that was asked about ends right there.
func TestAround(t *testing.T) {
	text := strings.Fields(strings.Repeat("The snow fell. ", 100) + `"Don't," said Mira — but he struck Orin down with the lamp. ` + strings.Repeat("The wind blew. ", 100))
	for _, quote := range []string{"he struck Orin down with the lamp", "HE STRUCK ORIN DOWN... with a lamp", "dont said mira but he struck", "Then he struck Orin and ran"} {
		got := Around(text, 290, 312, quote)
		if n := len(strings.Fields(got)); !strings.Contains(got, `"Don't," said Mira — but he struck Orin down with the lamp.`) || n < 240 || n > 260 {
			t.Errorf("%q: %d words around %q", quote, n, got)
		}
	}
	for _, quote := range []string{"none", "", "Orin fell from the roof", "—"} {
		if got := Around(text, 0, len(text), quote); got != "" {
			t.Errorf("%q isn't in the text, got %q", quote, got)
		}
	}
	if got := Around(text, 312, len(text), "he struck Orin down"); got != "" {
		t.Errorf("not in this piece: %q", got)
	}
	if got := Around([]string{"He", "struck", "Orin", "down."}, 0, 4, "he struck Orin down"); got != "He struck Orin down." {
		t.Errorf("a short text: %q", got)
	}
}

// A part is cut into equal pieces that end with a sentence, and no word is lost.
func TestPieces(t *testing.T) {
	text := strings.Repeat("Mira saw that the snow fell on the wood. ", 221) // 1,989 words: the middle isn't the end of a sentence
	for in, want := range map[string]int{text: 2, text + text: 4, "Mira ran.": 1, "": 1, strings.Repeat("snow ", 2500): 3} {
		const before = 7 // the part before it
		words := strings.Fields(strings.Repeat("before ", before) + in + " after. after")
		from, to := before, len(words)-2
		got := Pieces(words, from, to)
		if len(got) != want || got[want-1] != to {
			t.Fatalf("%d words in pieces up to %v, want %d", to, got, want)
		}
		for _, end := range got {
			if end-from > HeavyWords+10 || strings.Contains(in, ".") && !strings.HasSuffix(words[end-1], ".") {
				t.Errorf("a piece of %d words ends with %q", end-from, words[end-1])
			}
			from = end
		}
	}
}
