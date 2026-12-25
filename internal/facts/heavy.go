package facts

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

// Heavy scenes are found in two steps: a question that names a place for each kind, then a look at just that place, which
// doesn't say what is suspected there. Measured with llama3.1:8b on passages whose answers were written down first. As one
// more field of the notes, where it was until 2.1.107, a mark stood on more than half of the quiet passages, and almost one
// scene in three was missed.

// HeavyWords is how much text the first step is asked about at a time: given more, a small AI goes by the beginning.
const HeavyWords = 1000

// Pieces cuts a part of a book, words[from:to], for the first step, into equal pieces that end with a sentence: where each
// one ends.
func Pieces(words []string, from, to int) []int {
	var ends []int
	for n := (to - from + HeavyWords - 1) / HeavyWords; n > 1; n-- {
		at := from + (to-from)/n
		if more := slices.IndexFunc(words[at:min(at+100, to)], endsSentence); more >= 0 {
			at += more + 1
		}
		ends, from = append(ends, at), at
	}
	return append(ends, to)
}

// heavyKinds are the heavy scenes a reader is warned of, with the look's answers that are such a scene, also where another
// kind was suspected (is), and those that only let a suspicion stand (near). A scene that is missed is worse than a mark too
// many. Only the first step can bring up sex: each time the look did, it was wrong (a mugging, a dying policeman).
var heavyKinds = []struct {
	key, label string
	is, near   []string
}{
	{"sex", "a sex scene", nil, []string{"sex"}},
	{"violence", "violence", []string{"attack", "killed", "cruelty"}, nil},
	{"death", "a death", []string{"dies", "killed"}, []string{"earlier", "ill", "self"}},
	{"abuse", "abuse", []string{"cruelty"}, []string{"attack", "killed"}},
	{"self_harm", "self-harm or suicide", []string{"self"}, []string{"ill"}},
}

// HeavyLabel is a heavy key in plain words.
func HeavyLabel(key string) string {
	for _, k := range heavyKinds {
		if k.key == key {
			return k.label
		}
	}
	return ""
}

// FindSystem is the first step. The quote comes before the answer, so that the AI looks before it judges.
const FindSystem = `You check content warnings for one passage of a book. For each warning give "quote": "the words of the passage that show it best, copied exactly, or none" and then exactly one answer:
"happens"   - it really happens to someone in this passage, while we read
"mentioned" - it is only talked about, remembered, feared, threatened, planned or joked about, or it happened earlier
"no"        - it is not there
What counts:
sex: two people have sex in this passage, also when the text looks away. A kiss, love, a wedding, a baby or gossip is not sex.
violence: someone attacks, injures or kills a person or an animal. A threat, a quarrel, a game or an accident is not violence.
death: someone dies or is found dead in this passage. An old death, a grave, grief or the fear of dying is not.
abuse: someone is beaten, locked up, starved or terrorized by a person who has power over them. Strict rules, scolding or teasing is not abuse.
self_harm: someone hurts or kills themselves, or tries to. Sadness, illness or not eating is not self-harm.
Be strict: in most passages the answer is "no" or "mentioned". Reply with JSON only: {"<warning>": {"quote": "the words of the passage that show it best, copied exactly, or none", "answer": "happens, mentioned or no"}, ...}`

// FindSchema is the first step's shape, in the instruction's order.
func FindSchema() json.RawMessage {
	var keys, props []string
	for _, k := range heavyKinds {
		keys = append(keys, `"`+k.key+`"`)
		props = append(props, `"`+k.key+`": {"type": "object", "required": ["quote", "answer"], "properties": {"quote": {"type": "string", "maxLength": 160}, "answer": {"type": "string", "enum": ["happens", "mentioned", "no"]}}}`)
	}
	return json.RawMessage(`{"type": "object", "required": [` + strings.Join(keys, ", ") + `], "properties": {` + strings.Join(props, ", ") + `}}`)
}

// Mark is a heavy scene the first step says happens, and the words it goes by.
type Mark struct{ Key, Quote string }

// ParseFind reads the first step's answer. Every kind must have been judged: a scene must not go missing without a word.
func ParseFind(out string) ([]Mark, error) {
	m, err := object(out)
	if err != nil {
		return nil, err
	}
	var marks []Mark
	for _, k := range heavyKinds {
		v, _ := m[k.key].(map[string]any)
		answer, _ := v["answer"].(string)
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "happens":
			quote, _ := v["quote"].(string)
			marks = append(marks, Mark{k.key, quote})
		case "mentioned", "no":
		default:
			return nil, errors.New("no answer about " + k.label)
		}
	}
	return marks, nil
}
