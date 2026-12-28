package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The smart library reads books once, in the background, when an admin turns it on: one book at a time, only with
// AIs on the family's own computers, and only while no Deep Scan is waiting (those come first). Parts are saved as
// they are read, so a restart continues where it stopped.

var smartNow = struct {
	sync.Mutex
	doing      string // "Reading “Emma”"
	done, of   int
	waitingFor string
}{}

func smartStatus(doing string, done, of int, waiting string) {
	smartNow.Lock()
	smartNow.doing, smartNow.done, smartNow.of, smartNow.waitingFor = doing, done, of, waiting
	smartNow.Unlock()
}

// SmartReadLoop runs the background reading.
func (s *Server) SmartReadLoop(ctx context.Context) {
	s.Store.RetryFacts()
	var bad stuck
	for {
		wait := time.Minute
		if s.Store.SettingBool(store.KeySmartRead) && s.Deep != nil {
			ais := s.localAIs()
			_, deepWaiting := s.Store.NextDeepRead()
			switch {
			case len(ais) == 0:
				smartStatus("", 0, 0, "an AI on your own computer")
			case deepWaiting:
				smartStatus("", 0, 0, "the Deep Scans to finish")
			default:
				if do, id := s.smartNext(); do != nil {
					at, err := do(ctx, id, ais, bad.leave(id))
					if _, gone := s.Store.BookByID(id, nil); err != nil && gone == nil { // a book deleted or joined with another meanwhile is no error
						wait = bad.failed(id, at, err)
						smartStatus("", 0, 0, "the AI to answer")
					} else {
						bad = stuck{}
						wait = time.Second
					}
				} else {
					smartStatus("", 0, 0, "")
				}
			}
		} else {
			smartStatus("", 0, 0, "")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// smartReadBook reads one book part by part. An error means try again later, and comes with the part it happened at; a
// book that can't be read is noted. A part the AI has no usable answer for, even in halves, is given up, and so is part
// leave (see stuck) if it fails again: it is saved without a recap and the rest of the book is read. With more than a
// quarter of the parts given up, the book counts as one that can't be read. Its heavy scenes come later (smartheavy.go).
func (s *Server) smartReadBook(ctx context.Context, id int64, ais []store.AIConfig, leave int) (int, error) {
	giveUp := func(at int, err error) bool { return unusable(err) || at == leave && answered(err) }
	b, path, sections, err := s.smartText(id)
	if err != nil || len(sections) == 0 {
		return 0, err
	}
	system := facts.System(languageOr(s.Store.Setting(store.KeyLanguage)))
	size := deepread.WordsToFit(s.Store.SettingInt(store.KeyLocalContext), max(len(system), len(facts.AskSystem()))) // the theme question is the longer one

	body, extra, cut := epub.TrimBackMatter(sections) // a sample of the next book isn't this one
	parts := deepread.Split(body, size)
	if len(parts) == 0 {
		s.Store.FactsError(id, "no text in the file")
		return 0, nil
	}
	var all strings.Builder // the length, the level and the places stay those of the whole file, as in the reader
	for _, sc := range sections {
		all.WriteString(sc.Text + " ")
	}
	total := epub.Words(sections)
	words, grade := facts.Measure(all.String())
	s.Store.SaveMeasure(id, words, grade)
	have := map[int]store.BookPart{}
	for _, p := range s.Store.BookParts(id) {
		have[p.Idx] = p
	}
	model, seen, left := "", 0, 0
	// Counted with the back matter, as before 2.1.104, so that a book read in part keeps its samples.
	sampled := facts.Sample(len(deepread.Split(sections, size)))
	var counts []int // the sampled parts' words and themes: what the book's shares are worked out from
	var themes [][]string
	var recaps []string
	whens := make([]string, len(parts)) // when each part is set (every part says)
	note := func(i, words int, found []string, recap string) {
		if sampled[i] {
			counts, themes, recaps = append(counts, words), append(themes, found), append(recaps, recap)
		}
	}
	for i, p := range parts {
		from := float64(seen) / float64(total)
		seen += p.Words
		if old, ok := have[i]; ok && old.Words == p.Words && (old.Recap != "" || old.Why != "") { // read or given up before
			if old.Recap == "" {
				left++
				continue
			}
			if old.Why == "" {
				note(i, p.Words, splitList(old.Themes), old.Recap)
			}
			whens[i] = old.When
			continue
		}
		smartStatus("Reading “"+b.Title+"”", i, len(parts), "")
		why := ""
		got, m, err := s.partNotes(ctx, ais, b, system, p)
		switch {
		case err == nil:
			model = m
			if sampled[i] {
				got.Themes, err = s.partThemes(ctx, ais, id, p)
			}
			if err != nil && !giveUp(i, err) {
				return i, err
			}
			if err == nil {
				note(i, p.Words, got.Themes, got.Recap)
			} else { // a passage the theme questions got no answer for doesn't count
				why = store.NoAnswer
				log.Printf("smart library: book %d, part %d: no themes: %.250s", id, i+1, err)
			}
			whens[i] = got.When
		case giveUp(i, err):
			got, why = facts.Part{}, store.NoAnswer
			if unusable(err) {
				why = store.NoUse
			}
			if left++; left > len(parts)/4 {
				s.Store.FactsError(id, fmt.Sprintf("the AI gave no usable notes on %d of %d parts: %.250s", left, len(parts), err))
				return 0, nil
			}
			log.Printf("smart library: book %d goes on without part %d of %d (%s): %.250s", id, i+1, len(parts), why, err)
		default:
			return i, err
		}
		people, _ := json.Marshal(got.People)
		if err := s.Store.SavePart(id, store.BookPart{Idx: i, Words: p.Words, From: from, To: float64(seen) / float64(total),
			Label: p.Label, Recap: got.Recap, People: string(people), Themes: strings.Join(got.Themes, ","), When: got.When, Why: why}); err != nil {
			return i, err
		}
		if !s.Store.SettingBool(store.KeySmartRead) {
			return 0, nil // switched off: the parts read so far are kept
		}
	}
	shares, set := facts.Shares(counts, themes), facts.Backdrop(whens)
	won, err := s.reviewThemes(ctx, ais, id, bookSubjects(path, b), recaps, shares)
	if err != nil {
		if !giveUp(len(parts), err) {
			return len(parts), err
		}
		log.Printf("smart library: book %d: no final review, the passages decide: %.250s", id, err)
	}
	for _, k := range set { // set then, whatever it is about: it counts
		shares[k] = max(shares[k], facts.About)
	}
	if err := s.Store.FinishFacts(id, len(parts), model, shares); err != nil {
		return len(parts), err
	}
	if cut >= 1000 { // more than a page about the author: the book's page says it wasn't read
		_ = s.Store.SavePart(id, store.BookPart{Idx: len(parts), Words: cut, From: float64(seen) / float64(total), To: 1, Label: extra, Why: store.NotTheBook})
	}
	s.Store.SaveMatch(id, facts.Matches(counts, themes, append(won, set...)), set) // a theme that won never shows under SetFloor
	return 0, nil
}

// smartText is a book and the text of its file. A book without one is noted as unreadable and comes back without sections.
func (s *Server) smartText(id int64) (*store.Book, string, []epub.Section, error) {
	b, err := s.Store.BookByID(id, nil)
	if err != nil {
		return nil, "", nil, err
	}
	path, ok := s.Deep.EPUBFor(id)
	if !ok {
		s.Store.FactsError(id, "no EPUB file to read")
		return b, "", nil, nil
	}
	sections, err := epub.Read(path)
	if err != nil {
		s.Store.FactsError(id, "the file couldn't be read: "+err.Error())
		return b, path, nil, nil
	}
	if len(sections) == 0 {
		s.Store.FactsError(id, "no text in the file")
	}
	return b, path, sections, nil
}

func splitList(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

func languageOr(l string) string {
	if l == "" {
		return "English"
	}
	return l
}
