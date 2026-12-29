package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStripThinking(t *testing.T) {
	cases := map[string]string{
		`{"spice_level": 1}`: `{"spice_level": 1}`,
		"<think>Maybe {\"level\": 5}? No.</think>\n{\"spice_level\": 1}": `{"spice_level": 1}`,
		// Some templates open the notes in the prompt, so only the end tag shows.
		"The blurb says {x}.</think>{\"spice_level\": 2}": `{"spice_level": 2}`,
	}
	for in, want := range cases {
		if got, err := stripThinking(in); err != nil || got != want {
			t.Errorf("%q → %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := stripThinking("<think>Let me look at the blurb {"); !errors.Is(err, ErrOnlyThinking) {
		t.Fatalf("cut-off thinking: %v", err)
	}
}

// With a person waiting, a local thinking model is told not to think; rating a book in the background, it may.
func TestQuickDoesNotThink(t *testing.T) {
	var effort string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Effort string `json:"reasoning_effort"`
		}
		_ = json.NewDecoder(r.Body).Decode(&b)
		effort = b.Effort
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{}"}}]}`))
	}))
	defer srv.Close()
	for want, ctx := range map[string]context.Context{"none": Quick(t.Context()), "": t.Context()} {
		if _, _, err := (&Client{BaseURL: srv.URL}).Complete(ctx, "qwen3.5:4b", "s", "u"); err != nil || effort != want {
			t.Errorf("%q, want %q: %v", effort, want, err)
		}
	}
}
