package api_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// A model that fails half its tries shows up on the Health page in plain words; a steady one does not.
func TestHealthNamesAFailingModel(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	for i := 0; i < 6; i++ {
		_ = st.RecordRun("flaky:7b", i < 2, time.Second, "unusable answer")
		_ = st.RecordRun("steady:7b", true, time.Second, "")
	}
	_, h := admin.do("GET", "/api/admin/health", nil, false)
	text, _ := json.Marshal(h["items"])
	if !strings.Contains(string(text), "flaky:7b fails often") || !strings.Contains(string(text), "only 2 of 6 times") || strings.Contains(string(text), "steady:7b fails") {
		t.Fatalf("health: %s", text)
	}
}
