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
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The smart library reads books once, in the background, when an admin turns it on: one book at a time, only with
// AIs on the family's own computers, and only while no Deep Scan is waiting (those come first). Parts are saved as
// they are read, so a restart continues where it stopped.

var smartNow = struct {
	sync.Mutex
	title      string
	done, of   int
	waitingFor string
}{}

func smartStatus(title string, done, of int, waiting string) {
	smartNow.Lock()
	smartNow.title, smartNow.done, smartNow.of, smartNow.waitingFor = title, done, of, waiting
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
				if id, ok := s.Store.NextToRead(); ok {
					if at, err := s.smartReadBook(ctx, id, ais, bad.leave(id)); err != nil {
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
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// smartReadBook reads one book part by part. An error means try again later, and comes with the part it happened at; a
// book that can't be read is noted. Part leave (see stuck) is given up if it fails again: it is saved without a recap and
// the rest of the book is read. With more than a quarter of the parts given up, the book counts as one that can't be read.
func (s *Server) smartReadBook(ctx context.Context, id int64, ais []store.AIConfig, leave int) (int, error) {
	giveUp := func(at int, err error) bool { return at == leave && answered(err) }
	b, err := s.Store.BookByID(id, nil)
	if err != nil {
		return 0, err
	}
	path, ok := s.Deep.EPUBFor(id)
	if !ok {
		s.Store.FactsError(id, "no EPUB file to read")
		return 0, nil
	}
	sections, err := epub.Read(path)
	if err != nil {
		s.Store.FactsError(id, "the file couldn't be read: "+err.Error())
		return 0, nil
	}
	system := facts.System(languageOr(s.Store.Setting(store.KeyLanguage)))
	size := deepread.WordsToFit(s.Store.SettingInt(store.KeyLocalContext), max(len(system), len(facts.AskSystem()))) // the theme question is the longer one
	parts := deepread.Split(sections, size)
	if len(parts) == 0 {
		s.Store.FactsError(id, "no text in the file")
		return 0, nil
	}
	var all strings.Builder
	total := 0
	for _, p := range parts {
		all.WriteString(p.Text)
		all.WriteString(" ")
		total += p.Words
	}
	words, grade := facts.Measure(all.String())
	s.Store.SaveMeasure(id, words, grade)
	have := map[int]store.BookPart{}
	for _, p := range s.Store.BookParts(id) {
		have[p.Idx] = p
	}
	model, seen, left := "", 0, 0
	sampled := facts.Sample(len(parts))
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
		if old, ok := have[i]; ok && old.Words == p.Words { // read before a restart
			if old.Recap == "" {
				left++
				continue
			}
			note(i, p.Words, splitList(old.Themes), old.Recap)
			whens[i] = old.When
			continue
		}
		smartStatus(b.Title, i, len(parts), "")
		var got facts.Part
		user := fmt.Sprintf("Book: %s by %s\n%s\n\nPassage:\n%s", b.Title, b.Author, p.Label, p.Text)
		m, err := llm.Ask(ctx, s.Store, ais, id, system, user, func(out string) (e error) {
			got, e = facts.Parse(out, p.Text)
			return
		})
		switch {
		case err == nil:
			model = m
			got.Themes = nil
			if sampled[i] {
				got.Themes, err = s.passageThemes(ctx, ais, id, p.Text)
			}
			if err != nil && !giveUp(i, err) {
				return i, err
			}
			if err == nil { // a passage the theme questions got no answer for doesn't count
				note(i, p.Words, got.Themes, got.Recap)
			}
			whens[i] = got.When
		case giveUp(i, err):
			got = facts.Part{}
			if left++; left > len(parts)/4 {
				s.Store.FactsError(id, fmt.Sprintf("the AI gave no usable notes on %d of %d parts: %.250s", left, len(parts), err))
				return 0, nil
			}
			log.Printf("smart library: book %d goes on without part %d of %d", id, i+1, len(parts))
		default:
			return i, err
		}
		people, _ := json.Marshal(got.People)
		if err := s.Store.SavePart(id, store.BookPart{Idx: i, Words: p.Words, From: from, To: float64(seen) / float64(total),
			Label: p.Label, Recap: got.Recap, People: string(people), Themes: strings.Join(got.Themes, ","), Heavy: strings.Join(got.Heavy, ","), When: got.When}); err != nil {
			return i, err
		}
		if !s.Store.SettingBool(store.KeySmartRead) {
			return 0, nil // switched off: the parts read so far are kept
		}
	}
	shares, set := facts.Shares(counts, themes), facts.Backdrop(whens)
	won, err := s.reviewThemes(ctx, ais, id, bookSubjects(path, b), recaps, shares)
	if err != nil && !giveUp(len(parts), err) { // without the review the passages decide
		return len(parts), err
	}
	for _, k := range set { // set then, whatever it is about: it counts
		shares[k] = max(shares[k], facts.About)
	}
	if err := s.Store.FinishFacts(id, len(parts), model, shares); err != nil {
		return len(parts), err
	}
	s.Store.SaveMatch(id, facts.Matches(counts, themes, append(won, set...)), set) // a theme that won never shows under SetFloor
	return 0, nil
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
