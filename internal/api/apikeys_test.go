package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// A key made in the app reads what its person can read; it changes nothing and reaches neither the admin pages nor the
// codes that would let a script act as the person.
func TestReadOnlyKey(t *testing.T) {
	srv, st := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	_, _ = st.UpsertBook("Key Book", "A. Writer", "", "")
	_, k := admin.do("POST", "/api/me/keys", map[string]any{"name": "dashboard"}, true)
	key, _ := k["key"].(string)
	if len(key) < 20 || key[:5] != "ncak_" {
		t.Fatalf("the key: %v", k)
	}
	try := func(method, path string) int {
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("X-NovelCheck", "1")
		res, err := http.DefaultClient.Do(req) // no cookie: only the key
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if c := try("GET", "/api/books"); c != 200 {
		t.Errorf("reading with a key: %d", c)
	}
	for _, c := range []struct{ m, p string }{{"POST", "/api/me/fields"}, {"GET", "/api/admin/jobs"}, {"GET", "/api/me/kosync"}, {"GET", "/api/me/keys"}} {
		if got := try(c.m, c.p); got != 401 {
			t.Errorf("%s %s with a key: %d, want 401", c.m, c.p, got)
		}
	}
	_, list := admin.doList("GET", "/api/me/keys")
	if len(list) != 1 || list[0]["key"] != nil {
		t.Fatalf("the list never shows the key: %v", list)
	}
	admin.do("DELETE", "/api/me/keys/"+itoa(int64(list[0]["id"].(float64))), nil, true)
	if c := try("GET", "/api/books"); c != 401 {
		t.Errorf("a deleted key: %d", c)
	}
}

// A diagnostics key (an admin's only) also reads the server's errors and health, and nothing else under admin.
func TestDiagnosticsKey(t *testing.T) {
	srv, st := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	_, plain := admin.do("POST", "/api/me/keys", map[string]any{"name": "plain"}, true)
	_, diag := admin.do("POST", "/api/me/keys", map[string]any{"name": "logs", "diagnostics": true}, true)
	try := func(key, method, path string) int {
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("X-NovelCheck", "1")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	pk, dk := plain["key"].(string), diag["key"].(string)
	for _, p := range []string{"/api/admin/server-errors", "/api/admin/diagnostics", "/api/admin/health"} {
		if c := try(dk, "GET", p); c != 200 {
			t.Errorf("diagnostics key %s: %d", p, c)
		}
		if c := try(pk, "GET", p); c != 401 {
			t.Errorf("plain key %s: %d, want 401", p, c)
		}
	}
	// the reports e-readers send, and what their own sync asked for, only when asked for
	_, me := admin.do("GET", "/api/me/kosync", nil, false)
	ask := func(method, path, code, body string) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", code)
		if res, err := http.DefaultClient.Do(req); err == nil {
			res.Body.Close()
		}
	}
	code := me["code"].(string)
	ask("POST", "/kosync/plugin/debug", code, `{"device": "Bedside", "version": "xteink 1.0.0", "text": "XTEINK APP LOG (a problem)\nit broke"}`)
	ask("PUT", "/kosync/api/v1/shelves/0123456789abcdef0123456789abcdef", code, `{"items": [{"shelf": "Secret shelf", "at": 5}]}`)
	ask("GET", "/users/auth", "wrong", "")
	text := func(path string) string {
		req, _ := http.NewRequest("GET", srv.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+dk)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return string(b)
	}
	feed, _ := st.NewWishFeedToken()
	if got := text("/api/admin/diagnostics"); strings.Contains(got, "it broke") {
		t.Error("the report an admin copies holds the e-readers' reports")
	} else if strings.Contains(got, feed) || !strings.Contains(got, "wish_feed_token = (set)") {
		t.Error("the report shows the wish feed's secret")
	}
	got := text("/api/admin/diagnostics?logs=1")
	for _, want := range []string{"it broke", `PUT /kosync/api/v1/shelves/{book} -> 404, signed as "admin"`, "{items: 1 x {at: number, shelf: text}}", `GET /users/auth -> 401`} {
		if !strings.Contains(got, want) {
			t.Errorf("the reports lack %q:\n%s", want, got[strings.Index(got, "== What the e-readers"):])
		}
	}
	if strings.Contains(got, "Secret shelf") || strings.Contains(got, "0123456789abcdef") || strings.Contains(got, code) {
		t.Error("the reports hold a value, a fingerprint or the sync code")
	}
	for _, c := range []struct{ m, p string }{{"DELETE", "/api/admin/server-errors"}, {"GET", "/api/admin/jobs"}, {"GET", "/api/admin/users"}, {"GET", "/api/me/keys"}} {
		if got := try(dk, c.m, c.p); got != 401 {
			t.Errorf("%s %s with a diagnostics key: %d, want 401", c.m, c.p, got)
		}
	}
}

// An agent key looks a book up and sends a rating (the helper's AI does the rating, not the server's), and nothing else
// that changes anything; the guide is readable by any key; a key can expire.
func TestAgentKey(t *testing.T) {
	srv, st := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	_, plain := admin.do("POST", "/api/me/keys", map[string]any{"name": "plain"}, true)
	_, agent := admin.do("POST", "/api/me/keys", map[string]any{"name": "helper", "agent": true}, true)
	send := func(key, method, path, body string) (int, map[string]any) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("X-NovelCheck", "1")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	pk, ak := plain["key"].(string), agent["key"].(string)
	if c, _ := send(pk, "POST", "/api/agent/check", `{"title":"Fresh Book","author":"A. Writer"}`); c != 401 {
		t.Errorf("plain key looking a book up: %d, want 401", c)
	}
	for _, c := range []struct{ m, p string }{{"POST", "/api/check?async=1"}, {"POST", "/api/books/1/wish"}, {"PUT", "/api/me/password"}, {"POST", "/api/admin/rerate"}} {
		if got, _ := send(ak, c.m, c.p, `{}`); got != 401 {
			t.Errorf("%s %s with an agent key: %d, want 401", c.m, c.p, got)
		}
	}
	for _, k := range []string{pk, ak} {
		if c, _ := send(k, "GET", "/api/agent/guide", ""); c != 200 {
			t.Errorf("guide: %d", c)
		}
	}
	if c, _ := send(pk, "POST", "/api/agent/deep/next", `{"book_id":1}`); c != 401 {
		t.Errorf("plain key starting a deep scan: %d, want 401", c)
	}
	if c, _ := send(ak, "POST", "/api/agent/deep/next", `{"book_id":1}`); c == 401 {
		t.Errorf("agent key starting a deep scan was refused as signed out")
	}
	if c, out := send(ak, "GET", "/api/agent/books?q=nothing-here", ""); c != 200 || out["books"] == nil {
		t.Errorf("finding books: %d %v", c, out)
	}
	c, out := send(ak, "POST", "/api/agent/check", `{"title":"Fresh Book","author":"A. Writer"}`)
	id, _ := out["book_id"].(float64)
	if c != 200 || out["rated"] != false || id == 0 || !strings.Contains(out["rules"].(string), "spice") {
		t.Fatalf("a new book comes back with the rules: %d %v", c, out)
	}
	if c, _ := send(ak, "POST", "/api/agent/ratings", `{"book_id":`+itoa(int64(id))+`,"verdict":"nonsense"}`); c != 422 {
		t.Errorf("an unusable rating: %d, want 422", c)
	}
	verdict := `{"spice_level": 2, "spice_reason": "passionate kissing", "confidence": "high", "summary_verdict": "Kissing only.", "premise": "Two rivals."}`
	c, out = send(ak, "POST", "/api/agent/ratings", `{"book_id":`+itoa(int64(id))+`,"verdict":`+verdict+`}`)
	book, _ := out["book"].(map[string]any)
	if c != 200 || out["rated"] != true || book["spice_level"] != float64(2) {
		t.Fatalf("a good rating is saved: %d %v", c, out)
	}
	if c, _ := send(ak, "POST", "/api/agent/ratings", `{"book_id":`+itoa(int64(id))+`,"verdict":`+verdict+`}`); c != 409 {
		t.Errorf("a second rating: %d, want 409", c)
	}
	if c, out := send(ak, "POST", "/api/agent/check", `{"title":"Fresh Book","author":"A. Writer"}`); c != 200 || out["rated"] != true {
		t.Errorf("a rated book comes back as it is: %d %v", c, out)
	}
	_ = st
	_, gone := admin.do("POST", "/api/me/keys", map[string]any{"name": "short", "days": 30}, true)
	if c, _ := send(gone["key"].(string), "GET", "/api/books", ""); c != 200 {
		t.Errorf("a key before it expires: %d", c)
	}
	st.DB.MustExec(`UPDATE api_keys SET expires_at = 1 WHERE name = 'short'`)
	if c, _ := send(gone["key"].(string), "GET", "/api/books", ""); c != 401 {
		t.Errorf("an expired key: %d, want 401", c)
	}
}
