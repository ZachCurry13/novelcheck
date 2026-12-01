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
