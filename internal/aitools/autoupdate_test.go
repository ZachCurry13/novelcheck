package aitools

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/ollama"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestSmallPieces(t *testing.T) {
	if keepFor("1h") != "1h" || keepFor(" Always ") != "-1" || keepFor("") != "" || keepFor("whatever") != "" {
		t.Fatal("keep-warm setting")
	}
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	soon := now.Add(5 * time.Minute).Format(time.RFC3339Nano)
	if !touched("", false, soon, now) || touched(soon, true, soon, now) || touched("", false, now.Add(time.Hour).Format(time.RFC3339Nano), now) {
		t.Fatal("a fresh use is told apart from a countdown")
	}
	if !overnight(time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)) || overnight(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)) {
		t.Fatal("overnight window")
	}
	if previousName("llama3.2") != "llama3.2:novelcheck-previous" || previousName("qwen2.5:7b") != "qwen2.5:7b-novelcheck-previous" {
		t.Fatal("previous name")
	}
}

// A new model version that answers is kept; one that answers nothing is replaced by the old version again.
func TestAutoUpdateRollsBack(t *testing.T) {
	for _, answer := range []string{"OK", ""} {
		var mu sync.Mutex
		var calls []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			mu.Lock()
			calls = append(calls, r.URL.Path+" "+strings.TrimSpace(string(b)))
			mu.Unlock()
			switch r.URL.Path {
			case "/api/pull":
				_, _ = w.Write([]byte(`{"status":"success"}` + "\n"))
			case "/v1/chat/completions":
				_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}}})
			}
		}))
		d, err := db.Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		st := store.New(d)
		_ = st.SetSetting(store.KeyLLMBaseURL, srv.URL+"/v1")
		_ = st.SetSetting(store.KeyLLMModel, "m:1b")
		_ = st.SetSetting(store.KeyAutoUpdate, "true")
		s := New(st)
		s.updates = []ollama.Update{{Server: srv.URL, Model: "m:1b", Digest: "x"}}
		s.applyUpdates(t.Context(), time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC))

		all := strings.Join(calls, "\n")
		copies := strings.Count(all, "/api/copy")
		if answer == "OK" && (copies != 1 || len(s.Status().Updates) != 0) {
			t.Fatalf("good update: %d copies, pending %v\n%s", copies, s.Status().Updates, all)
		}
		if answer == "" && (copies != 2 || !strings.Contains(all, `{"destination":"m:1b","source":"m:1b-novelcheck-previous"}`)) {
			t.Fatalf("bad update was not rolled back:\n%s", all)
		}
		if !strings.Contains(all, "/api/delete") {
			t.Fatal("the spare copy is cleaned up")
		}
		srv.Close()
		d.Close()
	}
	// by day, or switched off, nothing happens
	d, _ := db.Open(t.TempDir())
	defer d.Close()
	s := New(store.New(d))
	s.updates = []ollama.Update{{Server: "http://127.0.0.1:1", Model: "m"}}
	s.applyUpdates(t.Context(), time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
}
