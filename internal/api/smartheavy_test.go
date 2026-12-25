package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// heavyAnswer is the first question's answer: these kinds happen, at this quote.
func heavyAnswer(quote string, happens ...string) string {
	m := map[string]map[string]string{}
	for _, k := range []string{"sex", "violence", "death", "abuse", "self_harm"} {
		m[k] = map[string]string{"quote": "none", "answer": "no"}
		if slices.Contains(happens, k) {
			m[k] = map[string]string{"quote": quote, "answer": "happens"}
		}
	}
	out, _ := json.Marshal(m)
	return string(out)
}

// asked is which of the two questions about heavy scenes it is, and the words it is about.
func asked(body string) (find, look bool, words []string) {
	_, passage, _ := strings.Cut(body, `Passage:\n`)
	passage, _, _ = strings.Cut(passage, `"`)
	return strings.Contains(body, "You check content warnings"), strings.Contains(body, "You sort short passages"), strings.Fields(passage)
}

func checkOnce(t *testing.T, s *Server, id int64) {
	t.Helper()
	if at, err := s.smartCheckBook(context.Background(), id, s.localAIs(), -1); err != nil {
		t.Fatalf("part %d would wait for the AI: %v", at, err)
	}
}

func places(list []heavyPlace) string {
	var out []string
	for _, h := range list {
		out = append(out, fmt.Sprintf("%.2f %s", h.From, strings.Join(h.What, "+")))
	}
	return strings.Join(out, ", ")
}

// A read book is looked through for heavy scenes, a thousand words or so at a time, and then only the place the AI names
// decides, with the words around it, also from the piece before or after. What an older version put there isn't shown. The AI
// goes off in the middle: what was looked through is kept and shown, and isn't asked about again.
func TestSmartChecksForHeavyScenes(t *testing.T) {
	finds, words, looks, breakAt, label := 0, 0, []int{}, 6, ""
	s, id := smartBook(t, func(w http.ResponseWriter, body string) {
		find, look, passage := asked(body)
		n := len(passage)
		if find {
			finds++
			label = partAsked(body)
		}
		if look {
			looks = append(looks, n)
		}
		switch {
		case find && finds == breakAt:
			cut(w)
		case find && n > 1100, look && n > 260:
			t.Errorf("asked about %d words at once", n)
		case find:
			words += n
			if strings.Contains(label, "(1/") {
				say(w, heavyAnswer("on the QUIET wood; Orin", "violence", "sex"))
			} else {
				say(w, heavyAnswer("none"))
			}
		case look && strings.HasPrefix(label, "Chapter One"):
			say(w, `{"happens": "They argue.", "best": ["quarrel", "kissing"]}`)
		case look:
			say(w, `{"happens": "Orin is struck down.", "best": ["killed", "sad"]}`)
		default:
			say(w, smartAnswer(body))
		}
	})
	_ = s.Store.SetSetting(store.KeyLocalContext, "4096") // two parts a chapter, each in two pieces
	readOnce(t, s, id)
	s.Store.DB.MustExec(`UPDATE book_parts SET heavy = 'sex' WHERE book_id = ?`, id)
	saw := func(want string, upTo float64) {
		t.Helper()
		if page := smartPage(t, s, id); places(page.Heavy) != want || page.CheckedTo != upTo {
			t.Errorf("the page says %q up to %v, want %q up to %v", places(page.Heavy), page.CheckedTo, want, upTo)
		}
	}
	saw("", 0)
	if at, err := s.smartCheckBook(context.Background(), id, s.localAIs(), -1); err == nil || at != 2 {
		t.Errorf("stopped at part %d: %v", at, err)
	}
	saw("", 0.5)
	words = 0
	checkOnce(t, s, id)
	saw("0.50 a death+violence", 1)
	if words != 3002 || finds != 10 { // the second chapter
		t.Errorf("went on with %d words, %d questions in all", words, finds)
	}
	if len(looks) != 5 || looks[0] > 200 || slices.Min(looks[1:]) < 240 { // only the book's first page has nothing before it
		t.Errorf("looked at places of %v words", looks)
	}
	if checkOnce(t, s, id); finds != 10 {
		t.Error("looked through twice")
	}
	if do, _ := s.smartNext(); do != nil {
		t.Error("there is nothing left to do")
	}
	s.Store.DB.MustExec(`UPDATE book_parts SET checked = '' WHERE idx > 0`)
	_ = s.Store.SetSetting(store.KeySmartRead, "") // switched off: it stops after the part it is at
	if checkOnce(t, s, id); finds != 12 || s.Store.CountToCheck() != 1 {
		t.Errorf("switched off, but asked %d more questions", finds-10)
	}
}

