package api

import (
	"archive/zip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestIdentifyHelpers(t *testing.T) {
	conn, err := db.OpenDSN("file:looksoff?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	st := &store.Store{DB: conn}
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	for title, want := range map[string]bool{"_OceanofPDF.com_My_Merry_Mistake": true, "Unknown": true, "x.epub": true, "Emma": false, "The Gunslinger": false,
		"q27k4ab8s91mvvx3cd0pqrz5t6": true, "8f14e45f-ceea-467f-a0e6-7d5b1c2a3f40": true, "Fahrenheit451": false, "K9B4": false, "Antidisestablishmentarianism": false, "Area 51 and Unit 731 in 1945": false} {
		if looksOff(title) != want {
			t.Errorf("looksOff(%q) = %v", title, !want)
		}
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_, _ = conn.Exec(`UPDATE books SET title = ? WHERE id = ?`, title, id)
		_ = st.AddCopy(cat, id, "/c/"+title, "epub", title)
		if got := slices.Contains(st.IdentifyCandidates(50), id); got != want {
			t.Errorf("%q: its pages are read %v", title, got)
		}
	}
	right, _ := st.UpsertBook("Low Water", "Mara Ellison", "", "")
	other, _ := st.UpsertBook("Spring Tide", "Mara Ellison", "", "")
	none, _ := st.UpsertBook("Night Ferry", "Mara Ellison", "", "")
	st.SaveIdentity(right, "Low Water", "Mara Ellison", "")
	st.SaveIdentity(other, "Tidewater", "Mara Ellison", "")
	st.SaveIdentity(none, "", "", "")
	st.ForgetUnsaid()
	for id, want := range map[int64]bool{right: true, other: false, none: false} {
		if _, read := st.IdentityOf(id); read != want {
			t.Errorf("book %d: what its pages say is still known %v", id, read)
		}
	}
	if !printedIn("... THE GUNSLINGER by Stephen King ...", "The Gunslinger") || printedIn("a story about a cat", "The Gunslinger") {
		t.Error("printedIn: the title must be in the text")
	}
	same := store.Identity{Title: "The Gunslinger", Author: "Stephen King"}
	for _, c := range []struct {
		a, b store.Identity
		want string
	}{
		{same, store.Identity{Title: "Gunslinger, The", Author: "King, Stephen"}, "merge"},
		{same, store.Identity{Title: "The Drawing of the Three", Author: "Stephen King"}, "differ"},
		{store.Identity{Title: "Dune", Author: "Frank Herbert"}, store.Identity{Title: "Dune Messiah", Author: "Frank Herbert"}, ""}, // alike but not the same: left to a person
		{same, store.Identity{}, ""},
	} {
		if got := decidePair(c.a, c.b); got != c.want {
			t.Errorf("%+v vs %+v: %q", c.a, c.b, got)
		}
	}
	if id, err := llm.ParseIdentity(`Sure! {"title": " Emma ", "author": "Jane Austen", "certain": true}`); err != nil || id.Title != "Emma" || !id.Certain {
		t.Errorf("parse: %+v %v", id, err)
	}
}

// A book's first pages are read once, the AI's answer counts only when its title is printed in them, and a made-up title is refused.
func TestIdentifyBookReadsTheFirstPages(t *testing.T) {
	answer := `{"title": "Wuthering Heights", "author": "Emily Bronte", "certain": true}`
	asked := 0
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}}, "usage": map[string]int{"prompt_tokens": 10, "completion_tokens": 5}})
	}))
	defer ai.Close()
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	_ = st.SetSetting(store.KeyLLMBaseURL, ai.URL)
	_ = st.SetSetting(store.KeyLLMModel, "m")
	dir := t.TempDir()
	p := filepath.Join(dir, "A", "B (1)", "b.epub")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	f, _ := os.Create(p)
	zw := zip.NewWriter(f)
	for name, body := range map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>`,
		"c.opf":                  `<package><manifest><item id="titlepage" href="titlepage.xhtml" media-type="application/xhtml+xml"/><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="titlepage"/><itemref idref="a"/></spine></package>`,
		"titlepage.xhtml":        `<html><body><h1>WUTHERING HEIGHTS</h1><p>Emily Bronte</p></body></html>`,
		"a.xhtml":                `<html><body><h1>Chapter 1</h1><p>` + strings.Repeat("The moor was wild. ", 20) + `</p></body></html>`,
	} {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	_ = f.Close()
	cat, _ := st.EnsureCatalog("Calibre Main", "calibre")
	id, _ := st.UpsertBook("_OceanofPDF.com_Junk", "Unknown", "", "")
	_ = st.AddCopy(cat, id, p, "epub", "9")
	s := &Server{Store: st, Deep: deepread.New(st, dir)}
	got, ok := s.identifyBook(context.Background(), id)
	if !ok || got.Title != "Wuthering Heights" || got.Author != "Emily Bronte" {
		t.Fatalf("identity: %+v %v", got, ok)
	}
	if again, tried := st.IdentityOf(id); !tried || again.Title != "Wuthering Heights" {
		t.Fatalf("kept: %+v", again)
	}
	if ids := st.IdentifyCandidates(10); len(ids) != 0 {
		t.Fatalf("already read, so not a candidate: %v", ids)
	}
	if asked != 1 {
		t.Fatalf("the AI was asked %d times", asked)
	}
	// a made-up title that is not in the pages is refused
	id2, _ := st.UpsertBook("Unknown", "Unknown", "", "")
	_ = st.AddCopy(cat, id2, p, "epub", "10")
	answer = `{"title": "A Tale Of Two Cities", "author": "Dickens", "certain": true}`
	if _, ok := s.identifyBook(context.Background(), id2); ok {
		t.Fatal("a title that is not printed in the pages must be refused")
	}
}

// When the file's own title and author are on its title page, no AI is asked at all.
func TestIdentifyNeedsNoAIWhenTheFileBearsItselfOut(t *testing.T) {
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("the AI should not be asked")
		http.Error(w, "no", 500)
	}))
	defer ai.Close()
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	_ = st.SetSetting(store.KeyLLMBaseURL, ai.URL)
	_ = st.SetSetting(store.KeyLLMModel, "m")
	dir := t.TempDir()
	p := filepath.Join(dir, "A", "B (1)", "b.epub")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	f, _ := os.Create(p)
	zw := zip.NewWriter(f)
	for name, body := range map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>`,
		"c.opf": `<package xmlns:dc="http://purl.org/dc/elements/1.1/"><metadata><dc:title>Emma</dc:title><dc:creator>Jane Austen</dc:creator></metadata>
			<manifest><item id="tp" href="titlepage.xhtml" media-type="application/xhtml+xml"/><item id="cp" href="copyright.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="tp"/><itemref idref="cp"/></spine></package>`,
		"titlepage.xhtml": `<html><body><h1>Emma</h1><p>Jane Austen</p></body></html>`,
		"copyright.xhtml": `<html><body><p>All rights reserved. ISBN 978-0-14-143951-8</p></body></html>`,
	} {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	_ = f.Close()
	cat, _ := st.EnsureCatalog("Calibre Main", "calibre")
	id, _ := st.UpsertBook("Emma (copy)", "Unknown", "", "")
	_ = st.AddCopy(cat, id, p, "epub", "3")
	s := &Server{Store: st, Deep: deepread.New(st, dir)}
	got, ok := s.identifyBook(context.Background(), id)
	if !ok || got.Title != "Emma" || got.Author != "Jane Austen" || got.ISBN != "9780141439518" {
		t.Fatalf("identity: %+v %v", got, ok)
	}
}

