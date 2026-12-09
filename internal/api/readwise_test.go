package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/readwise"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Connecting checks the token with Readwise; waiting highlights are sent once, with title and author, and not again.
func TestReadwiseSend(t *testing.T) {
	var got []map[string]any
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Token good" {
			w.WriteHeader(401)
			return
		}
		if r.URL.Path == "/auth/" {
			w.WriteHeader(204)
			return
		}
		var body struct{ Highlights []map[string]any }
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		got = append(got, body.Highlights...)
		w.WriteHeader(200)
	}))
	defer fake.Close()
	old := readwise.BaseURL
	readwise.BaseURL = fake.URL
	defer func() { readwise.BaseURL = old }()

	srv, st := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	id, _ := st.UpsertBook("Readwise Book", "A. Writer", "", "")
	_, _ = st.SaveHighlights(1, id, []store.Highlight{{Text: "A line worth keeping", Note: "so true", TakenAt: "2026-12-01 20:15:00", Device: "Kindle"}})

	if res, _ := admin.do("PUT", "/api/me/readwise", map[string]any{"token": "bad"}, true); res.StatusCode != 400 {
		t.Fatalf("a bad token: %d", res.StatusCode)
	}
	if res, st := admin.do("PUT", "/api/me/readwise", map[string]any{"token": "good"}, true); res.StatusCode != 200 || st["waiting"] != float64(1) {
		t.Fatalf("connect: %d %v", res.StatusCode, st)
	}
	if res, st := admin.do("POST", "/api/me/readwise/send", nil, true); res.StatusCode != 200 || st["waiting"] != float64(0) {
		t.Fatalf("send: %d %v", res.StatusCode, st)
	}
	if len(got) != 1 || got[0]["title"] != "Readwise Book" || got[0]["author"] != "A. Writer" || got[0]["highlighted_at"] != "2026-12-01T20:15:00Z" {
		t.Fatalf("what Readwise got: %v", got)
	}
	admin.do("POST", "/api/me/readwise/send", nil, true)
	if len(got) != 1 {
		t.Fatalf("sent again: %v", got)
	}
}
