package deepread

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A Deep Scan read by an AI app (through the connector or with an agent key) instead of the server's own AI. The app gets
// one question at a time (parts of the book, then the second looks a part at level 3 or more gets, then the wrap-up) with
// the part size, instructions and checks of a scan the server runs with a cloud AI, and its answers are kept like any
// scan's (agentanswer.go). Only who may start Deep Scans can do this: the book's text goes to that app, and its answers
// decide the rating.

// Step is what the AI app is asked to do next.
type Step struct {
	Stage    string `json:"stage"` // read | confirm | second | wrap_up | done
	BookID   int64  `json:"book_id"`
	Title    string `json:"title"`
	Part     int    `json:"part,omitempty"` // the (first) part the question is about
	Of       int    `json:"of,omitempty"`
	Label    string `json:"label,omitempty"`
	Rules    string `json:"rules,omitempty"`    // answer as if these were your own instructions
	Question string `json:"question,omitempty"` // the passage and what to answer about it
	Level    *int   `json:"level,omitempty"`    // done: the book's spice level
	Reason   string `json:"reason,omitempty"`
	Summary  string `json:"summary,omitempty"`
	Held     bool   `json:"held,omitempty"` // done: a big raise waits for an admin's review before it applies
	Next     string `json:"next"`           // what to do now
}

// ErrAgentAnswer is an answer that can't be used; the app may fix it and send it again.
var ErrAgentAnswer = errors.New("answer can't be used")

var errAgentAccess = errors.New("only an admin who may start Deep Scans can have an AI app read a book: ask one to do it, or request a Deep Scan in NovelCheck")

// bookText is a file's parts, as long as the file stays the same.
type bookText struct {
	path  string
	size  int64
	mod   time.Time
	parts []Part
}

// agentParts splits the book for the app. The caller holds agentMu.
func (r *Runner) agentParts(bookID int64) ([]Part, string, error) {
	path, ok := r.EPUBFor(bookID)
	if !ok {
		return nil, "", ErrNoEPUB
	}
	st, err := os.Stat(path)
	if err != nil {
		return nil, "", err
	}
	if t := r.agentText; t.path == path && t.size == st.Size() && t.mod.Equal(st.ModTime()) {
		return t.parts, path, nil
	}
	sections, err := readBody(path)
	if err != nil {
		return nil, "", err
	}
	r.agentText = bookText{path, st.Size(), st.ModTime(), Split(sections, CloudWordsPerPart)}
	return r.agentText.parts, path, nil
}

// AgentNext starts a Deep Scan for the app, or goes on with the one it has, and says what to do next.
func (r *Runner) AgentNext(u *store.User, bookID int64) (Step, error) {
	if !u.Can(store.AreaDeep) {
		return Step{}, errAgentAccess
	}
	r.agentMu.Lock()
	defer r.agentMu.Unlock()
	book, err := r.Store.BookByID(bookID, u)
	if err != nil {
		return Step{}, errors.New("no such book")
	}
	parts, path, err := r.agentParts(bookID)
	if err != nil {
		return Step{}, err
	}
	if fileTitle, fileAuthor, err := epub.Meta(path); err == nil {
		if stop, _ := wrongFile(book.Title, book.Author, fileTitle, fileAuthor); stop {
			return Step{}, fmt.Errorf("the file for this book says it is %q by %s: it looks like the wrong file, so it was not read (check it in Calibre)", fileTitle, fileAuthor)
		}
	}
	d := r.Store.OpenDeepRead(bookID)
	switch {
	case d == nil:
		est := EstimateParts(parts)
		id, err := r.Store.StartAgentDeepRead(bookID, u.Username, est.Words, len(parts), est.Tokens)
		if err != nil {
			return Step{}, err
		}
		if d, err = r.Store.DeepReadByID(id); err != nil {
			return Step{}, err
		}
	case d.Source == "agent" && d.Status == "reading":
	case d.Status == "queued" && r.Store.TakeOverDeepRead(d.ID):
	default:
		return Step{}, fmt.Errorf("this book already has a Deep Scan (%s) waiting for approval or run by the server's own AI: leave it", d.Status)
	}
	return r.agentStep(d.ID, book, parts), nil
}

// agentStep is the question to ask now: the second look a part is waiting for, the next two parts, or the wrap-up. Two parts
// at a time, because an AI app may make only about ten calls a turn; each still gets its own answer, as the checks count parts.
func (r *Runner) agentStep(id int64, book *store.Book, parts []Part) Step {
	saved := r.savedParts(id, parts)
	i := len(saved)
	r.Store.TouchDeepRead(id, i, len(parts))
	s := Step{BookID: book.ID, Title: book.Title, Of: len(parts)}
	if i == len(parts) {
		a, notes := combine(parts, resultsOf(saved))
		lines := make([]string, 0, len(notes))
		for _, n := range notes {
			lines = append(lines, fmt.Sprintf("%s (level %d): %s", n.Label, n.Level, n.Note))
		}
		s.Stage, s.Rules = "wrap_up", llm.DeepWrapUpSystem
		s.Question = llm.DeepWrapUpUser(book.Title, book.Author, *a.SpiceLevel, lines, r.Store.Setting(store.KeyLanguage))
		s.Next = `Every part is read. Answer this in the JSON format it asks for, then call deep_scan_answer with stage "wrap_up".`
		return s
	}
	p := parts[i]
	s.Part, s.Label = i+1, p.Label
	pend := r.agentPend[id]
	switch {
	case pend != nil && pend.index == i && pend.stage == "confirm":
		s.Stage, s.Rules, s.Question = "confirm", llm.DeepConfirmSystem, llm.DeepConfirmUser(book.Title, book.Author, p.Label, p.Text)
		s.Next = "This part may be spicy, so look at it again and answer in the JSON format asked."
	case pend != nil && pend.index == i:
		s.Stage, s.Rules, s.Question = "second", llm.DeepSecondSystem, llm.DeepSecondUser(book.Title, book.Author, p.Label, p.Text)
		s.Next = "One more look at this part: answer in the JSON format asked."
	default:
		flags, _ := r.Store.CustomFlags()
		s.Stage, s.Rules = "read", llm.DeepPartSystem(flags)
		s.Question = llm.DeepPartUser(book.Title, book.Author, p.Label, i+1, len(parts), p.Text)
		s.Next = "Read this part with the rules and answer in the JSON format they ask for."
		if i+1 < len(parts) {
			q := parts[i+1]
			s.Label += " and " + q.Label
			s.Question += "\n\n==========\n\n" + llm.DeepPartUser(book.Title, book.Author, q.Label, i+2, len(parts), q.Text)
			s.Next = fmt.Sprintf("These are two parts, %d and %d. Judge each one by itself with the rules, as if you had been given only that one. "+
				"Answer with one JSON list of two answers in the format the rules ask for, part %d first: [{...}, {...}].", i+1, i+2, i+1)
		}
	}
	s.Next += fmt.Sprintf(" Then call deep_scan_answer with stage %q and part %d.", s.Stage, s.Part)
	return s
}

func resultsOf(saved []savedPart) []llm.PartResult {
	out := make([]llm.PartResult, len(saved))
	for i, p := range saved {
		out[i] = p.Result
	}
	return out
}
