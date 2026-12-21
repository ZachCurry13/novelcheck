package deepread

import (
	"errors"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A helper reads a book the way the server's own scan does: part, second look, second opinion, wrap-up, and the rating
// is saved as a Deep Scan's.
func TestAgentDeepScan(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	calibreDir := t.TempDir()
	path := writeBook(t, calibreDir)
	cat, _ := st.EnsureCatalog("Calibre Main", "calibre")
	id, _ := st.UpsertBook("Mixed Book", "Author", "", "")
	_ = st.AddCopy(cat, id, path, "epub", "5")
	r := New(st, calibreDir)
	parent, _ := st.CreateUser("parent", "x", store.RoleAdmin)
	parent.Owner = true
	kid, _ := st.CreateUser("kid", "x", store.RoleEditor)

	if _, err := r.AgentNext(kid, id); err == nil || !strings.Contains(err.Error(), "parent") {
		t.Fatalf("someone who may not start a Deep Scan: %v", err)
	}
	s, err := r.AgentNext(parent, id)
	if err != nil || s.Stage != "read" || s.Part != 1 || s.Of != 1 || !strings.Contains(s.Question, "spicy") {
		t.Fatalf("first step: %+v %v", s, err)
	}
	if again, err := r.AgentNext(parent, id); err != nil || again.Stage != "read" {
		t.Fatalf("asking again goes on with the same scan: %+v %v", again, err)
	}
	if _, err := r.AgentAnswer(parent, id, "read", "no json here", "Gemini"); !errors.Is(err, ErrAgentAnswer) {
		t.Fatalf("an unusable answer: %v", err)
	}
	s, err = r.AgentAnswer(parent, id, "read", `{"romance": "a couple has sex, described in detail", "level": 4, "note": "An explicit scene.", "nudity": true}`, "Gemini")
	if err != nil || s.Stage != "confirm" {
		t.Fatalf("a part at 3 or more gets a second look: %+v %v", s, err)
	}
	open, _ := jsonStrings(openingRE.FindAllString(s.Question, 3))
	s, err = r.AgentAnswer(parent, id, "confirm", `{"how_far": "detailed_sex", "sex_sentences": `+open+`, "evidence": "a couple has sex", "scene": "Two adults have sex, described."}`, "Gemini")
	if err != nil || s.Stage != "second" {
		t.Fatalf("level 4 gets a second opinion: %+v %v", s, err)
	}
	s, err = r.AgentAnswer(parent, id, "second", `{"described": true, "why": "the scene is on the page"}`, "Gemini")
	if err != nil || s.Stage != "wrap_up" {
		t.Fatalf("after the last part: %+v %v", s, err)
	}
	s, err = r.AgentAnswer(parent, id, "wrap_up", `{"spice_reason": "Explicit scene in Chapter 2", "summary_verdict": "Mostly sweet, with one explicit chapter."}`, "Gemini")
	if err != nil || s.Stage != "done" || s.Level == nil || *s.Level != 4 {
		t.Fatalf("done: %+v %v", s, err)
	}
	b, _ := st.BookByID(id, nil)
	if b.Status != "analyzed" || b.SpiceLevel == nil || *b.SpiceLevel != 4 || b.AnalysisModel != "deep: Gemini (AI app)" {
		t.Fatalf("saved as a Deep Scan's: %+v", b)
	}
	if d := st.LatestDeepRead(id); d == nil || d.Status != "done" || d.Source != "agent" {
		t.Fatalf("the scan is on record: %+v", d)
	}
}

func jsonStrings(s []string) (string, error) {
	out := "["
	for i, x := range s {
		if i > 0 {
			out += ","
		}
		out += `"` + x + `"`
	}
	return out + "]", nil
}
