package store_test

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// The bigger model gives a second opinion on unsure ratings by the server's own AI only, never on a parent's, a Deep Scan's
// or an AI app's.
func TestNotSureToRecheckIsTheServersOwn(t *testing.T) {
	s := newStore(t)
	cat, _ := s.EnsureCatalog("Books", "calibre")
	two, want := 2, int64(0)
	for _, model := range []string{"qwen3:8b", "manual: mom", "deep: qwen3:8b", store.AgentLabel("Gemini"), store.AgentLabel("")} {
		id, _ := s.UpsertBook("Rated by "+model, "A", "", "")
		_ = s.AddCopy(cat, id, "/"+model, "epub", model)
		if err := s.SaveAnalysis(id, store.Analysis{SpiceLevel: &two, Confidence: "low", Model: model}); err != nil {
			t.Fatal(err)
		}
		if model == "qwen3:8b" {
			want = id
		}
	}
	if ids, err := s.NotSureToRecheck(10); err != nil || len(ids) != 1 || ids[0] != want {
		t.Errorf("got %v %v, want only the small model's own (%d)", ids, err, want)
	}
}
