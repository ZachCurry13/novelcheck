package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// cut breaks the connection off in the middle of a question, as a router with attack protection does over a sentence.
func cut(w http.ResponseWriter) {
	conn, _, _ := w.(http.Hijacker).Hijack()
	_ = conn.(*net.TCPConn).SetLinger(0)
	_ = conn.Close()
}

func readOn(t *testing.T, s *Server, id int64) { t.Helper(); goOn(t, s, id, s.smartReadBook) }

// goOn is the loop without its waits, until do is done with the book or gives it up. After every failure the AI is out of
// reach once, as it is behind such a router.
func goOn(t *testing.T, s *Server, id int64, do func(context.Context, int64, []store.AIConfig, int) (int, error)) {
	t.Helper()
	off := []store.AIConfig{{Name: "main", BaseURL: "http://127.0.0.1:1/v1", Models: []string{"m"}}}
	var k stuck
	for range 50 {
		for _, ais := range [][]store.AIConfig{s.localAIs(), off} {
			at, err := do(context.Background(), id, ais, k.leave(id))
			if err == nil {
				return
			}
			k.failed(id, at, err)
		}
	}
	t.Fatal("it never gets past this book")
}

// smartPage is what the book's page gets, with the whole recap.
func smartPage(t *testing.T, s *Server, id int64) (out struct {
	Recap     []struct{ Text string }
	Heavy     []heavyPlace
	CheckedTo float64 `json:"checked_to"`
}) {
	t.Helper()
	route := chi.NewRouteContext()
	route.URLParams.Add("id", strconv.FormatInt(id, 10))
	ctx := context.WithValue(auth.WithUser(context.Background(), &store.User{ID: 1, Role: "admin"}), chi.RouteCtxKey, route)
	w := httptest.NewRecorder()
	s.handleSmartBook(w, httptest.NewRequest("GET", "/api/books/1/smart?at=1", nil).WithContext(ctx))
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("%v in %s", err, w.Body)
	}
	return out
}

// Two parts never get an answer. One breaks the connection: it is tried three times and then left out. The other gets an
// answer that is no use: it is asked about in halves, at once, and left out when a hundred words don't help either. A third
// gets its notes but no themes: it keeps the notes and doesn't count for the themes. Every other part is read, and asked for
// once. An AI out of reach in between neither counts as a try nor starts the count again. The book's page says what is missing.
func TestSmartGoesOnWithoutABadPart(t *testing.T) {
	asked, label := map[string]int{}, ""
	s, id := smartBook(t, func(w http.ResponseWriter, body string) {
		notes := partAsked(body)
		if notes != "" {
			label = notes
			asked[label]++
		}
		switch {
		case notes != "" && strings.HasPrefix(label, "Chapter One (2/"):
			cut(w)
		case notes != "" && strings.HasPrefix(label, "Chapter Two (2/"):
			say(w, `{"recap": "", "people": []}`)
		case strings.HasPrefix(label, "Chapter Two (3/") && strings.Contains(body, "For EVERY key"):
			say(w, "Winter, I think.")
		default:
			say(w, smartAnswer(body))
		}
	})
	readOn(t, s, id)
	f, _ := s.Store.Facts(id)
	parts := s.Store.BookParts(id)
	if f.DoneAt == 0 || f.Error != "" || len(parts) != f.Parts || len(parts) < 8 || len(asked) != len(parts)+2 { // the two halves
		t.Fatalf("the book isn't finished: %+v, %d parts, asked %v", f, len(parts), asked)
	}
	for _, p := range parts {
		want, why := 1, ""
		switch {
		case strings.HasPrefix(p.Label, "Chapter One (2/"):
			want, why = smartTries, store.NoAnswer
		case strings.HasPrefix(p.Label, "Chapter Two (2/"):
			why = store.NoUse
		}
		if asked[p.Label] != want || (p.Recap == "") != (why != "") || p.Recap == "" && p.Why != why {
			t.Errorf("%s: asked %d times, want %d; recap %q, why %q", p.Label, asked[p.Label], want, p.Recap, p.Why)
		}
	}
	for _, when := range []string{"at first", "after a restart"} { // then it goes by what was saved
		if s.Store.ThemeShares(id)["winter"] < 0.99 {
			t.Errorf("%s: a part without an answer counts against the themes: %v", when, s.Store.ThemeShares(id))
		}
		clear(asked)
		if readOnce(t, s, id); len(asked) != 0 {
			t.Errorf("%s: asked again for %v", when, asked)
		}
	}
	page, unread, warned := smartPage(t, s, id), 0, 0
	for _, r := range page.Recap {
		if strings.Contains(r.Text, "couldn't read this part") {
			unread++
		}
	}
	for _, h := range page.Heavy {
		if h.What[0] == "a part the AI couldn't read" {
			warned++
		}
	}
	if unread != 2 || warned != 2 || len(page.Recap) != len(parts) {
		t.Fatalf("the page doesn't say what is missing: %+v", page)
	}
}

