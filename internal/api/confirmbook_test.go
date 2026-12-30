package api

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/zachcurry13/novelcheck/internal/analyzer"
	"github.com/zachcurry13/novelcheck/internal/covers"
	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/enrich"
	"github.com/zachcurry13/novelcheck/internal/store"
)

const (
	aboutWater   = "When the tide goes out, the keeper of the low lighthouse finds what the sea has hidden from her town for a hundred years."
	aboutShore   = "Two brothers sail for the far shore with a map that their father drew, and only one of them believes that it is real."
	auslaendisch = "Als das Wasser zurückgeht, findet die Wärterin des Leuchtturms, was das Meer der Stadt seit hundert Jahren verborgen hat, und sie schweigt."
)

// confirmBench is a server with one library, a stand-in Calibre, an AI that gives answer and a Hardcover that has the books in hc.
type confirmBench struct {
	*testing.T
	s      *Server
	shelf  *shelfCalibre
	dir    string
	cat    int64
	answer string // what the AI says, "" = it is down
	asked  string // what it was asked last
	hc     string // the editions Hardcover has, as JSON
	about  string // the description Open Library has of "Low Water", whatever is asked
	label  string // what the next file calls itself ("" = the title it gets in Calibre)
	text   string // the text of the next file
	mux    http.Handler
}

func newConfirmBench(t *testing.T) *confirmBench {
	b := &confirmBench{T: t, dir: t.TempDir(), shelf: &shelfCalibre{}, text: strings.Repeat("The boat came in before the light. ", 20)}
	out := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		switch {
		case strings.HasSuffix(r.URL.Path, "/chat/completions") && b.answer != "":
			b.asked = string(raw)
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": b.answer}}}})
		case strings.Contains(string(raw), "editions(where"):
			_, _ = io.WriteString(w, `{"data": {"editions": [`+b.hc+`]}}`)
		case r.URL.Path == "/search.json" && b.about != "":
			_, _ = io.WriteString(w, `{"docs": [{"key": "/works/1", "title": "Low Water", "author_name": ["Orin Castle"]}]}`)
		case r.URL.Path == "/works/1.json":
			_ = json.NewEncoder(w).Encode(map[string]string{"description": b.about})
		case strings.Contains(string(raw), "search("):
			_, _ = io.WriteString(w, `{"data": {"search": {"ids": []}}}`)
		default:
			http.Error(w, "nothing here", http.StatusNotFound)
		}
	}))
	t.Cleanup(out.Close)
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	st := store.New(d)
	_ = st.SetSetting(store.KeyLLMBaseURL, out.URL)
	_ = st.SetSetting(store.KeyLLMModel, "m")
	_ = st.SetSetting(store.KeyCalibreSrvURL, b.shelf.serve(t).URL)
	SetHardcoverURL(out.URL)
	t.Cleanup(func() { SetHardcoverURL("") })
	b.s = &Server{Store: st, Deep: deepread.New(st, b.dir), Worker: analyzer.New(st)}
	b.s.Worker.NewEnricher = func() *enrich.Client {
		c := enrich.New("")
		c.OpenLibraryURL, c.GoogleBooksURL, c.English = out.URL, out.URL, true
		return c
	}
	b.s.Covers = covers.Cache{OpenLibraryURL: out.URL, SearchURL: out.URL, GoogleURL: out.URL, AmazonURL: out.URL} // a test that sets Dir has covers
	b.cat, _ = st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	mux := chi.NewRouter()
	mux.Post("/{id}", b.s.handleConfirmBook)
	mux.Post("/{id}/save", b.s.handleConfirmSave)
	b.mux = mux
	return b
}

// connect gives the family a Hardcover connection.
func (b *confirmBench) connect() {
	if _, err := b.s.Store.DB.Exec(`INSERT INTO users (username, password_hash, role, hardcover_token) VALUES ('parent', 'x', 'admin', 'token')`); err != nil {
		b.Fatal(err)
	}
}

