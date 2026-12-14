package api

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A book is read once: parts with recaps, people and themes are kept, theme shares worked out, and the search finds
// it by what happens in it.
func TestSmartReadOnce(t *testing.T) {
	asked := 0
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		asked++
		body, first := string(raw), !strings.Contains(string(raw), "Chapter Two")
		answer := `{"recap": "Mira finds a door inside an old tree.", "people": [{"name": "Mira", "who": "a girl"}], "heavy": []}`
		if !first {
			answer = `{"recap": "Mira meets the lamp keeper.", "people": [{"name": "Orin", "who": "the lamp keeper"}], "heavy": ["death"]}`
		}
		switch { // the two theme steps: the second drops what the first got wrong (summer)
		case strings.Contains(body, "A family library tags books"): // the final review: both answers say winter and family
			all := map[string]bool{}
			for _, k := range facts.Keys() {
				all[k] = k == "winter" || k == "family"
			}
			out, _ := json.Marshal(all)
			answer = string(out)
		case strings.Contains(body, "For EVERY key"):
			all := map[string]bool{}
			for _, k := range facts.Keys() {
				all[k] = k == "winter" || k == "summer" || (first && k == "magic")
			}
			out, _ := json.Marshal(all)
			answer = string(out)
		case strings.Contains(body, "You check theme tags"):
			answer = `{"winter": "main", "magic": "minor", "summer": "no"}`
		}
		if strings.Contains(body, "Mira saw") && strings.Contains(body, "For EVERY key") && !strings.Contains(body, "json_schema") {
			t.Error("the theme question didn't ask for its answer shape")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}}})
	}))
	defer ai.Close()
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	_ = st.SetSetting(store.KeyLLMBaseURL, ai.URL+"/v1")
	_ = st.SetSetting(store.KeyLLMModel, "local-model")
	_ = st.SetSetting(store.KeySmartRead, "true")
	_ = st.SetSetting(store.KeyLocalContext, "2048")
	lib := t.TempDir()
	path := filepath.Join(lib, "door.epub")
	f, _ := os.Create(path)
	zw := zip.NewWriter(f)
	chapter := func(h string) string {
		return "<html><body><h1>" + h + "</h1><p>" + strings.Repeat("Mira saw that the snow fell. The snow fell on the quiet wood. Orin waited. ", 200) + "</p></body></html>"
	}
	for n, body := range map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="c.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"c.opf":                  `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/><item id="b" href="b.xhtml" media-type="application/xhtml+xml"/></manifest><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:subject>Winter -- Juvenile fiction</dc:subject></metadata><spine><itemref idref="a"/><itemref idref="b"/></spine></package>`,
		"a.xhtml":                chapter("Chapter One"), "b.xhtml": chapter("Chapter Two"),
	} {
		w, _ := zw.Create(n)
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	_ = f.Close()
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	id, _ := st.UpsertBook("The Door in the Tree", "A. Writer", "", "")
	_ = st.AddCopy(cal, id, path, "epub", "1")
	s := &Server{Store: st, Deep: deepread.New(st, lib)}
	next, ok := st.NextToRead()
	if !ok || next != id {
		t.Fatalf("next: %d %v", next, ok)
	}
	if err := s.smartReadBook(context.Background(), id, s.localAIs()); err != nil {
		t.Fatal(err)
	}
	read, _ := st.Facts(id)
	parts := st.BookParts(id)
	if read.DoneAt == 0 || read.Words < 2000 || len(parts) < 2 || parts[0].To >= 1 {
		t.Fatalf("facts %+v, %d parts", read, len(parts))
	}
	shares := st.ThemeShares(id)
	if shares["winter"] < 0.99 || shares["magic"] <= 0 || shares["magic"] >= facts.About || shares["family"] != facts.About || shares["summer"] != 0 { // magic lost the vote, family won it
		t.Fatalf("shares %v", shares)
	}
	if _, more := st.NextToRead(); more {
		t.Fatal("a read book isn't read again")
	}
	before := asked
	_ = s.smartReadBook(context.Background(), id, s.localAIs())
	if asked != before+2 { // only the final review is asked again
		t.Fatalf("parts already read aren't asked again: %d then %d", before, asked)
	}
	if got := st.SearchParts([]string{"door", "tree"}, 10); len(got) != 1 || got[0] != id {
		t.Fatalf("search: %v", got)
	}
}

// A book the AI keeps answering badly is left after three tries, so the smart library moves on to the next one; an AI
// that is switched off never makes a book give up.
func TestSmartGivesUpOnABadBook(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	bad, _ := st.UpsertBook("Loops", "A. Writer", "", "")
	next, _ := st.UpsertBook("Fine", "B. Writer", "", "")
	_ = st.AddCopy(cal, bad, "/x/loops.epub", "epub", "1")
	_ = st.AddCopy(cal, next, "/x/fine.epub", "epub", "1")
	s := &Server{Store: st}
	first, _ := st.NextToRead()
	other := bad
	if first == bad {
		other = next
	}
	var k stuck
	off := errors.New("Post: dial tcp: connection refused") // not an AskError: the AI could not be reached
	for i := 0; i < 5; i++ {
		s.smartFailed(first, off, &k)
	}
	if again, _ := st.NextToRead(); again != first {
		t.Fatal("a switched-off AI must not make a book give up")
	}
	answered := func() error {
		_, err := llm.Ask(context.Background(), st, []store.AIConfig{{Name: "x", BaseURL: "http://127.0.0.1:1/v1", Models: []string{"m"}}}, 0, "s", "u", nil)
		return err
	}
	if ae := new(llm.AskError); !errors.As(answered(), &ae) || ae.Reached {
		t.Fatal("an unreachable AI is not a bad answer")
	}
	badAnswer := &llm.AskError{Reached: true}
	for i := 0; i < 2; i++ {
		s.smartFailed(first, badAnswer, &k)
	}
	if again, _ := st.NextToRead(); again != first {
		t.Fatal("two bad answers are not enough to give up")
	}
	s.smartFailed(first, badAnswer, &k)
	if again, ok := st.NextToRead(); !ok || again != other {
		t.Fatalf("after three bad answers the next book is read: got %d, want %d", again, other)
	}
}
