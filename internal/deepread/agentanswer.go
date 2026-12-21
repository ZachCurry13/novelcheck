package deepread

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// agentPending is what an AI app answered that isn't saved yet, because the first of it waits for a second look.
type agentPending struct {
	index int              // the part that waits
	stage string           // for: confirm | second
	res   []llm.PartResult // its answer so far, and the answers for the parts after it from the same call
}

// AgentAnswer takes the AI app's answer to the question agentStep asked and returns the next one. part is the part the
// app says it answers (0: it didn't say). An answer that can't be used returns ErrAgentAnswer with the reason; an answer
// to another question (a call sent twice, or an old one) returns the open question again. Both save nothing.
func (r *Runner) AgentAnswer(u *store.User, bookID int64, stage string, part int, answer, app string) (Step, error) {
	if !u.Can(store.AreaDeep) {
		return Step{}, errAgentAccess
	}
	r.agentMu.Lock()
	defer r.agentMu.Unlock()
	book, err := r.Store.BookByID(bookID, nil)
	if err != nil {
		return Step{}, errors.New("no such book")
	}
	d := r.Store.OpenDeepRead(bookID)
	if d == nil || d.Source != "agent" || d.Status != "reading" {
		return r.agentClosed(book)
	}
	parts, _, err := r.agentParts(bookID)
	if err != nil {
		return Step{}, err
	}
	asked := r.agentStep(d.ID, book, parts)
	if stage != asked.Stage || part > 0 && asked.Part > 0 && part != asked.Part {
		asked.Next = "That answer was for another question, so nothing was saved. This is the open question. " + asked.Next
		return asked, nil
	}
	bad := func(err error) (Step, error) {
		return Step{}, fmt.Errorf("%w: %v. Answer again in exactly the format the rules ask for", ErrAgentAnswer, err)
	}
	saved := r.savedParts(d.ID, parts)
	i := len(saved)
	var res []llm.PartResult // for part i and the ones after it
	switch stage {
	case "wrap_up":
		reason, summary, ok := llm.ParseWrapUp(answer)
		if !ok {
			return bad(errors.New("no spice_reason and summary_verdict in it"))
		}
		return r.agentFinish(d, book, parts, saved, reason, summary, app)
	case "read":
		if res, err = llm.ParseParts(answer, min(2, len(parts)-i)); err != nil {
			return bad(err)
		}
	case "confirm":
		c, err := llm.ParseConfirm(answer)
		if err != nil {
			return bad(err)
		}
		res = r.agentPend[d.ID].res
		res[0] = confirmed(res[0], c, parts[i].Text)
	case "second":
		s, err := llm.ParseSecond(answer)
		if err != nil {
			return bad(err)
		}
		res = r.agentPend[d.ID].res
		res[0] = seconded(res[0], s)
	}
	r.agentTake(d.ID, parts, saved, res, stage)
	return r.agentStep(d.ID, book, parts), nil
}

// agentTake saves the answers in order, up to the first that needs another look: at level 3 or more a second reading, then
// at 4 or more whether the sex is described or only led up to (as Runner.confirm does for the server's own AI).
func (r *Runner) agentTake(id int64, parts []Part, saved []savedPart, res []llm.PartResult, stage string) {
	delete(r.agentPend, id)
	for len(res) > 0 {
		look := ""
		if stage == "read" && res[0].Level >= 3 {
			look = "confirm"
		} else if stage == "confirm" && res[0].Level >= 4 {
			look = "second"
		}
		if look != "" {
			r.agentPend[id] = &agentPending{index: len(saved), stage: look, res: res}
			break
		}
		p, one := parts[len(saved)], settled(res[0])
		saved = append(saved, savedPart{Label: p.Label, Words: p.Words, Result: one, Digest: one.Digest})
		res, stage = res[1:], "read" // the ones after it have only been read
	}
	raw, _ := json.Marshal(saved)
	r.Store.SaveDeepProgress(id, string(raw))
}

// agentFinish ends the scan with the app's short reason and summary: the same save as a scan the server runs.
func (r *Runner) agentFinish(d *store.DeepRead, book *store.Book, parts []Part, saved []savedPart, reason, summary, app string) (Step, error) {
	results := resultsOf(saved)
	digest := make([]store.DigestPart, len(saved))
	for i, p := range saved {
		digest[i] = store.DigestPart{Label: p.Label, Text: p.Digest}
	}
	name, prev := store.AgentLabel(app), book.SpiceLevel
	a, notes := combine(parts, results)
	a.Model = store.DeepModelPrefix + name
	a.SpiceReason, a.SummaryVerdict = reason, summary
	_ = r.Store.SetDeepProgress(d.ID, len(parts), len(parts), name, prev)
	_ = r.Store.SaveDigest(book.ID, digest, name)
	if err := r.conclude(d, book, a, notes, results, prev); err != nil {
		return Step{}, err
	}
	done, err := r.Store.DeepReadByID(d.ID)
	return agentDone(book, a.SpiceLevel, reason, summary, err == nil && done.Held), nil
}

func agentDone(book *store.Book, level *int, reason, summary string, held bool) Step {
	s := Step{Stage: "done", BookID: book.ID, Title: book.Title, Level: level, Reason: reason, Summary: summary, Held: held,
		Next: "The Deep Scan is finished and saved in NovelCheck. Tell the person the result."}
	if held {
		s.Next = "The Deep Scan is finished, but it raises the rating a lot, so an admin must review it in NovelCheck (Admin, Deep Scan) before it applies. Tell the person that."
	}
	return s
}

// agentClosed answers an app whose scan is no longer open: the result (again) when it finished, else what became of it, so
// it doesn't start the whole book over by itself.
func (r *Runner) agentClosed(book *store.Book) (Step, error) {
	last := r.Store.LatestDeepRead(book.ID)
	switch {
	case last != nil && last.Source == "agent" && last.Status == "done" && last.Held:
		return agentDone(book, last.ProposedLevel, "", "", true), nil
	case last != nil && last.Source == "agent" && last.Status == "done":
		return agentDone(book, last.NewLevel, book.SpiceReason, book.SummaryVerdict, false), nil
	case last != nil && last.Status == "cancelled":
		return Step{}, errors.New("this book's Deep Scan was stopped: tell the person, and start it again with deep_scan_next only if they ask")
	}
	return Step{}, errors.New("no Deep Scan by an AI app is open for this book: start one with deep_scan_next only if the person asked for it")
}
