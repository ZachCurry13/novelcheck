package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A thinking model spends its answer budget thinking first; a photo read with 300 tokens came back empty.
func TestReadImageGivesAThinkingModelRoomToThink(t *testing.T) {
	var got struct {
		MaxTokens int `json:"max_tokens"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{}"}}]}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL}
	if _, _, err := c.ReadImage(context.Background(), "qwen3.5:4b", "p", []byte("x"), "image/jpeg"); err != nil {
		t.Fatal(err)
	}
	if got.MaxTokens < 4000 {
		t.Fatalf("a thinking model got %d answer tokens", got.MaxTokens)
	}
}

// A local thinking model is told not to think for a cover photo; a server that refuses gets asked again without it.
func TestReadImageTurnsThinkingOffForALocalModelAndFallsBack(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Effort string `json:"reasoning_effort"`
		}
		_ = json.NewDecoder(r.Body).Decode(&b)
		seen = append(seen, b.Effort)
		if b.Effort != "" {
			http.Error(w, `{"error":"unknown field"}`, http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"title\":\"x\"}"}}]}`))
	}))
	defer srv.Close()
	out, _, err := (&Client{BaseURL: srv.URL}).ReadImage(context.Background(), "qwen3.5:4b", "p", []byte("x"), "image/jpeg")
	if err != nil || out == "" {
		t.Fatalf("no answer after the fallback: %q %v", out, err)
	}
	if len(seen) != 2 || seen[0] != "none" || seen[1] != "" {
		t.Fatalf("requests asked for %q", seen)
	}
}