// Two entries of the library with the same text are one book, whatever they are called; it keeps the title of the one with an ISBN.
// So are two editions whose pages name the same book. Two different books at one number of a series stay apart, and aren't read
// again and again: the next ones get their turn.
func TestIdentifyJoinsTheSameText(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	dir := t.TempDir()
	st := store.New(d)
	s := &Server{Store: st, Deep: deepread.New(st, dir)}
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	have := func(ext, title, isbn string, n float64, text uint64) int64 {
		id, _ := st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: ext, Title: title, Authors: "Mara Ellison", ISBN: isbn, Series: "Tidewater", SeriesIndex: n,
			Description: "The keeper of the lantern has a secret, and the harbor town finds out what it is before the winter storms begin."})
		file := filepath.Join(dir, ext+".epub")
		if err := os.WriteFile(file, bookFile("", "", wordsOf(text)), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = st.AddCopy(cat, id, file, "epub", ext)
		return id
	}
	low, tide := have("3", "Low Water", "", 5, 2), have("4", "Spring Tide", "", 5, 3)
	short, keeper := have("1", "Lost logs 12", "", 5.7, 1), have("2", "The Lantern Keeper", "9780000000019", 5.7, 1)
	draft, ferry := have("5", "Crossing", "", 6, 4), have("6", "Night Ferry", "", 6, 5)
	st.SaveIdentity(draft, "Night Ferry", "Mara Ellison", "")
	st.SaveIdentity(ferry, "The Night Ferry", "Mara Ellison", "")
	st.SaveIdentity(low, "", "", "") // the pages of these two were read before, and don't say what they are
	st.SaveIdentity(tide, "", "", "")
	for range 3 {
		s.identifyOnce(context.Background(), 0, 1)
	}
	b, _ := st.BookByID(keeper, nil)
	if other, _ := st.BookByID(short, nil); b == nil || other != nil || b.Title != "The Lantern Keeper" || b.CalibreCopies != 2 {
		t.Errorf("one text, one book: %+v", b)
	}
	a, _ := st.BookByID(draft, nil)
	if b, _ := st.BookByID(ferry, nil); (a == nil) == (b == nil) {
		t.Errorf("their pages name one book: %+v and %+v", a, b)
	}
	for _, id := range []int64{low, tide} {
		if b, _ := st.BookByID(id, nil); b == nil {
			t.Error("two texts are two books")
		}
	}
	if _, done := s.compared.Load([2]int64{low, tide}); !done {
		t.Error("their files say no more: they needn't be read again")
	}
}
