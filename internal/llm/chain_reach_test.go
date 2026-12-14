package llm

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Asking fails two ways: the AI answers badly (Reached, so the same text will fail again) or cannot be reached.
func TestAskErrorSaysIfTheAIAnswered(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"no json here"}}]}`))
	}))
	ai := store.AIConfig{Name: "x", BaseURL: srv.URL + "/v1", Models: []string{"m"}}
	reject := func(string) error { return errors.New("no recap") }
	_, err = Ask(context.Background(), st, []store.AIConfig{ai}, 0, "s", "u", reject)
	var ae *AskError
	if !errors.As(err, &ae) || !ae.Reached {
		t.Fatalf("a bad answer: %v", err)
	}
	srv.Close() // now nothing is listening
	_, err = Ask(context.Background(), st, []store.AIConfig{ai}, 0, "s", "u", reject)
	if !errors.As(err, &ae) || ae.Reached {
		t.Fatalf("an AI that is off: %v", err)
	}
}
