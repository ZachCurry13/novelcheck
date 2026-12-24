package deepread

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
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/content"
	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func words(n int, w string) string { return strings.TrimSpace(strings.Repeat(w+" ", n)) }

// spicyText is n/6 numbered sentences, so every sentence starts differently.
func spicyText(n int) string {
	var b strings.Builder
	for i := 1; i <= n/6; i++ {
		fmt.Fprintf(&b, "spicy scene number %d goes on. ", i)
	}
	return strings.TrimSpace(b.String())
}

var openingRE = regexp.MustCompile(`spicy scene number \d+`)

func TestSplitKeepsChaptersAndCutsLongOnes(t *testing.T) {
	secs := []epub.Section{
		{Title: "Chapter 1", Text: words(40, "a")},
		{Title: "Chapter 2", Text: words(40, "b")},
		{Title: "Chapter 3", Text: words(250, "c")}, // longer than a part
		{Title: "", Text: words(30, "d")},
	}
	parts := Split(secs, 100)
	var labels []string
	for _, p := range parts {
		labels = append(labels, p.Label)
		if p.Words > 100 {
			t.Fatalf("part too big: %d", p.Words)
		}
	}
	want := []string{"Chapter 1 – Chapter 2", "Chapter 3 (1/3)", "Chapter 3 (2/3)", "Chapter 3 (3/3)", "about 91% in"}
	if strings.Join(labels, "|") != strings.Join(want, "|") {
		t.Fatalf("labels %q, want %q", labels, want)
	}
	e := EstimateParts(parts)
	if e.Words != 360 || e.Parts != 5 || e.Tokens != 360*4/3+5*promptTokens+wrapUpTokens+e.Output {
		t.Fatalf("estimate: %+v", e)
	}
}

// fakeAI answers each part by what's in it, and the final wrap-up.
// fakeAI answers like a small model; confirms says whether the second look
// agrees that the "spicy" chapter is explicit.
func fakeAI(t *testing.T, confirms bool) *httptest.Server { return fakeAIWith(t, confirms, confirms) }

