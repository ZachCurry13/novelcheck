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

// Asking fails in several ways: the AI answers badly or can't take a text that long (Unusable: less text may do), it breaks
// off or refuses for another reason (only Reached: the same text will fail again), or it cannot be reached.
func TestAskErrorSaysIfTheAIAnswered(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	status, body := 200, `{"choices":[{"message":{"role":"assistant","content":"no json here"}}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	ai := store.AIConfig{Name: "x", BaseURL: srv.URL + "/v1", Models: []string{"m"}}
	reject := func(string) error { return errors.New("no recap") }
	_, err = Ask(context.Background(), st, []store.AIConfig{ai}, 0, "s", "u", reject)
	var ae *AskError
	if !errors.As(err, &ae) || !ae.Reached || !ae.Unusable {
		t.Fatalf("a bad answer: %v", err)
	}
	for msg, tooLong := range map[string]bool{"the request exceeds the available context size": true, "model not found": false} {
		status, body = 400, `{"error":{"message":"`+msg+`"}}`
		_, err = Ask(context.Background(), st, []store.AIConfig{ai}, 0, "s", "u", reject)
		if !errors.As(err, &ae) || !ae.Reached || ae.Unusable != tooLong {
			t.Fatalf("%s: %+v", msg, err)
		}
	}
	srv.Close() // now nothing is listening
	_, err = Ask(context.Background(), st, []store.AIConfig{ai}, 0, "s", "u", reject)
	if !errors.As(err, &ae) || ae.Reached || ae.Unusable {
		t.Fatalf("an AI that is off: %v", err)
	}
}
