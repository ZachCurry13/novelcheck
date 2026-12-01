package api_test

import "testing"

// Each person's notice switches: all on to start, saved per person, unknown names ignored.
func TestNoticeSwitches(t *testing.T) {
	srv, _ := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	res, out := admin.do("GET", "/api/me/notices", nil, false)
	if res.StatusCode != 200 || out["new_books"] != true || out["problems"] != true || len(out) != 7 {
		t.Fatalf("start: %d %v", res.StatusCode, out)
	}
	res, out = admin.do("PUT", "/api/me/notices", map[string]any{"new_books": false, "new_audio": false, "bogus": false}, true)
	if res.StatusCode != 200 || out["new_books"] != false || out["new_audio"] != false || out["reading"] != true || len(out) != 7 {
		t.Fatalf("saved: %d %v", res.StatusCode, out)
	}
	_, out = admin.do("PUT", "/api/me/notices", map[string]any{"new_books": true}, true)
	if out["new_books"] != true || out["new_audio"] != false {
		t.Fatalf("one back on: %v", out)
	}
}
