package api

import (
	"archive/zip"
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

func epubWith(t *testing.T, dir, name, text string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for n, body := range map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="c.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"c.opf":                  `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>`,
		"a.xhtml":                `<html><body><h1>Chapter 1</h1><p>` + text + `</p></body></html>`,
	} {
		w, _ := zw.Create(n)
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	_ = f.Close()
	return p
}

// A story square on a verified board keeps only books whose own text shows it, with a real quote as proof.
func TestVerifySquare(t *testing.T) {
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)
		answer := `{"fits": "no", "quote": "", "reason": "no"}`
		switch {
		case strings.Contains(body, "help search"):
			answer = `{"words": ["map", "maps"]}`
		case strings.Contains(body, "Hobbit"):
			answer = `{"fits": "yes", "quote": "Thorin unrolled the old map on the table", "reason": "a map leads the quest"}`
		case strings.Contains(body, "Liar"):
			answer = `{"fits": "yes", "quote": "the treasure map was drawn in dragon blood", "reason": "made up"}`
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
	lib := t.TempDir()
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	filler := strings.Repeat("They walked on through the hills. ", 30)
	add := func(title, text string, read bool) int64 {
		id, _ := st.UpsertBook(title, "Someone", "", "")
		_ = st.AddCopy(cal, id, epubWith(t, lib, title+".epub", filler+text+filler), "epub", title)
		if read {
			_, _ = st.DB.Exec(`INSERT INTO deep_reads (book_id, status) VALUES (?, 'done')`, id)
		}
		return id
	}
	hobbit := add("The Hobbit", "Thorin unrolled the old map on the table.", true)
	add("The Liar", "A map hung on the wall of the inn.", true)  // the AI's quote isn't in the book
	add("Unread Atlas", "Here is the map of every land.", false) // NovelCheck never read it
	add("No Maps", "Nothing like that here at all.", true)       // no passage to judge
	s := &Server{Store: st, Deep: deepread.New(st, lib)}
	maker, _ := st.CreateUser("maker", "x", "admin")
	id, err := st.CreateChallenge(store.Challenge{Name: "b", Kind: "board", Unit: "books", Verified: true, Starts: "2026-01-01", Ends: "2026-12-31"},
		[]store.ChallengeSquare{{Prompt: "A book with a map", Rule: "theme", Meaning: "The story has a map that matters."}}, maker.ID)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := st.ChallengeByID(id)
	job := &verifyJob{Status: "running"}
	s.verifySquare(id, c.Squares[0], s.localAIs(), job)
	if job.Status != "done" || job.Total != 3 || job.Found != 1 {
		t.Fatalf("job: %+v", job)
	}
	c, _ = st.ChallengeByID(id)
	var picks []squarePick
	_ = json.Unmarshal([]byte(c.Squares[0].Picks), &picks)
	if len(picks) != 1 || picks[0].ID != hobbit || !strings.Contains(picks[0].Reason, "“Thorin unrolled the old map on the table”") {
		t.Fatalf("only the book with a real quote: %+v", picks)
	}
}
