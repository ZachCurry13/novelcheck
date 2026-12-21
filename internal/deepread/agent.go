package deepread

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A Deep Scan read by a helper (an AI app with an agent key) instead of the server's own AI. The helper is given one
// question at a time (a part of the book, then the second looks a part at level 3 or more gets, then the wrap-up), with
// the same instructions and the same checks as a scan the server runs itself, and its answers are kept like any scan's.

// Step is what the helper is asked to do next.
type Step struct {
	Stage    string `json:"stage"` // read | confirm | second | wrap_up | done
	BookID   int64  `json:"book_id"`
	Title    string `json:"title"`
	Part     int    `json:"part,omitempty"`
	Of       int    `json:"of,omitempty"`
	Label    string `json:"label,omitempty"`
	Rules    string `json:"rules,omitempty"`    // answer as if these were your own instructions
	Question string `json:"question,omitempty"` // the passage and what to answer about it
	Level    *int   `json:"level,omitempty"`    // done: the book's spice level
	Reason   string `json:"reason,omitempty"`
	Summary  string `json:"summary,omitempty"`
	Held     bool   `json:"held,omitempty"` // done: a big raise waits for a parent's review before it applies
	Next     string `json:"next"`           // what to do now
}

type agentPending struct {
	index int
	res   llm.PartResult
	stage string
}

// ErrAgentAnswer is an answer that can't be used; the helper may fix it and send it again.
var ErrAgentAnswer = errors.New("answer can't be used")

// agentParts splits the book for a helper: much bigger parts than a local model takes. Progress saved under another part
// size no longer matches (agentSaved compares labels), so that scan starts again from the first part.
func (r *Runner) agentParts(bookID int64) ([]Part, string, error) {
	path, ok := r.EPUBFor(bookID)
	if !ok {
		return nil, "", ErrNoEPUB
	}
	sections, err := readBody(path)
	if err != nil {
		return nil, "", err
	}
	return Split(sections, AgentWordsPerPart), path, nil
}

// AgentNext starts a Deep Scan for the helper, or goes on with the one it has, and says what to do next. Anyone who may
// start a Deep Scan can; others can only go on with one a parent already approved.
func (r *Runner) AgentNext(u *store.User, bookID int64) (Step, error) {
	if !u.MayUseAI() {
		return Step{}, errors.New("a parent hasn't turned on AI features for this account")
	}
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
		if !u.Can(store.AreaDeep) {
			return Step{}, errors.New("starting a Deep Scan needs a parent: ask them to start it, or to approve a request")
		}
		est := EstimateParts(parts)
		id, err := r.Store.StartAgentDeepRead(bookID, u.Username, est.Words, len(parts), est.Tokens)
		if err != nil {
			return Step{}, err
		}
		d, err = r.Store.DeepReadByID(id)
		if err != nil {
			return Step{}, err
		}
	case d.Source == "agent" && d.Status == "reading":
	case d.Status == "queued" && r.Store.TakeOverDeepRead(d.ID):
	default:
		return Step{}, fmt.Errorf("this book already has a Deep Scan (%s) waiting for approval or run by the server's own AI: leave it", d.Status)
	}
	return r.agentStep(d, book, parts)
}

// agentSaved is the parts finished so far, as long as they are still this book's parts.
func (r *Runner) agentSaved(d *store.DeepRead, parts []Part) []savedPart {
	var saved []savedPart
	if raw := r.Store.DeepProgress(d.ID); raw != "" {
		_ = json.Unmarshal([]byte(raw), &saved)
	}
	n := 0
	for n < len(saved) && n < len(parts) && saved[n].Label == parts[n].Label {
		n++
	}
	return saved[:n]
}