// A book with more than a quarter of its parts unread is no use: it is noted, the next one gets its turn, and it gets
// another try at the next start, which keeps the parts that were read.
func TestSmartGivesUpOnABadBook(t *testing.T) {
	broken, asked := true, 0
	s, bad := smartBook(t, func(w http.ResponseWriter, body string) {
		if strings.Contains(body, "Passage:") && strings.Contains(body, "by A. Writer") {
			asked++
			if broken && !strings.Contains(body, "Chapter One (1/") {
				say(w, "I can't help with that.")
				return
			}
		}
		say(w, smartAnswer(body))
	})
	readOn(t, s, bad)
	if f, _ := s.Store.Facts(bad); f.DoneAt != 0 || !strings.Contains(f.Error, "no usable notes on") {
		t.Fatalf("a book of unread parts counts as read: %+v", f)
	}
	if _, more := s.Store.NextToRead(); more {
		t.Fatal("the next book never gets its turn")
	}
	broken, asked = false, 0
	s.Store.RetryFacts()
	if next, _ := s.Store.NextToRead(); next != bad {
		t.Fatal("no other try after a restart")
	}
	readOn(t, s, bad)
	f, _ := s.Store.Facts(bad)
	parts := s.Store.BookParts(bad)
	if f.DoneAt == 0 || asked != len(parts)-1 {
		t.Fatalf("asked %d of %d parts again, facts %+v", asked, len(parts), f)
	}
	for _, p := range parts {
		if p.Recap == "" {
			t.Fatalf("%s is still left out", p.Label)
		}
	}
}

// A theme question or final review that never gets an answer doesn't cost the book either.
func TestSmartGoesOnWithoutTheThemes(t *testing.T) {
	s, id := smartBook(t, func(w http.ResponseWriter, body string) {
		if strings.Contains(body, "A family library tags books") || strings.Contains(body, "For EVERY key") {
			say(w, "Winter, I think.")
			return
		}
		say(w, smartAnswer(body))
	})
	readOn(t, s, id)
	if f, _ := s.Store.Facts(id); f.DoneAt == 0 || len(s.Store.ThemeShares(id)) != 0 {
		t.Fatalf("facts %+v, shares %v", f, s.Store.ThemeShares(id))
	}
}

// The AI's computer is off all night: one line in the log, not one every five minutes, and the book is never given up.
func TestSmartWaitsQuietlyForTheAI(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	var k stuck
	off := errors.New("dial tcp: connection refused")
	for range 100 {
		k.failed(7, 3, off)
	}
	if n := strings.Count(out.String(), "\n"); n != 1 || k.leave(7) != -1 {
		t.Fatalf("%d lines, leaving part %d", n, k.leave(7))
	}
	k.failed(7, 9, off) // it came back, read on, and went off again
	if n := strings.Count(out.String(), "\n"); n != 2 {
		t.Fatalf("a second outage goes unsaid: %d lines", n)
	}
}
