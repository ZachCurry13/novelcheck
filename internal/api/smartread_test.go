package api

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/facts"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// smartAnswer is an AI that reads "The Door in the Tree" well.
func smartAnswer(body string) string {
	all := func(yes ...string) string {
		m := map[string]bool{}
		for _, k := range facts.Keys() {
			m[k] = slices.Contains(yes, k)
		}
		out, _ := json.Marshal(m)
		return string(out)
	}
	first := !strings.Contains(body, "Chapter Two")
	switch {
	case strings.Contains(body, "You check content warnings"):
		return heavyAnswer("none")
	case strings.Contains(body, "A family library tags books"): // the final review: both answers say winter and family
		return all("winter", "family")
	case strings.Contains(body, "For EVERY key"): // the two theme steps: the second drops what the first got wrong (summer)
		if first {
			return all("winter", "summer", "magic")
		}
		return all("winter", "summer")
	case strings.Contains(body, "You check theme tags"):
		return `{"winter": "main", "magic": "minor", "summer": "no"}`
	case first:
		return `{"recap": "Mira finds a door inside an old tree.", "people": [{"name": "Mira", "who": "a girl"}]}`
	}
	return `{"recap": "Mira meets the lamp keeper.", "people": [{"name": "Orin", "who": "the lamp keeper"}]}`
}

func say(w http.ResponseWriter, answer string) {
	_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}}})
}

// smartBook is a library with one book of two chapters (and what else the test puts in the file), and the local AI that
// reads it.
func smartBook(t *testing.T, ai func(w http.ResponseWriter, body string), more ...string) (*Server, int64) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		ai(w, string(raw))
	}))
	t.Cleanup(srv.Close)
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	st := store.New(d)
	_ = st.SetSetting(store.KeyLLMBaseURL, srv.URL+"/v1")
	_ = st.SetSetting(store.KeyLLMModel, "local-model")
	_ = st.SetSetting(store.KeySmartRead, "true")
	_ = st.SetSetting(store.KeyLocalContext, "2048")
	lib := t.TempDir()
	path := filepath.Join(lib, "door.epub")
	f, _ := os.Create(path)
	zw := zip.NewWriter(f)
	files, manifest, spine := map[string]string{}, "", ""
	for i, h := range append([]string{"Chapter One", "Chapter Two"}, more...) {
		n := fmt.Sprint("c", i)
		manifest += `<item id="` + n + `" href="` + n + `.xhtml" media-type="application/xhtml+xml"/>`
		spine += `<itemref idref="` + n + `"/>`
		files[n+".xhtml"] = "<html><body><h1>" + h + "</h1><p>" + strings.Repeat("Mira saw that the snow fell. The snow fell on the quiet wood. Orin waited. ", 200) + "</p></body></html>"
	}
	files["META-INF/container.xml"] = `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="c.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`
	files["c.opf"] = `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><manifest>` + manifest + `</manifest><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:subject>Winter -- Juvenile fiction</dc:subject></metadata><spine>` + spine + `</spine></package>`
	for n, body := range files {
		w, _ := zw.Create(n)
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	_ = f.Close()
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	id, _ := st.UpsertBook("The Door in the Tree", "A. Writer", "", "")
	_ = st.AddCopy(cal, id, path, "epub", "1")
	return &Server{Store: st, Deep: deepread.New(st, lib)}, id
}

// A book is read once: parts with recaps, people and themes are kept, theme shares worked out, and the search finds
// it by what happens in it.
func TestSmartReadOnce(t *testing.T) {
	asked := 0
	s, id := smartBook(t, func(w http.ResponseWriter, body string) {
		asked++
		if strings.Contains(body, "Mira saw") && strings.Contains(body, "For EVERY key") && !strings.Contains(body, "json_schema") {
			t.Error("the theme question didn't ask for its answer shape")
		}
		say(w, smartAnswer(body))
	})
	st := s.Store
	next, ok := st.NextToRead()
	if !ok || next != id {
		t.Fatalf("next: %d %v", next, ok)
	}
	if _, err := s.smartReadBook(context.Background(), id, s.localAIs(), -1); err != nil {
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
	_, _ = s.smartReadBook(context.Background(), id, s.localAIs(), -1)
	if asked != before+2 { // only the final review is asked again
		t.Fatalf("parts already read aren't asked again: %d then %d", before, asked)
	}
	if got := st.SearchParts([]string{"door", "tree"}, 10); len(got) != 1 || got[0] != id {
		t.Fatalf("search: %v", got)
	}
}
