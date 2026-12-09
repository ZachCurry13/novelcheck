package api_test

import "testing"

// The jobs list names the smart library, which an admin can pause and resume.
func TestJobsList(t *testing.T) {
	srv, _ := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	find := func() map[string]any {
		res, out := admin.do("GET", "/api/admin/jobs", nil, false)
		if res.StatusCode != 200 {
			t.Fatalf("jobs: %d", res.StatusCode)
		}
		for _, j := range out["jobs"].([]any) {
			if m := j.(map[string]any); m["id"] == "smart-read" {
				return m
			}
		}
		t.Fatal("no smart library line")
		return nil
	}
	if find()["state"] != "off" {
		t.Fatalf("starts off: %v", find())
	}
	if res, _ := admin.do("PUT", "/api/admin/jobs/smart-read", map[string]any{"on": true}, true); res.StatusCode != 200 {
		t.Fatalf("switch on: %d", res.StatusCode)
	}
	if find()["state"] == "off" {
		t.Fatal("still off after switching on")
	}
}