// agentStep is the question after the parts already read.
func (r *Runner) agentStep(d *store.DeepRead, book *store.Book, parts []Part) (Step, error) {
	saved := r.agentSaved(d, parts)
	i := len(saved)
	r.Store.TouchDeepRead(d.ID, i, len(parts))
	s := Step{BookID: book.ID, Title: book.Title, Of: len(parts)}
	if i < len(parts) {
		flags, _ := r.Store.CustomFlags()
		p := parts[i]
		s.Stage, s.Part, s.Label = "read", i+1, p.Label
		s.Rules, s.Question = llm.DeepPartSystem(flags), llm.DeepPartUser(book.Title, book.Author, p.Label, i+1, len(parts), p.Text)
		s.Next = "Read this part with the rules and answer in the JSON format they ask for, then call deep_scan_answer with stage \"read\"."
		return s, nil
	}
	a, notes := combine(parts, resultsOf(saved))
	lines := make([]string, 0, len(notes))
	for _, n := range notes {
		lines = append(lines, fmt.Sprintf("%s (level %d): %s", n.Label, n.Level, n.Note))
	}
	s.Stage, s.Rules = "wrap_up", llm.DeepWrapUpSystem
	s.Question = llm.DeepWrapUpUser(book.Title, book.Author, *a.SpiceLevel, lines, r.Store.Setting(store.KeyLanguage))
	s.Next = "Every part is read. Answer this in the JSON format it asks for, then call deep_scan_answer with stage \"wrap_up\"."
	return s, nil
}

func resultsOf(saved []savedPart) []llm.PartResult {
	out := make([]llm.PartResult, len(saved))
	for i, p := range saved {
		out[i] = p.Result
	}
	return out
}

// AgentAnswer takes the helper's answer for a stage and returns the next step. An answer that can't be used returns
// ErrAgentAnswer with the reason, and nothing is kept.
func (r *Runner) AgentAnswer(u *store.User, bookID int64, stage, answer, app string) (Step, error) {
	d := r.Store.OpenDeepRead(bookID)
	if d == nil || d.Source != "agent" || d.Status != "reading" {
		return Step{}, errors.New("no Deep Scan is open for this book: call deep_scan_next to start or go on")
	}
	book, err := r.Store.BookByID(bookID, nil)
	if err != nil {
		return Step{}, errors.New("no such book")
	}
	parts, _, err := r.agentParts(bookID)
	if err != nil {
		return Step{}, err
	}
	saved := r.agentSaved(d, parts)
	i := len(saved)
	if stage == "wrap_up" {
		return r.agentWrapUp(d, book, parts, saved, answer, app)
	}
	if i >= len(parts) {
		return Step{}, errors.New("every part is read: answer the wrap-up (stage \"wrap_up\")")
	}
	p := parts[i]
	r.agentMu.Lock()
	if r.agentPend == nil {
		r.agentPend = map[int64]*agentPending{}
	}
	pend := r.agentPend[d.ID]
	if pend != nil && pend.index != i {
		pend = nil
	}
	r.agentMu.Unlock()
	bad := func(err error) (Step, error) {
		return Step{}, fmt.Errorf("%w: %v. Answer again in exactly the format the rules ask for", ErrAgentAnswer, err)
	}
	var res llm.PartResult
	switch {
	case stage == "read":
		if res, err = llm.ParsePart(answer); err != nil {
			return bad(err)
		}
		if res.Level >= 3 {
			return r.agentAsk(d, book, p, i, &agentPending{index: i, res: res, stage: "confirm"})
		}
	case stage == "confirm" && pend != nil && pend.stage == "confirm":
		c, err := llm.ParseConfirm(answer)
		if err != nil {
			return bad(err)
		}
		res = pend.res
		res.Level = llm.ConfirmedLevel(res.Level, c, llm.VerifyOpenings(p.Text, c.SexSentences))
		if c.Evidence != "" {
			res.Evidence = c.Evidence
		}
		res.Scene = c.Scene
		if res.Level >= 4 {
			return r.agentAsk(d, book, p, i, &agentPending{index: i, res: res, stage: "second"})
		}
	case stage == "second" && pend != nil && pend.stage == "second":
		sec, err := llm.ParseSecond(answer)
		if err != nil {
			return bad(err)
		}
		res = pend.res
		if !sec.Described {
			res.Level = 3
		}
	default:
		return Step{}, errors.New("that stage doesn't fit what was asked: call deep_scan_next to be asked again")
	}
	if res.Level < 3 {
		res.Nudity, res.SoloActs, res.HeavyInnuendo = false, false, false
	}
	saved = append(saved, savedPart{Label: p.Label, Result: res, Digest: res.Digest})
	raw, _ := json.Marshal(saved)
	r.Store.SaveDeepProgress(d.ID, string(raw))
	r.agentMu.Lock()
	delete(r.agentPend, d.ID)
	r.agentMu.Unlock()
	return r.agentStep(d, book, parts)
}

