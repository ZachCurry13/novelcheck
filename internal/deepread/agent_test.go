package deepread

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

type chapter struct{ title, text string }

// agentBook is a library with one EPUB of these chapters, and an admin who may start Deep Scans.
func agentBook(t *testing.T, chapters []chapter) (r *Runner, st *store.Store, admin *store.User, id int64) {
	t.Helper()
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	st = store.New(d)
	dir := t.TempDir()
	p := filepath.Join(dir, "Author", "Book (1)", "book.epub")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	add := func(name, body string) {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	items, spine := "", ""
	for i, c := range chapters {
		items += fmt.Sprintf(`<item id="c%d" href="c%d.xhtml" media-type="application/xhtml+xml"/>`, i, i)
		spine += fmt.Sprintf(`<itemref idref="c%d"/>`, i)
		add(fmt.Sprintf("c%d.xhtml", i), "<html><body><h1>"+c.title+"</h1><p>"+c.text+"</p></body></html>")
	}
	add("META-INF/container.xml", `<container><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`)
	add("content.opf", `<package><manifest>`+items+`</manifest><spine>`+spine+`</spine></package>`)
	_ = zw.Close()
	_ = f.Close()
	cat, _ := st.EnsureCatalog("Calibre Main", "calibre")
	id, _ = st.UpsertBook("Mixed Book", "Author", "", "")
	_ = st.AddCopy(cat, id, p, "epub", "5")
	admin, _ = st.CreateUser("parent", "x", store.RoleAdmin)
	admin.Owner = true
	return New(st, dir), st, admin, id
}

const (
	dull  = `{"romance": "none", "level": 0, "note": "", "digest": "Two friends travel."}`
	kiss  = `{"romance": "two characters kiss", "level": 2, "note": "A kiss."}`
	spicy = `{"romance": "a couple has sex, described in detail", "level": 4, "note": "An explicit scene.", "nudity": true}`
)

// confirmFor is a second look that finds the described scene in the question's own text.
func confirmFor(question string) string {
	open, _ := json.Marshal(openingRE.FindAllString(question, 3))
	return `{"how_far": "detailed_sex", "sex_sentences": ` + string(open) + `, "evidence": "a couple has sex", "scene": "Two adults have sex, described."}`
}

// five chapters, a part each (two don't fit in one part), with one explicit chapter.
func fiveChapters() []chapter {
	return []chapter{{"Chapter 1", words(7000, "a")}, {"Chapter 2", spicyText(7000)}, {"Chapter 3", words(7000, "c")},
		{"Chapter 4", words(7000, "d")}, {"Chapter 5", words(7000, "e")}}
}

// An AI app reads a book the way the server's own scan does: every part judged by itself, second look, second opinion,
// wrap-up, and the rating is saved as a Deep Scan's. Two parts come at a time.
func TestAgentDeepScan(t *testing.T) {
	r, st, admin, id := agentBook(t, fiveChapters())
	step := func(stage string, part int, answer string) Step {
		t.Helper()
		s, err := r.AgentAnswer(admin, id, stage, part, answer, "Gemini")
		if err != nil {
			t.Fatalf("%s for part %d: %v", stage, part, err)
		}
		return s
	}
	want := func(s Step, stage string, part int) {
		t.Helper()
		if s.Stage != stage || s.Part != part {
			t.Fatalf("asked %s for part %d (%s), want %s for part %d", s.Stage, s.Part, s.Next, stage, part)
		}
	}
	s, err := r.AgentNext(admin, id)
	if err != nil {
		t.Fatal(err)
	}
	want(s, "read", 1)
	if s.Of != 5 || !strings.Contains(s.Question, "Part 1 of 5") || !strings.Contains(s.Question, "Part 2 of 5") || strings.Contains(s.Question, "Part 3 of 5") {
		t.Fatalf("the first question holds parts 1 and 2: of %d, %.80s", s.Of, s.Question)
	}
	if _, err := r.AgentAnswer(admin, id, "read", 1, "no json here", "Gemini"); !errors.Is(err, ErrAgentAnswer) {
		t.Fatalf("an unusable answer: %v", err)
	}
	if _, err := r.AgentAnswer(admin, id, "read", 1, "["+dull+","+dull+","+dull+"]", "Gemini"); !errors.Is(err, ErrAgentAnswer) {
		t.Fatalf("three answers for two parts: %v", err)
	}
	s = step("read", 1, "["+kiss+","+spicy+"]")
	want(s, "confirm", 2) // part 1 is saved, part 2 gets a second look by itself
	if strings.Contains(s.Question, "a1 a2") {
		t.Fatal("the second look is about part 2 only")
	}
	if s, err = r.AgentNext(admin, id); err != nil { // out of steps, continued later: the same question, not the part again
		t.Fatal(err)
	}
	want(s, "confirm", 2)
	s = step("confirm", 2, confirmFor(s.Question))
	want(s, "second", 2)
	s = step("second", 2, `{"described": true, "why": "the scene is on the page"}`)
	want(s, "read", 3)

	// a call sent twice is not taken as the next part's answer
	s = step("second", 2, `{"described": true, "why": "the scene is on the page"}`)
	want(s, "read", 3)
	s = step("read", 1, "["+kiss+","+spicy+"]")
	want(s, "read", 3)
	if !strings.Contains(s.Next, "nothing was saved") {
		t.Fatalf("it should say so: %s", s.Next)
	}
	// one answer where two were asked counts for the first part only: part 4 is asked again
	s = step("read", 3, dull)
	want(s, "read", 4)
	s = step("read", 0, "["+dull+","+dull+"]") // an app with the older tool list doesn't name the part
	want(s, "wrap_up", 0)
	wrap := `{"spice_reason": "Explicit scene in Chapter 2", "summary_verdict": "Mostly sweet, with one explicit chapter."}`
	if s = step("wrap_up", 0, wrap); s.Stage != "done" || s.Level == nil || *s.Level != 4 {
		t.Fatalf("done: %+v", s)
	}
	if again := step("wrap_up", 0, wrap); again.Stage != "done" || again.Level == nil || *again.Level != 4 || again.Reason != s.Reason {
		t.Fatalf("the wrap-up sent twice gives the result again: %+v", again)
	}
	b, _ := st.BookByID(id, nil)
	if b.Status != "analyzed" || b.SpiceLevel == nil || *b.SpiceLevel != 4 || b.AnalysisModel != "deep: Gemini (AI app)" {
		t.Fatalf("saved as a Deep Scan's: %+v", b)
	}
	if b.Nudity {
		t.Error("in a book of more than 4 parts a flag needs 2 parts")
	}
	d := st.LatestDeepRead(id)
	if d == nil || d.Status != "done" || d.Source != "agent" || d.Model != "Gemini (AI app)" || st.DeepProgress(d.ID) != "" {
		t.Fatalf("the scan is on record: %+v", d)
	}
	var notes []Note
	_ = json.Unmarshal([]byte(d.Notes), &notes)
	if len(notes) != 2 || notes[1].Label != "Chapter 2" || notes[1].Level != 4 || notes[1].Scene == "" {
		t.Fatalf("notes: %+v", notes)
	}
}

// Only who may start Deep Scans can hand a book to an AI app, also one already approved: the text leaves the server and
// the answers decide the rating.
func TestAgentScanAccess(t *testing.T) {
	r, st, admin, id := agentBook(t, fiveChapters())
	mom, _ := st.CreateUser("mom", "x", store.RoleEditor)
	helper, _ := st.CreateUser("helper", "x", store.RoleAdmin)
	helper.AdminAreas = store.AreaAI
	if _, err := st.RequestDeepRead(id, "admin", "parent", "", true, 1, 1, 1); err != nil { // approved, waiting
		t.Fatal(err)
	}
	for _, u := range []*store.User{mom, helper, nil} {
		if _, err := r.AgentNext(u, id); err == nil {
			t.Errorf("%+v took over an approved scan", u)
		}
	}
	if _, err := r.AgentNext(admin, id); err != nil {
		t.Fatal(err)
	}
	for _, u := range []*store.User{mom, helper, nil} {
		if _, err := r.AgentAnswer(u, id, "read", 1, dull, "x"); err == nil {
			t.Errorf("%+v answered for a scan they may not start", u)
		}
	}
	helper.AdminAreas = store.AreaDeep
	if _, err := r.AgentAnswer(helper, id, "read", 1, dull, "x"); err != nil {
		t.Errorf("an admin with the Deep Scan area: %v", err)
	}
}

// What the server's own AI had read of a scan is not credited to an AI app that takes it over.
func TestAgentTakesOverFromTheStart(t *testing.T) {
	r, st, admin, id := agentBook(t, fiveChapters())
	parts, _, _ := r.agentParts(id)
	sid, _ := st.RequestDeepRead(id, "admin", "parent", "", true, 1, 1, 1)
	raw, _ := json.Marshal([]savedPart{{Label: parts[0].Label, Words: parts[0].Words}, {Label: parts[1].Label, Words: parts[1].Words}})
	st.SaveDeepProgress(sid, string(raw))
	if s, err := r.AgentNext(admin, id); err != nil || s.Part != 1 {
		t.Fatalf("part %d %v, want part 1", s.Part, err)
	}
	if st.ClaimDeepRead(sid) {
		t.Fatal("the server's own AI must not read a scan an AI app took")
	}
}

// A scan an AI app paused is kept for days, but steps aside when someone starts the server's own scan.
func TestAgentScanIsKept(t *testing.T) {
	r, st, admin, id := agentBook(t, fiveChapters())
	answer := func() {
		t.Helper()
		if _, err := r.AgentNext(admin, id); err != nil {
			t.Fatal(err)
		}
		if s, err := r.AgentAnswer(admin, id, "read", 1, "["+dull+","+dull+"]", "Gemini"); err != nil || s.Part != 3 {
			t.Fatalf("part %d %v", s.Part, err)
		}
	}
	age := func(days string) {
		if _, err := st.DB.Exec(`UPDATE deep_reads SET updated_at = datetime('now', ?) WHERE status = 'reading'`, days); err != nil {
			t.Fatal(err)
		}
	}
	answer()
	if len(st.ReadingDeepScans()) != 1 {
		t.Error("a scan being read shows as such")
	}
	if _, err := st.RequestDeepRead(id, "batch", "parent", "", true, 1, 1, 1); !errors.Is(err, store.ErrDeepReadOpen) {
		t.Fatalf("a scan the app is busy with stays: %v", err)
	}
	age("-2 days")
	st.DropAgentScans(0, store.AgentScanKept)
	if len(st.ReadingDeepScans()) != 0 {
		t.Error("a paused scan is not being read")
	}
	if s, err := r.AgentNext(admin, id); err != nil || s.Part != 3 {
		t.Fatalf("two days later it goes on at part %d (%v), want 3", s.Part, err)
	}
	age("-2 days")
	if _, err := st.RequestDeepRead(id, "request", "kid", "", false, 1, 1, 1); !errors.Is(err, store.ErrDeepReadOpen) {
		t.Fatalf("someone's request doesn't end it: %v", err)
	}
	sid, err := st.RequestDeepRead(id, "admin", "parent", "", true, 1, 1, 1)
	if err != nil {
		t.Fatalf("the server's own scan can start: %v", err)
	}
	_ = st.FinishDeepRead(sid, "error", "", "x", nil)
	answer()
	age("-8 days")
	st.DropAgentScans(0, store.AgentScanKept)
	if d := st.LatestDeepRead(id); d.Status != "cancelled" {
		t.Fatalf("after a week it is dropped: %s", d.Status)
	}
}

// A scan stopped in NovelCheck is not started over because the app sends one more answer.
func TestAgentStoppedScan(t *testing.T) {
	r, st, admin, id := agentBook(t, fiveChapters())
	if _, err := r.AgentNext(admin, id); err != nil {
		t.Fatal(err)
	}
	d := st.LatestDeepRead(id)
	if ok, err := st.DecideDeepRead(d.ID, "cancel", "parent"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if _, err := r.AgentAnswer(admin, id, "read", 1, dull, "Gemini"); err == nil || !strings.Contains(err.Error(), "stopped") || !strings.Contains(err.Error(), "only if they ask") {
		t.Fatalf("it should say the scan was stopped: %v", err)
	}
	if last := st.LatestDeepRead(id); last.ID != d.ID {
		t.Fatal("a new scan was started")
	}
}

// Saved parts only count for the same stretch of text: the same label with another length (another part size) is read again.
func TestSavedPartsMustBeTheSame(t *testing.T) {
	r, st, _, id := agentBook(t, fiveChapters())
	sid, _ := st.RequestDeepRead(id, "admin", "parent", "", true, 1, 1, 1)
	parts := []Part{{Label: "about 0% in", Words: 8000}, {Label: "about 25% in", Words: 8000}}
	for _, c := range []struct {
		saved []savedPart
		want  int
	}{
		{[]savedPart{{Label: "about 0% in", Words: 8000}, {Label: "about 25% in", Words: 8000}}, 2},
		{[]savedPart{{Label: "about 0% in", Words: 2000}, {Label: "about 6% in", Words: 2000}}, 0},
		{[]savedPart{{Label: "about 0% in"}}, 1}, // saved before the length was kept
	} {
		raw, _ := json.Marshal(c.saved)
		st.SaveDeepProgress(sid, string(raw))
		if got := len(r.savedParts(sid, parts)); got != c.want {
			t.Errorf("%+v: %d parts kept, want %d", c.saved, got, c.want)
		}
	}
}

// A sample of the next book at the end is not read, and the result says so and lets a parent open it.
func TestScanSaysWhatItLeftOut(t *testing.T) {
	r, st, admin, id := agentBook(t, []chapter{{"Chapter 1", words(3000, "a")}, {"Chapter 2", words(3000, "b")}, {"Sneak Peek", spicyText(1200)}})
	s, err := r.AgentNext(admin, id)
	if err != nil || s.Of != 1 || strings.Contains(s.Question, "spicy scene") {
		t.Fatalf("the sample is not part of the question: of %d %v", s.Of, err)
	}
	if _, err = r.AgentAnswer(admin, id, "read", 1, dull, ""); err != nil {
		t.Fatal(err)
	}
	if s, err = r.AgentAnswer(admin, id, "wrap_up", 0, `{"spice_reason": "Nothing", "summary_verdict": "Sweet."}`, ""); err != nil || s.Stage != "done" {
		t.Fatal(s, err)
	}
	var notes []Note
	_ = json.Unmarshal([]byte(st.LatestDeepRead(id).Notes), &notes)
	if len(notes) != 1 || !notes[0].LeftOut || notes[0].Label != "Sneak Peek" || notes[0].From < 6000 || notes[0].To <= notes[0].From {
		t.Fatalf("notes: %+v", notes)
	}
	p, err := r.Passage(id, notes[0].From, notes[0].To, notes[0].Label)
	if err != nil || !strings.Contains(p.Text, "spicy scene") || p.To > p.Total {
		t.Fatalf("a parent can read it: %.60q (%d to %d of %d) %v", p.Text, p.From, p.To, p.Total, err)
	}
}

// The answers for parts asked together, as an AI app writes them.
func TestParseParts(t *testing.T) {
	for _, c := range []struct {
		name, out string
		want      []int // levels; nil = refused
	}{
		{"a list", "[" + kiss + "," + dull + "]", []int{2, 0}},
		{"a list in a code block with a word before it", "Here you go:\n```json\n[" + kiss + ",\n" + dull + "]\n```", []int{2, 0}},
		{"one answer", kiss, []int{2}},
		{"one answer that holds a list", `{"romance": "none", "level": 0, "content": ["war"]}`, []int{0}},
		{"a list of one", "[" + kiss + "]", []int{2}},
		{"too many", "[" + dull + "," + dull + "," + dull + "]", nil},
		{"none", "[]", nil},
		{"one without a level", "[" + kiss + `,{"romance": "none"}]`, nil},
	} {
		res, err := llm.ParseParts(c.out, 2)
		if (err != nil) != (c.want == nil) || len(res) != len(c.want) {
			t.Errorf("%s: %d answers, %v", c.name, len(res), err)
			continue
		}
		for i := range res {
			if res[i].Level != c.want[i] {
				t.Errorf("%s: answer %d is level %d, want %d", c.name, i+1, res[i].Level, c.want[i])
			}
		}
	}
}
