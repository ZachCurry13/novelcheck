package api_test

import (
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
	srv, _ := setupWith(t, nil)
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
	for _, c := range []struct{ m, p string }{{"DELETE", "/api/admin/server-errors"}, {"GET", "/api/admin/jobs"}, {"GET", "/api/admin/users"}, {"GET", "/api/me/keys"}} {
		if got := try(dk, c.m, c.p); got != 401 {
			t.Errorf("%s %s with a diagnostics key: %d, want 401", c.m, c.p, got)
		}
	}
}

// An agent key may also start a book check and read its answer, and nothing else that changes anything; the guide is
// readable by any key.
func TestAgentKey(t *testing.T) {
	srv, _ := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	_, plain := admin.do("POST", "/api/me/keys", map[string]any{"name": "plain"}, true)
	_, agent := admin.do("POST", "/api/me/keys", map[string]any{"name": "helper", "agent": true}, true)
	try := func(key, method, path string) int {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(`{"query":""}`))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("X-NovelCheck", "1")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	pk, ak := plain["key"].(string), agent["key"].(string)
	if c := try(ak, "POST", "/api/check?async=1"); c != 202 {
		t.Errorf("agent key starting a check: %d", c)
	}
	if c := try(pk, "POST", "/api/check?async=1"); c != 401 {
		t.Errorf("plain key starting a check: %d, want 401", c)
	}
	for _, c := range []struct{ m, p string }{{"POST", "/api/books/1/wish"}, {"PUT", "/api/me/password"}, {"POST", "/api/admin/rerate"}} {
		if got := try(ak, c.m, c.p); got != 401 {
			t.Errorf("%s %s with an agent key: %d, want 401", c.m, c.p, got)
		}
	}
	for _, k := range []string{pk, ak} {
		if c := try(k, "GET", "/api/agent/guide"); c != 200 {
			t.Errorf("guide: %d", c)
		}
	}
}
