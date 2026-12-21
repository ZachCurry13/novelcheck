package api_test

import (
	"net/http"
	"strings"
	"testing"
)

// A ChatGPT action can't add the X-NovelCheck header, so a call that carries a key doesn't need it; a call without
// a key still does (that is what stops another site riding on a signed-in browser), and the action schema is served.
func TestAgentKeyNeedsNoHeader(t *testing.T) {
	srv, _ := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	_, agent := admin.do("POST", "/api/me/keys", map[string]any{"name": "helper", "agent": true}, true)
	key, _ := agent["key"].(string)
	post := func(auth string) int {
		req, _ := http.NewRequest("POST", srv.URL+"/api/agent/check", strings.NewReader(`{"title":"Header Book","author":"A. Writer"}`))
		req.Header.Set("Content-Type", "application/json")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if c := post("Bearer " + key); c != 200 {
		t.Errorf("agent key without the header: %d, want 200", c)
	}
	if c := post(""); c == 200 {
		t.Errorf("no key and no header was let through")
	}
	req, _ := http.NewRequest("GET", srv.URL+"/api/agent/openapi.json", nil)
	req.Header.Set("Authorization", "Bearer "+key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Errorf("the action schema: %d, want 200", res.StatusCode)
	}
}
