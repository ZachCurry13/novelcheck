package deepread

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Note is what one part contained, shown in the book's window.
type Note struct {
	Label string `json:"label"`
	Level int    `json:"level"`
	Note  string `json:"note"`
	Scene string `json:"scene,omitempty"` // for the admin: what happens in the scene (parts at 3+)
	From  int    `json:"from"`            // where the part is in the book, in words (for the reader)
	To    int    `json:"to"`

	LeftOut bool `json:"left_out,omitempty"` // not read: a sample of another book or the like at the end of the file
}

// savedPart is one finished part of a scan, kept so a restart (or an AI app continuing later) can go on after it.
type savedPart struct {
	Label  string
	Words  int // 0 in progress saved before v2.1.102
	Result llm.PartResult
	Digest string
}

// savedParts is the parts of a scan finished so far, as long as they are still the book's parts: the same label and
// length. Another part size (another AI) or a changed file starts again where they differ, so nothing is skipped.
func (r *Runner) savedParts(id int64, parts []Part) []savedPart {
	var saved []savedPart
	if raw := r.Store.DeepProgress(id); raw != "" {
		_ = json.Unmarshal([]byte(raw), &saved)
	}
	n := 0
	for n < len(saved) && n < len(parts) && saved[n].Label == parts[n].Label && (saved[n].Words == parts[n].Words || saved[n].Words == 0) {
		n++
	}
	return saved[:n]
}

// partTries is how often a part is tried before the scan fails; retryWait
// grows with each try (5 s, 20 s).
const partTries = 3

var retryWait = 5 * time.Second

// scan reads one book part by part and saves the combined rating.
func (r *Runner) scan(ctx context.Context, d *store.DeepRead) error {
	if !r.Store.ClaimDeepRead(d.ID) {
		return nil
	}
	book, err := r.Store.BookByID(d.BookID, nil)
	if err != nil {
		return nil // the book was removed meanwhile
	}
	if err := r.checkFile(ctx, book); err != nil {
		return err
	}
	parts, _, err := r.Prepare(d.BookID)
	if err != nil {
		return err
	}
	flags, _ := r.Store.CustomFlags()
	system := llm.DeepPartSystem(flags)
	prev := book.SpiceLevel
	var results []llm.PartResult
	var digest []store.DigestPart
	model := d.Model                   // of the parts read before a restart, if any
	saved := r.savedParts(d.ID, parts) // a scan stopped by a restart goes on after the last part it finished
	for _, p := range saved {
		results = append(results, p.Result)
		digest = append(digest, store.DigestPart{Label: p.Label, Text: p.Digest})
	}
	for i := len(saved); i < len(parts); i++ {
		p := parts[i]
		if r.Store.DeepReadStatus(d.ID) == "cancelled" {
			return nil
		}
		_ = r.Store.SetDeepProgress(d.ID, i, len(parts), model, prev)
		var res llm.PartResult
		// Up to 3 tries: a model can fumble its JSON or loop once. A part that
		// is too long for the AI (it says so, or read only the end) is split in two instead.
		for try := 1; ; try++ {
			res, model, err = ask(llm.Whole(ctx), r, book.ID, system, llm.DeepPartUser(book.Title, book.Author, p.Label, i+1, len(parts), p.Text),
				func(out string) (llm.PartResult, error) { return llm.ParsePart(out) })
			if err == nil || ctx.Err() != nil || try == partTries {
				break
			}
			if llm.TooLong(err) {
				if a, b, ok := Halve(p); ok {
					parts = append(parts[:i], append([]Part{a, b}, parts[i+1:]...)...)
					p = a
					try-- // a split isn't a failed try; Halve stops at small parts
					continue
				}
			}
			if r.machineAway() {
				if r.cut.scan != d.ID || r.cut.part != i {
					r.cut = cutAt{scan: d.ID, part: i}
				}
				if r.cut.times++; r.cut.times%partTries != 0 {
					return errMachineAway // the Deep Scan machine went off: the scan waits for it
				}
				break // the third time at this very part: its text gets the connection cut, waiting won't help
			}
			if !sleep(ctx, time.Duration(try*try)*retryWait) {
				return nil
			}
		}
		if ctx.Err() != nil {
			return nil // shutting down: it resumes after the restart
		}
		if err == nil {
			res, err = r.confirm(ctx, book, p, res) // a second look before a part can count as 3 or more
		}
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return fmt.Errorf("part %d of %d (%s): %w", i+1, len(parts), p.Label, err)
		}
		results = append(results, res)
		digest = append(digest, store.DigestPart{Label: p.Label, Text: res.Digest})
		if len(results) == i+1 { // no part was split on the way: this one can be resumed from
			saved = append(saved, savedPart{Label: p.Label, Words: p.Words, Result: res, Digest: res.Digest})
			if raw, err := json.Marshal(saved); err == nil {
				r.Store.SaveDeepProgress(d.ID, string(raw))
			}
		}
	}
	_ = r.Store.SetDeepProgress(d.ID, len(parts), len(parts), model, prev)

	_ = r.Store.SaveDigest(book.ID, digest, model) // kept for questions about the book, whether or not the rating waits for an admin
	a, notes := combine(parts, results)
	a.Model = store.DeepModelPrefix + model
	a.SpiceReason, a.SummaryVerdict = r.wrapUp(ctx, book, *a.SpiceLevel, notes)
	return r.conclude(d, book, a, notes, results, prev)
}

