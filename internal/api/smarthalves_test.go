package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// partAsked is the part a question asks the notes on ("" for any other question).
func partAsked(body string) string {
	if _, after, ok := strings.Cut(body, `by A. Writer\n`); ok && strings.Contains(body, "Passage:") {
		label, _, _ := strings.Cut(after, `\n`)
		return label
	}
	return ""
}

func readOnce(t *testing.T, s *Server, id int64) {
	t.Helper()
	if at, err := s.smartReadBook(context.Background(), id, s.localAIs(), -1); err != nil {
		t.Fatalf("part %d would wait for the AI: %v", at, err)
	}
}

// A part that is too long for the AI is read in halves, at once: it says so by its token count alone, and what it made of
// the end of the text isn't kept. The themes come from the first half.
func TestSmartReadsATooLongPartInHalves(t *testing.T) {
	label := ""
	s, id := smartBook(t, func(w http.ResponseWriter, body string) {
		notes := partAsked(body)
		if notes != "" {
			label = notes
		}
		whole := strings.Count(body, "Orin waited") > 25
		switch {
		case !strings.HasPrefix(label, "Chapter Two (2/"):
			say(w, smartAnswer(body))
		case whole: // it read the last hundred tokens
			answer := `{"recap": "Only the end.", "people": [], "heavy": ["abuse"]}`
			if notes == "" {
				answer = strings.NewReplacer("false", "true", `"no"`, `"main"`).Replace(smartAnswer(body)) // every theme it is asked about
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"usage": map[string]int{"prompt_tokens": 100, "completion_tokens": 20},
				"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}}})
		case strings.HasSuffix(notes, "(a)"):
			say(w, `{"recap": "Mira waits.", "people": [{"name": "Mira", "who": "a girl"}], "heavy": ["violence"]}`)
		case notes != "":
			say(w, `{"recap": "Orin comes.", "people": [{"name": "Orin", "who": "the keeper"}], "heavy": ["death", "violence"], "when": {"key": "winter", "clue": "The snow fell on the quiet wood"}}`)
		default:
			say(w, smartAnswer(body))
		}
	})
	readOnce(t, s, id)
	parts := s.Store.BookParts(id)
	p, other := parts[7], parts[8]
	if p.Recap != "Mira waits. Orin comes." || p.Heavy != "violence,death" || p.When != "winter" || strings.Count(p.People, `"name"`) != 2 {
		t.Errorf("the halves aren't put together: %+v", p)
	}
	if p.Themes != other.Themes || p.Themes == "" || p.Why != "" {
		t.Errorf("themes %q, a part like it has %q", p.Themes, other.Themes)
	}
}

// A finished book is read again for a part that was left out: by 2.1.103, which noted no reason, or for an answer that was
// no use, at the next start. Only that part is asked for, and the book stays in the smart library meanwhile. A part that a
// router blocked is left alone.
func TestSmartGoesBackForLeftOutParts(t *testing.T) {
	asked := 0
	s, id := smartBook(t, func(w http.ResponseWriter, body string) {
		if partAsked(body) != "" {
			asked++
		}
		say(w, smartAnswer(body))
	})
	readOnce(t, s, id)
	for _, c := range []struct {
		why          string
		start, again bool
	}{{"", false, true}, {store.NoUse, false, false}, {store.NoUse, true, true}, {store.NoAnswer, true, false}} {
		s.Store.DB.MustExec(`UPDATE book_parts SET recap = '', themes = '', why = ? WHERE book_id = ? AND idx = 4`, c.why, id)
		if c.start {
			s.Store.RetryFacts()
		}
		next, again := s.Store.NextToRead()
		if again != c.again || again && next != id || (s.Store.CountToRead() == 1) != c.again {
			t.Fatalf("%+v: asked again %v", c, again)
		}
		if f, _ := s.Store.Facts(id); f.DoneAt == 0 {
			t.Fatal("the book is gone from the smart library")
		}
		if !again {
			continue
		}
		asked = 0
		readOnce(t, s, id)
		if _, more := s.Store.NextToRead(); more || asked != 1 || s.Store.BookParts(id)[4].Recap == "" {
			t.Fatalf("%+v: asked for %d parts, still to read: %v", c, asked, more)
		}
	}
}

// A sample of the next book at the end of the file isn't read: its scenes are not this book's. The page says so, and the
// places stay those of the whole file. A book whose sample an earlier version read loses those parts, and its themes still
// come from the passages that were asked about then.
func TestSmartSkipsASampleOfAnotherBook(t *testing.T) {
	asked := 0
	s, id := smartBook(t, func(w http.ResponseWriter, body string) {
		if strings.Contains(body, "Excerpt from") {
			t.Error("asked about the sample")
		}
		if partAsked(body) != "" {
			asked++
		}
		say(w, smartAnswer(body))
	}, "Excerpt from The Next Door")
	check := func() {
		t.Helper()
		f, _ := s.Store.Facts(id)
		parts := s.Store.BookParts(id)
		end := parts[len(parts)-1]
		if f.Parts != 12 || f.Words < 9000 || len(parts) != 13 || end.Why != store.NotTheBook || end.Label != "Excerpt from The Next Door" || end.From < 0.66 || end.From > 0.67 || end.To != 1 {
			t.Fatalf("%+v, %d parts, the last %+v", f, len(parts), end)
		}
		if s.Store.ThemeShares(id)["winter"] < 0.99 {
			t.Errorf("the themes changed: %v", s.Store.ThemeShares(id))
		}
		page := smartPage(t, s, id)
		if !strings.HasPrefix(page.Recap[12].Text, "(Not read from here on: Excerpt from The Next Door.") || !strings.Contains(page.Heavy[len(page.Heavy)-1].What[0], "sample of another book") {
			t.Errorf("the page doesn't say what wasn't read: %+v", page)
		}
	}
	readOnce(t, s, id)
	check()
	for i := 12; i < 18; i++ { // as 2.1.103 left it: the sample was read, one part was left out
		_ = s.Store.SavePart(id, store.BookPart{Idx: i, Words: 500, Recap: "Someone else's story.", People: "[]", Heavy: "sex"})
	}
	s.Store.DB.MustExec(`UPDATE book_parts SET recap = '', themes = '' WHERE book_id = ? AND idx = 4`, id)
	s.Store.DB.MustExec(`UPDATE book_parts SET themes = '' WHERE book_id = ? AND idx IN (1, 7, 10)`, id) // not among its 12 samples of 18 parts
	asked = 0
	readOnce(t, s, id)
	if asked != 1 {
		t.Errorf("asked for %d parts", asked)
	}
	check()
}