// fakeAIWith also sets the second opinion (described) on its own.
func fakeAIWith(t *testing.T, confirms, described bool) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)
		answer := `{"romance": "a sweet first meeting", "level": 1, "note": "A sweet first meeting.", "lgbtq_content": false}`
		switch {
		case strings.Contains(body, "spice_reason") && strings.Contains(body, "Highest pepper level"):
			answer = `{"spice_reason": "Explicit scene in Chapter 2", "summary_verdict": "Mostly sweet, with one explicit chapter."}`
		case strings.Contains(body, "how_far") && strings.Contains(body, "spicy") && confirms:
			// The first words of three sentences of this very part.
			open, _ := json.Marshal(openingRE.FindAllString(body, 3))
			answer = `{"how_far": "detailed_sex", "sex_sentences": ` + string(open) + `, "evidence": "a couple has sex", "scene": "Two adults have sex, described."}`
		case strings.Contains(body, "how_far"):
			answer = `{"how_far": "none", "sex_sentences": [], "evidence": "", "scene": ""}`
		case strings.Contains(body, `described\": true | false`) && strings.Contains(body, "spicy"): // the second opinion
			answer = `{"described": ` + fmt.Sprint(described) + `, "why": "the scene is on the page"}`
		case strings.Contains(body, "spicy"):
			answer = `{"romance": "a couple has sex, described in detail", "level": 4, "note": "An explicit scene.", "nudity": true}`
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}},
			"usage":   map[string]int{"prompt_tokens": len(raw) / 4, "completion_tokens": 50},
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func writeBook(t *testing.T, dir string) string {
	p := filepath.Join(dir, "Author", "Book (1)", "book.epub")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	f, _ := os.Create(p)
	zw := zip.NewWriter(f)
	for name, body := range map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`,
		"content.opf": `<package><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/>
			<item id="b" href="b.xhtml" media-type="application/xhtml+xml"/></manifest>
			<spine><itemref idref="a"/><itemref idref="b"/></spine></package>`,
		"a.xhtml": "<html><body><h1>Chapter 1</h1><p>" + words(3000, "sweet") + "</p></body></html>",
		"b.xhtml": "<html><body><h1>Chapter 2</h1><p>" + spicyText(3000) + "</p></body></html>",
	} {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	_ = f.Close()
	return p
}

func TestScanRaisesRatingAndLogsIt(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	ai := fakeAI(t, true)
	_ = st.SetSetting(store.KeyLLMBaseURL, ai.URL)
	_ = st.SetSetting(store.KeyLLMModel, "big-model")
	calibreDir := t.TempDir()
	path := writeBook(t, calibreDir)
	cat, _ := st.EnsureCatalog("Calibre Main", "calibre")
	id, _ := st.UpsertBook("Mixed Book", "Author", "", "")
	_ = st.AddCopy(cat, id, path, "epub", "5")
	two := 2
	_ = st.SaveAnalysis(id, store.Analysis{SpiceLevel: &two, Model: "gpt", SummaryVerdict: "From the blurb."})

	r := New(st, calibreDir)
	_ = st.SetSetting(store.KeyLocalContext, "32768")                                              // big enough for the largest local parts
	if n, e := r.Queue([]int64{id}, "admin", "admin"); n != 1 || e.Words != 6004 || e.Parts != 4 { // each 3,002-word chapter is two local-size parts
		t.Fatalf("queue: %d %+v", n, e) // ai.URL is on 127.0.0.1, so parts are the local size
	}
	next, ok := st.NextDeepRead()
	if !ok {
		t.Fatal("nothing queued")
	}
	if err := r.scan(context.Background(), next); err != nil {
		t.Fatal(err)
	}
	// Two levels up is a big jump: it waits for an admin, and the book keeps its rating.
	if b, _ := st.BookByID(id, nil); *b.SpiceLevel != 2 {
		t.Fatalf("held, not applied: level %d", *b.SpiceLevel)
	}
	dr := st.LatestDeepRead(id)
	if !dr.Held || *dr.ProposedLevel != 4 || dr.NewLevel != nil || dr.Checks != store.DeepChecks || !strings.Contains(dr.Notes, `"note":"a couple has sex"`) {
		t.Fatalf("held scan: %+v", dr)
	}
	items, _, _ := st.Notifications(5)
	if len(items) == 0 || items[0].Source != "deep-scan-review" || items[0].Link != "#/deepscan?review" || !strings.Contains(items[0].Message, "spice level 2 to 4") {
		t.Fatalf("review notice: %+v", items)
	}
	if ok, err := st.AcceptDeepRead(dr.ID, "admin"); !ok || err != nil {
		t.Fatalf("accept: %v %v", ok, err)
	}
	b, _ := st.BookByID(id, nil)
	if *b.SpiceLevel != 4 || !b.Nudity || b.AnalysisModel != "deep: big-model" || b.SpiceReason != "Explicit scene in Chapter 2" {
		t.Fatalf("book after accepting: level %d nudity %v model %q reason %q", *b.SpiceLevel, b.Nudity, b.AnalysisModel, b.SpiceReason)
	}
	if dr = st.LatestDeepRead(id); dr.Held || *dr.NewLevel != 4 || dr.Status != "done" {
		t.Fatalf("accepted scan: %+v", dr)
	}
	// Re-rates leave a Deep Scan alone, and it isn't picked again.
	if ids, _ := st.AIRatedIDs(); len(ids) != 0 {
		t.Fatalf("deep ratings must not be re-rated: %v", ids)
	}
	if _, err := st.RequestDeepRead(id, "admin", "admin", "", true, 1, 1, 1); err != nil {
		t.Fatalf("a finished scan doesn't block a new one: %v", err)
	}
}

func TestDeepUsersSetting(t *testing.T) {
	if got := DeepUsers(" 3, x, 7,0, 9, 11"); len(got) != 3 || got[0] != 3 || got[2] != 9 {
		t.Fatalf("up to 3 valid ids: %v", got)
	}
}

// One misread part can't decide a book: a flag needs two parts of a long
// book, and "very explicit" needs several explicit parts.
func TestCombineNeedsBacking(t *testing.T) {
	parts := make([]Part, 10)
	results := make([]llm.PartResult, 10)
	results[3] = llm.PartResult{Level: 5, Evidence: "a couple has sex", HeavyInnuendo: true, DarkOccult: true}
	results[7] = llm.PartResult{Level: 1, Note: "a crush", PlayfulFantasy: true}
	results[8] = llm.PartResult{Level: 0, PlayfulFantasy: true}
	a, notes := combine(parts, results)
	if *a.SpiceLevel != 4 || a.HeavyInnuendo || a.DarkOccult || !a.PlayfulFantasy {
		t.Fatalf("combined: %+v", a)
	}
	if len(notes) != 2 || notes[0].Note != "a couple has sex" {
		t.Fatalf("notes: %+v", notes)
	}
	// A short book: one part is enough.
	a, _ = combine(parts[:3], []llm.PartResult{{Level: 0, DarkOccult: true}, {}, {}})
	if !a.DarkOccult || *a.SpiceLevel != 0 {
		t.Fatalf("short book: %+v", a)
	}
}

// The model calls a chapter explicit, but the second look finds no sexual
// content: the chapter doesn't count, and the rating goes down, not up.
func TestSecondLookOverrulesAMisreadPart(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	ai := fakeAI(t, false)
	_ = st.SetSetting(store.KeyLLMBaseURL, ai.URL)
	_ = st.SetSetting(store.KeyLLMModel, "small-model")
	calibreDir := t.TempDir()
	cat, _ := st.EnsureCatalog("Calibre Main", "calibre")
	id, _ := st.UpsertBook("Adventure Book", "Author", "", "")
	_ = st.AddCopy(cat, id, writeBook(t, calibreDir), "epub", "6")
	two := 2
	_ = st.SaveAnalysis(id, store.Analysis{SpiceLevel: &two, Model: "gpt"})
	r := New(st, calibreDir)
	r.Queue([]int64{id}, "admin", "admin")
	next, _ := st.NextDeepRead()
	if err := r.scan(context.Background(), next); err != nil {
		t.Fatal(err)
	}
	b, _ := st.BookByID(id, nil)
	if *b.SpiceLevel != 1 || b.Nudity || st.LatestDeepRead(id).Held {
		t.Fatalf("misread part must not count: level %d nudity %v", *b.SpiceLevel, b.Nudity)
	}
}

// Content items count from a single part; each group's amount comes from how
// many of the book's parts it shows up in.
func TestCombineContentAmounts(t *testing.T) {
	parts := make([]Part, 10)
	results := make([]llm.PartResult, 10)
	for i := range 4 {
		results[i].Content = []string{"war"}
	}
	results[1].Content = append(results[1].Content, "weapons")
	results[5].Content = []string{"corpses"}
	for i := 6; i < 9; i++ {
		results[i].Content = []string{"alcohol"}
	}
	a, _ := combine(parts, results)
	if len(a.Content) != 4 || a.ContentSource != store.SourceDeep {
		t.Fatalf("items: %v %s", a.Content, a.ContentSource)
	}
	want := map[string]int{"violence": content.ALot, "gore": content.ALittle, "substances": content.Some}
	if len(a.ContentAmounts) != 3 || a.ContentAmounts["violence"] != want["violence"] ||
		a.ContentAmounts["gore"] != want["gore"] || a.ContentAmounts["substances"] != want["substances"] {
		t.Fatalf("amounts: %v", a.ContentAmounts)
	}
}

// Parts fit a local AI's context; a part that is too long for the AI is split in two, whether it says so or (Ollama)
// reads only the end and answers as if nothing was wrong; and a fumbled answer is tried again.
func TestPartsFitAndRetry(t *testing.T) {
	if n := WordsToFit(4096, 6300); n < 800 || n > 1200 {
		t.Fatalf("4,096-token context: %d words", n)
	}
	if WordsToFit(32768, 6300) != LocalWordsPerPart || WordsToFit(1000, 6300) != minWordsPerPart {
		t.Fatal("bounds")
	}
	for _, says := range []bool{true, false} {
		partsFitAndRetry(t, says)
	}
}

func partsFitAndRetry(t *testing.T, says bool) {
	fumbled := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		answer, read := `{"romance": "", "level": 0, "note": "No romance."}`, len(raw)/4
		if len(raw) > 12000 { // over this fake AI's context
			if says {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":{"message":"the request exceeds the available context size, try increasing it","type":"exceed_context_size_error"}}`))
				return
			}
			answer, read = `{"romance": "a kiss", "level": 2, "note": "Only the end was read."}`, 1000
		} else if fumbled == 0 {
			fumbled++
			answer = `{"romance": "", "note": "no level given"}`
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}},
			"usage":   map[string]int{"prompt_tokens": read, "completion_tokens": 50},
		})
	}))
	defer srv.Close()
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	_ = st.SetSetting(store.KeyLLMBaseURL, srv.URL)
	_ = st.SetSetting(store.KeyLLMModel, "small-model")
	_ = st.SetSetting(store.KeyLocalContext, "32768") // the AI claims more than it has
	calibreDir := t.TempDir()
	path := writeBook(t, calibreDir)
	cat, _ := st.EnsureCatalog("Calibre Main", "calibre")
	id, _ := st.UpsertBook("Mixed Book", "Author", "", "")
	_ = st.AddCopy(cat, id, path, "epub", "5")
	retryWait = time.Millisecond
	r := New(st, calibreDir)
	if n, _ := r.Queue([]int64{id}, "admin", "admin"); n != 1 {
		t.Fatal("not queued")
	}
	next, _ := st.NextDeepRead()
	if err := r.scan(context.Background(), next); err != nil {
		t.Fatal(err)
	}
	dr := st.LatestDeepRead(id)
	if dr.Status != "done" || dr.PartsTotal <= 4 || fumbled != 1 || dr.NewLevel == nil || *dr.NewLevel != 0 {
		t.Fatalf("says so %v: %s, %d parts, fumbled %d, level %v", says, dr.Status, dr.PartsTotal, fumbled, dr.NewLevel)
	}
}