// conclude saves a finished scan's combined rating: held for an admin after a big raise, else applied. The saved parts are
// forgotten only once that worked.
func (r *Runner) conclude(d *store.DeepRead, book *store.Book, a store.Analysis, notes []Note, results []llm.PartResult, prev *int) error {
	if a.SummaryVerdict == "" {
		a.SummaryVerdict = book.SummaryVerdict
	}
	if notes == nil {
		notes = []Note{} // saved as [] (a nil list would be saved as null, which the book page can't read)
	}
	if n, ok := r.leftOut(book.ID); ok {
		notes = append(notes, n)
	}
	raw, _ := json.Marshal(notes)
	if bigJump(prev, *a.SpiceLevel) || onePassage(prev, *a.SpiceLevel, results) {
		// A big raise waits for an admin, with the evidence, instead of applying.
		if err := r.Store.HoldDeepRead(d.ID, string(raw), a, *a.SpiceLevel); err != nil {
			return err
		}
		r.Store.ClearDeepProgress(d.ID)
		r.Store.Notify("warning", "deep-scan-review", fmt.Sprintf("Deep Scan suggests raising “%s” from spice level %d to %d. Review it before it applies.",
			book.Title, *prev, *a.SpiceLevel), "#/deepscan?review")
		return nil
	}
	if err := r.Store.SaveAnalysis(book.ID, a); err != nil {
		return err
	}
	if err := r.Store.FinishDeepRead(d.ID, "done", string(raw), "", a.SpiceLevel); err != nil {
		return err
	}
	r.Store.ClearDeepProgress(d.ID)
	r.announce(book.Title, prev, *a.SpiceLevel)
	return nil
}

// wrapUp asks for the short reason and the summary; if that fails, the
// note of the spiciest part serves as the reason.
func (r *Runner) wrapUp(ctx context.Context, book *store.Book, level int, notes []Note) (reason, summary string) {
	lines := make([]string, 0, len(notes))
	for _, n := range notes {
		lines = append(lines, fmt.Sprintf("%s (level %d): %s", n.Label, n.Level, n.Note))
	}
	type wrap struct{ reason, summary string }
	w, _, err := ask(ctx, r, book.ID, llm.DeepWrapUpSystem,
		llm.DeepWrapUpUser(book.Title, book.Author, level, lines, r.Store.Setting(store.KeyLanguage)),
		func(out string) (wrap, error) {
			rs, sm, ok := llm.ParseWrapUp(out)
			if !ok {
				return wrap{}, errors.New("no summary in the answer")
			}
			return wrap{rs, sm}, nil
		})
	if err == nil {
		return w.reason, w.summary
	}
	for _, n := range notes {
		if n.Level == level && n.Note != "" {
			return llm.ShortReason(n.Label + ": " + n.Note), ""
		}
	}
	return "", ""
}

// announce tells parents the result; a raised rating is a warning (it also
// goes to phones set to "Only problems").
func (r *Runner) announce(title string, prev *int, level int) {
	switch {
	case prev != nil && level > *prev:
		r.Store.Notify("warning", "deep-scan", fmt.Sprintf("Deep Scan raised “%s” from spice level %d to %d.", title, *prev, level), "#/deepscan")
	case prev != nil && level < *prev:
		r.Store.NotifyRoutine("deep-scan-done", fmt.Sprintf("Deep Scan lowered “%s” from spice level %d to %d.", title, *prev, level), "#/deepscan")
	default:
		r.Store.NotifyRoutine("deep-scan-done", fmt.Sprintf("Deep Scan finished: “%s” is spice level %d.", title, level), "#/deepscan")
	}
}