// agentAsk keeps the part's answer so far and asks for the next look at it: a second reading of a part at level 3 or
// more, then (at 4 or more) whether the sex is described or only led up to, as the server's own scan does.
func (r *Runner) agentAsk(d *store.DeepRead, book *store.Book, p Part, i int, pend *agentPending) (Step, error) {
	r.agentMu.Lock()
	if r.agentPend == nil {
		r.agentPend = map[int64]*agentPending{}
	}
	r.agentPend[d.ID] = pend
	r.agentMu.Unlock()
	s := Step{Stage: pend.stage, BookID: book.ID, Title: book.Title, Part: i + 1, Label: p.Label}
	if pend.stage == "confirm" {
		s.Rules, s.Question = llm.DeepConfirmSystem, llm.DeepConfirmUser(book.Title, book.Author, p.Label, p.Text)
		s.Next = "This part may be spicy, so look at it again: answer in the JSON format asked, then call deep_scan_answer with stage \"confirm\"."
	} else {
		s.Rules, s.Question = llm.DeepSecondSystem, llm.DeepSecondUser(book.Title, book.Author, p.Label, p.Text)
		s.Next = "One more look at this part: answer in the JSON format asked, then call deep_scan_answer with stage \"second\"."
	}
	return s, nil
}

// agentWrapUp finishes the scan with the helper's short reason and summary: the same save as a scan the server runs.
func (r *Runner) agentWrapUp(d *store.DeepRead, book *store.Book, parts []Part, saved []savedPart, answer, app string) (Step, error) {
	if len(saved) < len(parts) {
		return Step{}, errors.New("not every part is read yet: call deep_scan_next")
	}
	reason, summary, ok := llm.ParseWrapUp(answer)
	if !ok {
		return Step{}, fmt.Errorf("%w: no reason and summary in the answer. Answer again in exactly the format the rules ask for", ErrAgentAnswer)
	}
	results := resultsOf(saved)
	digest := make([]store.DigestPart, len(saved))
	for i, p := range saved {
		digest[i] = store.DigestPart{Label: p.Label, Text: p.Digest}
	}
	prev := book.SpiceLevel
	a, notes := combine(parts, results)
	a.Model = store.DeepModelPrefix + store.AgentLabel(app)
	a.SpiceReason, a.SummaryVerdict = reason, summary
	r.Store.ClearDeepProgress(d.ID)
	_ = r.Store.SetDeepProgress(d.ID, len(parts), len(parts), "agent", prev)
	_ = r.Store.SaveDigest(book.ID, digest, "agent")
	if err := r.conclude(d, book, a, notes, results, prev); err != nil {
		return Step{}, err
	}
	done, _ := r.Store.DeepReadByID(d.ID)
	s := Step{Stage: "done", BookID: book.ID, Title: book.Title, Level: a.SpiceLevel, Reason: a.SpiceReason, Summary: a.SummaryVerdict,
		Held: done != nil && done.Held, Next: "The Deep Scan is finished and saved in NovelCheck. Tell the person the result."}
	if s.Held {
		s.Next = "The Deep Scan is finished, but it raises the rating a lot, so a parent must review it in NovelCheck before it applies. Tell the person that."
	}
	return s, nil
}
