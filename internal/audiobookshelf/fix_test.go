package audiobookshelf

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type broken string

func (b broken) RoundTrip(*http.Request) (*http.Response, error) { return nil, errors.New(string(b)) }

// An account that may read but not edit is told so; a server that doesn't answer is something else, whatever its port is.
func TestApplyFixSaysWhatIsWrong(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer srv.Close()
	fix := Fix{Title: "Dune"}
	if err := (&Client{Base: srv.URL}).ApplyFix(context.Background(), "li", fix); !errors.Is(err, ErrNoEditRights) {
		t.Errorf("not allowed to edit: %v", err)
	}
	gone := &Client{Base: "http://abs.test", HTTP: &http.Client{Transport: broken("dial tcp 127.0.0.1:40321: connection refused")}}
	if err := gone.ApplyFix(context.Background(), "li", fix); !errors.Is(err, ErrUnreachable) || errors.Is(err, ErrNoEditRights) {
		t.Errorf("no answer: %v", err)
	}
}