// ask tries the AIs in order (the Deep Scan model first, if one is set)
// until one gives an answer parse accepts. It returns the model used.
func ask[T any](ctx context.Context, r *Runner, bookID int64, system, user string, parse func(string) (T, error)) (T, string, error) {
	return askWith(ctx, r, r.aiChain(), bookID, system, user, parse)
}

// askWith is ask with the AIs to try given.
func askWith[T any](ctx context.Context, r *Runner, chain []store.AIConfig, bookID int64, system, user string, parse func(string) (T, error)) (T, string, error) {
	var zero T
	var errs []string
	for _, ai := range chain {
		client := llm.New(ai.Provider, ai.BaseURL, ai.APIKey, ai.JSONMode)
		for _, model := range ai.Models {
			cctx, cancel := context.WithTimeout(ctx, llm.Timeout(ai.BaseURL, r.Store.SettingInt(store.KeyLLMTimeoutSeconds)))
			start := time.Now()
			out, usage, err := client.Complete(cctx, model, system, user)
			cancel()
			if usage.Total() > 0 {
				_ = r.Store.RecordUsageCost(bookID, model, usage.PromptTokens, usage.CompletionTokens, ai, time.Since(start))
			}
			if err == nil {
				var v T
				if v, err = parse(out); err == nil {
					return v, model, nil
				}
			}
			if ctx.Err() != nil {
				return zero, "", ctx.Err()
			}
			errs = append(errs, fmt.Sprintf("%s AI (%s): %v", ai.Name, model, err))
			if llm.HostDown(err) || llm.TooLong(err) {
				break // a down or stuck server (or a part too long for it): on to the backup AI
			}
		}
	}
	if len(errs) == 0 {
		return zero, "", errors.New("no AI is set up")
	}
	return zero, "", errors.New(strings.Join(errs, "; "))
}

// aiChain is the main AI (with the Deep Scan model, if set) then the backup.
func (r *Runner) aiChain() []store.AIConfig {
	if ai, ok := r.Store.DeepAI(); ok {
		return []store.AIConfig{ai} // its own machine: scans wait for it rather than using another
	}
	ais := r.Store.AIConfigs()
	if m := strings.TrimSpace(r.Store.Setting(store.KeyDeepModel)); m != "" && len(ais) > 0 {
		ais[0].Models = []string{m}
	}
	return ais
}

// sleep waits d, or reports false if the app is shutting down.
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// checkFile compares the EPUB's own title and author with the book's before reading it. A different book (title and author
// both differ) stops the scan, so its rating cannot land on the wrong book; the same author with another title only warns.
func (r *Runner) checkFile(ctx context.Context, book *store.Book) error {
	path, ok := r.EPUBFor(book.ID)
	if !ok {
		return nil
	}
	fileTitle, fileAuthor, err := epub.Meta(path)
	if err != nil {
		return nil // Prepare says what is wrong with the file
	}
	stop, warn := wrongFile(book.Title, book.Author, fileTitle, fileAuthor)
	if (stop || warn) && r.OnWrongFile != nil { // its first pages settle it when they can: the book is renamed to what the file is, or the metadata was only odd
		old := book.Title
		switch title, author, verdict := r.OnWrongFile(ctx, book); verdict {
		case FileAgrees:
			return nil
		case FileIs:
			r.Store.Notify("info", "deep-scan-fixed", fmt.Sprintf("The file for “%s” is really “%s” by %s: its first pages say so. It was renamed in Calibre and the Deep Scan went on with the right book.", old, title, author), "#/library?book="+fmt.Sprint(book.ID))
			book.Title, book.Author = title, author
			return nil
		}
	}
	switch {
	case stop:
		msg := fmt.Sprintf("Deep Scan stopped: the EPUB for “%s” says it is “%s” by %s. It looks like the wrong file: check it in Calibre.", book.Title, fileTitle, fileAuthor)
		if other := r.Store.LibraryBookByKey(store.NormKey(fileTitle, fileAuthor)); other > 0 && other != book.ID {
			msg += fmt.Sprintf(" That title is also in your library (book #%d).", other)
		}
		r.Store.Notify("warning", "deep-scan-wrong-file", msg, "#/library?book="+fmt.Sprint(book.ID))
		return errors.New(msg)
	case warn:
		r.Store.Notify("warning", "deep-scan-title", fmt.Sprintf("Deep Scan is reading “%s”, but the file says its title is “%s” (same author). If that is not the same book, fix the file in Calibre; the rating would be for the file's book.", book.Title, fileTitle),
			"#/library?book="+fmt.Sprint(book.ID))
	}
	return nil
}