// have puts a book into Calibre and the library, with an EPUB whose label, title page and copyright page are given ("" = no EPUB).
func (b *confirmBench) have(title, author, isbn, series string, number float64, titlePage, copyright string) int64 {
	n := strconv.Itoa(b.shelf.add(title, author))
	b.shelf.books[len(b.shelf.books)-1]["identifiers"] = map[string]string{"isbn": isbn, "goodreads": "7"}
	id, err := b.s.Store.UpsertCalibreBook(b.cat, store.CalibreEntry{ExtID: n, Title: title, Authors: author, ISBN: isbn, Series: series, SeriesIndex: number, Description: aboutShore})
	if err != nil {
		b.Fatal(err)
	}
	file := filepath.Join(b.dir, n+".pdf")
	if titlePage+copyright != "" {
		file = filepath.Join(b.dir, n+".epub")
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, body := range map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="b.opf"/></rootfiles></container>`,
		"b.opf": `<package xmlns:dc="x"><metadata><dc:title>` + cmp.Or(b.label, title) + `</dc:title><dc:creator>` + author + `</dc:creator></metadata><manifest>
			<item id="titlepage" href="t.xhtml" media-type="application/xhtml+xml"/><item id="copyright" href="c.xhtml" media-type="application/xhtml+xml"/>
			<item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="titlepage"/><itemref idref="copyright"/><itemref idref="a"/></spine></package>`,
		"t.xhtml": `<html><body><p>` + titlePage + `</p></body></html>`,
		"c.xhtml": `<html><body><p>` + copyright + `</p></body></html>`,
		"a.xhtml": `<html><body><p>` + b.text + `</p></body></html>`,
	} {
		f, _ := z.Create(name)
		_, _ = io.WriteString(f, body)
	}
	_ = z.Close()
	if err := os.WriteFile(file, buf.Bytes(), 0o600); err != nil {
		b.Fatal(err)
	}
	if err := b.s.Store.AddCopy(b.cat, id, file, strings.TrimPrefix(filepath.Ext(file), "."), n); err != nil {
		b.Fatal(err)
	}
	return id
}

func (b *confirmBench) post(path string, body, out any) int {
	b.Helper()
	raw, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	b.mux.ServeHTTP(w, httptest.NewRequest("POST", path, bytes.NewReader(raw)))
	if w.Code != http.StatusOK {
		b.Logf("%s: %d %s", path, w.Code, w.Body)
	} else if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
		b.Fatal(err)
	}
	return w.Code
}

func (b *confirmBench) look(id int64) (c bookCheck) {
	b.Helper()
	if code := b.post(fmt.Sprintf("/%d", id), nil, &c); code != http.StatusOK {
		b.Fatalf("the look answered %d", code)
	}
	return c
}

// save sends what the dialog would: the ticked changes.
func (b *confirmBench) save(id int64, c bookCheck) (code int, now store.Book, apart bool) {
	b.Helper()
	ticked := []bookChange{}
	for _, x := range c.Changes {
		if x.Tick {
			ticked = append(ticked, x)
		}
	}
	var out struct {
		Book  store.Book
		Apart bool
	}
	code = b.post(fmt.Sprintf("/%d/save", id), map[string]any{"calibre_id": c.CalibreID, "changes": ticked, "again": c.Again}, &out)
	return code, out.Book, out.Apart
}

// said lists the changes: the ticked ones with a + in front.
func said(c bookCheck) string {
	var out []string
	for _, x := range c.Changes {
		to := x.To
		if x.Number > 0 {
			to += " #" + num(x.Number)
		}
		out = append(out, map[bool]string{true: "+", false: "-"}[x.Tick]+x.Field+"="+firstChars(to, 20))
	}
	return strings.Join(out, " | ")
}

// waitFor gives the look-ups that run in the background their time.
func (b *confirmBench) waitFor(id int64, done func(*store.Book) bool) *store.Book {
	b.Helper()
	for range 100 {
		if x, err := b.s.Store.BookByID(id, nil); err == nil && done(x) {
			return x
		}
		time.Sleep(50 * time.Millisecond)
	}
	b.Fatal("the book was not looked up again")
	return nil
}

const lowWater = `{"title": "Low Water", "isbn_13": "9780141439518", "book": {"id": 5, "title": "Low Water", "description": "` + aboutWater + `",
	"contributions": [{"author": {"name": "Mara Ellison"}}], "book_series": [{"position": 4, "series": {"name": "Tidewater"}}]}}`

// A file that is another book than its label says: the ISBN on its copyright page tells which, without an AI. What a person says yes
// to is put right in Calibre and here, and all that was looked up under the wrong name is looked up again.
func TestConfirmAWrongBook(t *testing.T) {
	b := newConfirmBench(t)
	b.connect()
	b.hc = lowWater
	id := b.have("The Far Shore", "Tomas Reed", "9780000000099", "Coastline", 2, "LOW WATER<br/>Mara Ellison", "All rights reserved. ISBN 978-0-14-143951-8")
	st := b.s.Store
	_ = st.SetBlurb(id, aboutShore)
	st.SaveHCRating(id, 4.5, 100)
	two := 2
	_ = st.SaveAnalysis(id, store.Analysis{SpiceLevel: &two, Nudity: true, SummaryVerdict: "kisses", Premise: "two brothers", Model: "m", Content: []string{"murder"}, ContentSource: store.SourceAI})
	b.hc = strings.Replace(strings.Replace(lowWater, aboutWater, auslaendisch, 1), `"id": 5, "title": "Low Water"`, `"id": 5, "title": "Ebbe"`, 1)
	if c := b.look(id); c.Title != "Low Water" || c.By != "" || !strings.HasSuffix(said(c), " | +description=") {
		t.Errorf("the edition's own title counts, and a description in another language is not offered: %+v", c)
	}
	b.hc = lowWater
	c := b.look(id)
	if c.Title != "Low Water" || c.Author != "Mara Ellison" || c.By != "" || c.Same || !c.Again || c.CalibreID != 1 || !c.Server || c.Here != "" {
		t.Fatalf("%+v", c)
	}
	if got := said(c); got != "+title=Low Water | +author=Mara Ellison | +series=Tidewater #4 | +isbn=9780141439518 | +description=When the tide goes o…" {
		t.Fatal(got)
	}
	code, now, apart := b.save(id, c)
	if code != 200 || apart || now.ID != id || now.Title != "Low Water" || now.Author != "Mara Ellison" || now.Series != "Tidewater" || now.SeriesIndex != 4 || now.ISBN != "9780141439518" || now.Description != aboutWater {
		t.Fatalf("%d %v %+v", code, apart, now)
	}
	if got := fmt.Sprint(b.shelf.books[0]); got != "map[authors:[Mara Ellison] comments:"+aboutWater+" identifiers:map[goodreads:7 isbn:9780141439518] series:Tidewater series_index:4 title:Low Water]" {
		t.Errorf("calibre: %s", got)
	}
	x := b.waitFor(id, func(x *store.Book) bool { return x.Status == "queued" })
	if x.Blurb != aboutWater || x.HCRating != 0 || !st.NameTyped(id) {
		t.Errorf("%q %v typed=%v", x.Blurb, x.HCRating, st.NameTyped(id))
	}
	if x.SpiceLevel != nil || x.Classification != nil || x.Nudity || x.Premise != "" || x.SummaryVerdict != "" || x.Content != "" {
		t.Errorf("the other book's rating is still there: %+v", x)
	}
	if is, _ := st.IdentityOf(id); is.Title != "Low Water" || is.ISBN != "9780141439518" {
		t.Errorf("its pages would be read again by themselves: %+v", is)
	}
	if b.s.saveTitleInCalibre(t.Context(), id, "The Far Shore") {
		t.Error("a name a person confirmed was changed by itself")
	}
	if real, _ := st.UpsertBook("The Far Shore", "Tomas Reed", "", ""); real == id {
		t.Error("the real book of the old name became this one")
	}
}

// The library has the book already: the two become one, and that one keeps what it has.
func TestConfirmABookThatIsThere(t *testing.T) {
	b := newConfirmBench(t)
	there := b.have("Low Water", "Mara Ellison", "9780141439518", "Tidewater", 1, "", "")
	id := b.have("Lost logs 12", "Mara Ellison", "", "Tidewater", 5.7, "Tidewater: The Lost Logs: Low Water<br/>Mara Ellison", "")
	_ = b.s.Store.SetBlurb(there, aboutWater)
	b.answer = `{"title": "The Lost Logs: Low Water", "author": "Mara Ellison", "certain": true}`
	c := b.look(id)
	if c.Title != "Low Water" || c.By == "" || c.Here != "Low Water" || said(c) != "+title=Low Water | +series=Tidewater #1 | -description=" {
		t.Fatalf("%+v %s", c, said(c))
	}
	if strings.Contains(b.asked, "Lost logs 12") {
		t.Error("the AI was told the very name that is in doubt")
	}
	if code, now, _ := b.save(id, c); code != 200 || now.ID != there || now.SeriesIndex != 1 || now.ISBN == "" || now.Blurb != aboutWater {
		t.Fatalf("%d %+v", code, now)
	}
	if ids := b.s.Store.CalibreIDs(there); len(ids) != 2 {
		t.Errorf("calibre's entries: %v", ids)
	}
	if other, _ := b.s.Store.UpsertBook("Lost logs 12", "Mara Ellison", "", ""); other == there {
		t.Error("the wrong name stayed a name of the book")
	}
}

// What can't be told is said, and nothing is ticked that isn't sure.
func TestConfirmSaysWhatItCannotTell(t *testing.T) {
	b := newConfirmBench(t)
	pages := "LOW WATER<br/>Mara Ellison"
	wrong := b.have("The Far Shore", "Tomas Reed", "", "", 0, pages, "All rights reserved. ISBN 978-0-14-143951-8")
	if c := b.look(b.have("Salt Letters", "Mara Ellison", "", "", 0, "", "")); !strings.Contains(c.Why, "no EPUB") || c.Title != "" {
		t.Errorf("no EPUB: %+v", c)
	}
	if c := b.look(wrong); !strings.Contains(c.Why, "No AI") {
		t.Errorf("no AI: %+v", c)
	}
	b.answer = `{"title": "Low Water", "author": "Mara Ellison", "certain": false}`
	if c := b.look(wrong); !strings.Contains(c.Why, "don't say") || len(c.Changes) > 0 {
		t.Errorf("the AI isn't certain: %+v", c)
	}
	b.answer = `{"title": "Night Ferry", "author": "Mara Ellison", "certain": true}`
	if c := b.look(wrong); !strings.Contains(c.Why, "don't say") || len(c.Changes) > 0 {
		t.Errorf("a title that isn't printed there: %+v", c)
	}
	b.answer = `{"title": "Low Water", "author": "June Okafor", "certain": true}`
	if c := b.look(wrong); c.Author != "" || said(c) != "+title=Low Water | +isbn=9780141439518 | -description=" {
		t.Errorf("an author who isn't printed there: %+v", c)
	}
	b.about = aboutWater
	if c := b.look(wrong); !strings.HasSuffix(said(c), " | +description=When the tide goes o…") {
		t.Errorf("a description Hardcover doesn't have: %s", said(c))
	}
	b.about = auslaendisch
	if c := b.look(wrong); !strings.HasSuffix(said(c), " | -description=") {
		t.Errorf("a description in another language: %s", said(c))
	}
	b.about = ""
	b.answer = `{"title": "Low Water", "author": "Mara Ellison", "certain": true}`
	if c := b.look(b.have("Night Ferry", "Lena Voss", "", "", 0, "", "Low Water. Copyright 2019 by Mara Ellison.")); c.Title != "Low Water" || strings.Contains(b.asked, "Night Ferry") {
		t.Errorf("without a title page the AI was told what the file calls itself: %+v", c)
	}
	if c := b.look(wrong); !strings.HasSuffix(said(c), " | +description=") {
		t.Errorf("the description of someone else's book stays: %s", said(c))
	}
	b.connect()
	b.hc = `{"title": "Spring Tide", "isbn_13": "9780141439518", "book": {"id": 6, "title": "Spring Tide", "contributions": [{"author": {"name": "Mara Ellison"}}]}}`
	if c := b.look(wrong); !strings.Contains(c.Why, "“Spring Tide”") || c.Title != "Low Water" || c.Again || strings.Contains(said(c), "+") || !strings.Contains(said(c), "-title") {
		t.Errorf("Hardcover has another title for the ISBN: %+v", c)
	}
	shorter := b.have("Low Water", "Mara Ellison", "9780141439518", "", 0, "LOW WATER: A TALE OF THE COAST<br/>Mara Ellison", "")
	b.answer = `{"title": "Low Water: A Tale of the Coast", "author": "Mara Ellison", "certain": true}`
	if c := b.look(shorter); said(c) != "-title=Low Water: A Tale of…" && said(c) != "-title=Low Water: A Tale of the Coast" || c.Again {
		t.Errorf("a longer title can be the same book: %s", said(c))
	}
}

// The right book with a description in another language: that alone is looked up again, and Calibre isn't needed for it.
func TestConfirmTheRightBook(t *testing.T) {
	b := newConfirmBench(t)
	id := b.have("Low water", "Mara Ellison", "9780141439518", "Tidewater", 1, "LOW WATER<br/>Mara Ellison", "")
	b.answer = `{"title": "LOW WATER", "author": "MARA ELLISON", "certain": true}`
	_ = b.s.Store.SetSetting(store.KeyCalibreSrvURL, "")
	_ = b.s.Store.SetBlurb(id, auslaendisch)
	two := 2
	_ = b.s.Store.SaveAnalysis(id, store.Analysis{SpiceLevel: &two, Model: "m"})
	c := b.look(id)
	if !c.Same || len(c.Changes) > 0 || !c.Foreign || !c.Again || c.Server {
		t.Fatalf("%+v", c)
	}
	if code, now, _ := b.save(id, c); code != 200 || now.Title != "Low water" {
		t.Fatalf("%d %+v", code, now)
	}
	if x := b.waitFor(id, func(x *store.Book) bool { return x.Status == "queued" }); x.Blurb != aboutShore || x.SpiceLevel == nil { // Calibre's own; its rating stays until there is a new one
		t.Errorf("%q %v", x.Blurb, x.SpiceLevel)
	}
	_ = b.s.Store.SetBlurb(id, auslaendisch)
	_ = b.s.Store.SaveAnalysis(id, store.Analysis{SpiceLevel: &two, Model: store.DeepModelPrefix + "m"})
	b.save(id, c)
	b.waitFor(id, func(x *store.Book) bool { return x.Blurb == aboutShore })
	time.Sleep(50 * time.Millisecond)
	if x, _ := b.s.Store.BookByID(id, nil); x.Status != "analyzed" {
		t.Errorf("a Deep Scan is made again: %s", x.Status)
	}
}

// A cover that was found for the other name goes, and looking for the right one doesn't doubt the name a person confirmed, near as
// it may be to another of the author's titles.
func TestConfirmLooksForTheCoverAgain(t *testing.T) {
	b := newConfirmBench(t)
	b.s.Covers.Dir = t.TempDir()
	id := b.have("The Far Shore", "Tomas Reed", "", "", 0, "LOW WATERS<br/>Orin Castle", "")
	b.s.Covers.Keep(b.s.coverName(id), bytes.Repeat([]byte("x"), 200))
	b.about, b.answer = aboutWater, `{"title": "Low Waters", "author": "Orin Castle", "certain": true}`
	if code, now, _ := b.save(id, b.look(id)); code != 200 || now.Title != "Low Waters" {
		t.Fatalf("%d %+v", code, now)
	}
	b.waitFor(id, func(x *store.Book) bool { return x.Status == "queued" })
	if _, _, ok := b.s.Covers.Stored(b.s.coverName(id)); ok {
		t.Error("it still has the other book's cover")
	}
	if sug := b.s.Store.TitleSuggestion(id); sug != "" {
		t.Errorf("another title is suggested: %q", sug)
	}
}

// Nothing is written over a book that Calibre calls something else by now, over another book's entry, or with a value that can't be.
func TestConfirmSavesOnlyWhatFits(t *testing.T) {
	b := newConfirmBench(t)
	id := b.have("The Far Shore", "Tomas Reed", "", "", 0, "LOW WATER", "")
	other := b.have("Night Ferry", "Lena Voss", "", "", 0, "NIGHT FERRY", "")
	title := bookCheck{CalibreID: 1, Changes: []bookChange{{Field: "title", To: "Low Water", Tick: true}}}
	try := func(why string, book int64, c bookCheck, want int) {
		t.Helper()
		before := fmt.Sprint(b.shelf.books)
		if code, _, _ := b.save(book, c); code != want || fmt.Sprint(b.shelf.books) != before {
			t.Errorf("%s: %d, %v", why, code, b.shelf.books)
		}
	}
	try("another book's entry", other, title, http.StatusConflict)
	try("that of another writer's book with this title", b.have("The Far Shore", "Lena Voss", "", "", 0, "THE FAR SHORE", ""), title, http.StatusConflict)
	for _, x := range []bookChange{{Field: "title", To: " "}, {Field: "author"}, {Field: "isbn", To: "9780141439519"}, {Field: "series", To: "Tidewater", Number: 10000},
		{Field: "description", To: strings.Repeat("x", 20001)}, {Field: "tags", To: "x"}, {Field: "title", To: strings.Repeat("x", 301)}} {
		x.Tick = true
		try(x.Field, id, bookCheck{CalibreID: 1, Changes: []bookChange{title.Changes[0], x}}, http.StatusBadRequest)
	}
	b.shelf.books[0]["title"] = "Winter at Fallow House"
	try("renamed in Calibre since", id, title, http.StatusConflict)
	b.shelf.books[0]["title"] = "The Far Shore"
	_ = b.s.Store.SetSetting(store.KeyCalibreSrvURL, "")
	try("no Content server", id, title, http.StatusBadRequest)
}

// Two of Calibre's books under one name here, and only one of them is another book: it gets a page of its own.
func TestConfirmOneOfTwoCopies(t *testing.T) {
	b := newConfirmBench(t)
	id := b.have("The Far Shore", "Tomas Reed", "0141439513", "", 0, "LOW WATER<br/>Mara Ellison", "ISBN 978-0-14-143951-8")
	if again := b.have("The Far Shore", "Tomas Reed", "", "", 0, "THE FAR SHORE", ""); again != id {
		t.Fatal("two books")
	}
	b.answer = `{"title": "Low Water", "author": "Mara Ellison", "certain": true}`
	c := b.look(id)
	if strings.Contains(said(c), "isbn") {
		t.Errorf("Calibre has that ISBN, written the old way: %s", said(c))
	}
	if code, now, apart := b.save(id, c); code != 200 || !apart || now.Title != "The Far Shore" || now.ISBN != "" {
		t.Fatalf("%d %v %+v", code, apart, now)
	}
	if b.shelf.books[0]["title"] != "Low Water" || b.shelf.books[1]["title"] != "The Far Shore" {
		t.Errorf("%v", b.shelf.books)
	}
}

// A page that asks again while the book is still being read gets that reading, not a second one.
func TestConfirmReadsOnce(t *testing.T) {
	b := newConfirmBench(t)
	id := b.have("The Far Shore", "Tomas Reed", "", "", 0, "", "")
	begun := &bookLook{done: make(chan struct{}), out: &bookCheck{Title: "Low Water"}}
	close(begun.done)
	b.s.looks.Store(id, begun)
	if c := b.look(id); c.Title != "Low Water" {
		t.Errorf("read a second time: %+v", c)
	}
	if c := b.look(id); c.Title != "" {
		t.Errorf("the next press reads it afresh: %+v", c)
	}
}
