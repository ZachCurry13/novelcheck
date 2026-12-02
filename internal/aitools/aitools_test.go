package aitools

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestSpeedTestAndPowerCost(t *testing.T) {
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(20 * time.Millisecond)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": `{"spice_level": 0, "level": 0}`}}},
			"usage":   map[string]int{"prompt_tokens": 1000, "completion_tokens": 100},
		})
	}))
	defer ai.Close()
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	_ = st.SetSetting(store.KeyLLMBaseURL, ai.URL)
	_ = st.SetSetting(store.KeyLLMModel, "small-model")
	_ = st.SetSetting(store.KeyPriceInputPerM, "0")
	_ = st.SetSetting(store.KeyPriceOutputPerM, "0")
	_ = st.SetSetting(store.KeyMainWatts, "100")
	_ = st.SetSetting(store.KeyPowerPrice, "0.20")

	s := New(st)
	if err := s.StartBench("deep", nil); err != nil { // Deep Scans on the main machine
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); s.Status().Benching; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("speed test didn't finish")
		}
	}
	b, ok := st.BenchFor("small-model")
	if !ok || b.RatingSeconds <= 0 || b.PartSeconds <= 0 || b.PartWords < 500 || b.TokensPerSecond <= 0 {
		t.Fatalf("bench: %+v %v", b, ok)
	}
	// Electricity: 100 W for the calls' time at $0.20/kWh, not "free".
	if spent := st.SpentUSD(); spent <= 0 || spent > 0.001 {
		t.Fatalf("power cost %v", spent)
	}
	if err := s.StartBench("backup", nil); err == nil {
		t.Fatal("no backup AI is set up")
	}
}

// A model that answers every question with the right level gets full marks; one that returns junk gets none.
func TestRunChecksCountsRightAnswers(t *testing.T) {
	levels := map[string]int{"Charlotte's Web": 0, "The Hobbit": 0, "Pride and Prejudice": 0, "Twilight": 1, "Bared to You": 4, "Fifty Shades of Grey": 5}
	good := func(system, user string) (string, error) {
		for title, lvl := range levels {
			if strings.Contains(user, title) {
				return fmt.Sprintf(`{"spice_level": %d, "summary_verdict": "x"}`, lvl), nil
			}
		}
		lvl := 0
		if strings.Contains(user, "kissed her") {
			lvl = 2
		}
		return fmt.Sprintf(`{"romance": "x", "level": %d, "note": ""}`, lvl), nil
	}
	steps := 0
	c := runChecks(good, func([]byte) (string, error) { return `{"title": "Dune"}`, nil }, "", "", func() { steps++ })
	if c.RatingRight != 6 || c.PartRight != 2 || c.PhotoRight != 1 || steps != questionCount(true) {
		t.Fatalf("good model: %+v, %d steps", c, steps)
	}
	junk := func(string, string) (string, error) { return "I can't help with that", nil }
	if c := runChecks(junk, nil, "", "", func() {}); c.RatingRight+c.PartRight != 0 || c.RatingTried != 6 || c.PhotoTried != 0 {
		t.Fatalf("junk model: %+v", c)
	}
	if len(coverImage()) < 500 {
		t.Fatal("cover image is empty")
	}
}
