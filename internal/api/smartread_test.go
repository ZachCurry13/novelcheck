package api

import (
	"archive/zip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A book is read once: parts with recaps, people and themes are kept, theme shares worked out, and the search finds
// it by what happens in it.
func TestSmartReadOnce(t *testing.T) {
	asked := 0
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		asked++
		answer := `{"recap": "Mira finds a door inside an old tree.", "people": [{"name": "Mira", "who": "a girl"}], "themes": [{"key": "winter", "quote": "The snow fell on the quiet wood"}, {"key": "magic", "quote": "The snow fell on the quiet wood"}], "heavy": []}`
		if strings.Contains(string(raw), "Chapter Two") {
			answer = `{"recap": "Mira meets the lamp keeper.", "people": [{"name": "Orin", "who": "the lamp keeper"}], "themes": [{"key": "winter", "quote": "The snow fell on the quiet wood"}], "heavy": ["death"]}`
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
		"c.opf":                  `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/><item id="b" href="b.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/><itemref idref="b"/></spine></package>`,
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
	facts, _ := st.Facts(id)
	parts := st.BookParts(id)
	if facts.DoneAt == 0 || facts.Words < 2000 || len(parts) < 2 || parts[0].To >= 1 {
		t.Fatalf("facts %+v, %d parts", facts, len(parts))
	}
	shares := st.ThemeShares(id)
	if shares["winter"] < 0.99 || shares["magic"] <= 0 || shares["magic"] >= 1 {
		t.Fatalf("shares %v", shares)
	}
	if _, more := st.NextToRead(); more {
		t.Fatal("a read book isn't read again")
	}
	before := asked
	_ = s.smartReadBook(context.Background(), id, s.localAIs())
	if asked != before {
		t.Fatalf("parts already read aren't asked again: %d then %d", before, asked)
	}
	if got := st.SearchParts([]string{"door", "tree"}, 10); len(got) != 1 || got[0] != id {
		t.Fatalf("search: %v", got)
	}
}