// What gets no usable answer is asked about in halves, a place without a second answer keeps its mark, and a part that
// never gets an answer doesn't stop the rest: the page says so. At the next start only the part with unusable answers is
// asked about again.
func TestSmartChecksWhatItCan(t *testing.T) {
	questions, label, better := map[string]int{}, "", false
	var halved [][]string
	s, id := smartBook(t, func(w http.ResponseWriter, body string) {
		find, look, passage := asked(body)
		if find {
			label = partAsked(body)
			questions[label]++
		}
		if find && strings.HasPrefix(label, "Chapter Two (2/") {
			halved = append(halved, passage)
		}
		switch {
		case find && strings.HasPrefix(label, "Chapter One (2/"):
			cut(w)
		case find && strings.HasPrefix(label, "Chapter Two (2/") && len(halved) == 1, find && strings.HasPrefix(label, "Chapter Two (3/") && !better:
			say(w, "I can't help with that.")
		case find && strings.HasPrefix(label, "Chapter Two (2/"), find && strings.HasPrefix(label, "Chapter Two (4/"):
			say(w, heavyAnswer("Orin waited. Mira saw", "death"))
		case look && strings.HasPrefix(label, "Chapter Two (4/"):
			say(w, "Hard to say.")
		case look:
			say(w, `{"happens": "Orin dies.", "best": ["dies"]}`)
		default:
			say(w, smartAnswer(body))
		}
	})
	readOnce(t, s, id)
	goOn(t, s, id, s.smartCheckBook)
	page := smartPage(t, s, id)
	if got := places(page.Heavy); got != "0.09 a part the AI couldn't check, 0.59 a death, 0.67 a part the AI couldn't check, 0.76 a death" || page.CheckedTo != 1 {
		t.Errorf("%s, up to %v", got, page.CheckedTo)
	}
	if len(questions) != 12 || questions["Chapter One (2/6)"] != smartTries || questions["Chapter Two (2/6)"] != 3 || questions["Chapter One (3/6)"] != 1 {
		t.Errorf("asked %v", questions)
	}
	if !slices.Equal(halved[0], append(halved[1], halved[2]...)) {
		t.Errorf("the halves of %d words have %d and %d", len(halved[0]), len(halved[1]), len(halved[2]))
	}
	clear(questions)
	better = true
	s.Store.RetryFacts()
	checkOnce(t, s, id)
	if got := places(smartPage(t, s, id).Heavy); got != "0.09 a part the AI couldn't check, 0.59 a death, 0.76 a death" || len(questions) != 1 {
		t.Errorf("after a restart: %s, asked %v", got, questions)
	}
}

// A router that cuts the connection over a sentence also keeps the server from the AI for a while afterward. So the third
// time the part is left at once, without asking about the rest of it.
func TestSmartChecksPastABlockedPart(t *testing.T) {
	tries := 0
	s, id := smartBook(t, func(w http.ResponseWriter, body string) {
		if find, _, _ := asked(body); find && strings.HasPrefix(partAsked(body), "Chapter One (1/") {
			tries++
			cut(w)
			return
		}
		say(w, smartAnswer(body))
	})
	_ = s.Store.SetSetting(store.KeyLocalContext, "4096") // the part is asked about in two pieces
	readOnce(t, s, id)
	goOn(t, s, id, s.smartCheckBook)
	if page := smartPage(t, s, id); places(page.Heavy) != "0.00 a part the AI couldn't check" || page.CheckedTo != 1 || tries != smartTries {
		t.Errorf("%d tries, the page says %q up to %v", tries, places(page.Heavy), page.CheckedTo)
	}
}

// Books on a Nightstand are looked through right away, the others when every book is read. A book the AI has no usable
// answers for is left for the next start, and a sample of another book that an older version read isn't this book's.
func TestSmartChecksNightstandBooksFirst(t *testing.T) {
	broken := map[string]int{}
	s, wanted := smartBook(t, func(w http.ResponseWriter, body string) {
		if find, _, _ := asked(body); find && strings.Contains(body, "Book: Broken by") {
			broken[partAsked(body)]++
			say(w, "I can't help with that.")
			return
		} else if find && strings.Contains(body, "Excerpt from") {
			t.Error("asked about the sample")
		}
		say(w, smartAnswer(body))
	}, "Excerpt from The Next Door")
	path, _ := s.Deep.EPUBFor(wanted)
	more := func(title string) int64 {
		cal, _ := s.Store.EnsureCatalog(store.CalibreCatalogName, "calibre")
		id, _ := s.Store.UpsertBook(title, "A. Writer", "", "")
		_ = s.Store.AddCopy(cal, id, path, "epub", "1")
		return id
	}
	reader, err := s.Store.CreateUser("reader", "x", "admin")
	if err != nil {
		t.Fatal(err)
	}
	bad, taken := more("Broken"), more("Taken Off")
	for _, id := range []int64{wanted, bad, taken} {
		readOnce(t, s, id)
	}
	_ = s.Store.Enqueue(reader.ID, taken)
	s.Store.HideQueuedBook(reader.ID, taken)
	_ = s.Store.Enqueue(reader.ID, wanted)
	s.Store.DB.MustExec(`UPDATE book_parts SET recap = 'Someone else''s story.', why = '', heavy = 'sex' WHERE book_id = ? AND idx = 12`, wanted)
	unread := more("Unread")

	var order []int64
	for range 10 {
		do, id := s.smartNext()
		if do == nil {
			break
		}
		order = append(order, id)
		if _, err := do(context.Background(), id, s.localAIs(), -1); err != nil {
			t.Fatal(err)
		}
	}
	if want := []int64{wanted, unread, unread, taken, bad}; !slices.Equal(order, want) {
		t.Errorf("went through %v, want %v", order, want)
	}
	if page := smartPage(t, s, wanted); len(page.Heavy) != 0 || page.CheckedTo != 1 {
		t.Errorf("the sample counts: %+v", page.Heavy)
	}
	if len(broken) != 4 || s.Store.CountToCheck() != 0 {
		t.Errorf("asked about %d of 12 parts, %d books left", len(broken), s.Store.CountToCheck())
	}
	s.Store.RetryFacts()
	if do, id := s.smartNext(); do == nil || id != bad {
		t.Error("no other try after a restart")
	}
}
