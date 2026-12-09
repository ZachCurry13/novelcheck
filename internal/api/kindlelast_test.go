package api_test

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A device that has nothing missing counts as just backed up, and the report answer tells the Kindle when that was
// (0 before any backup), so the app can back up by itself when the plugin has not.
func TestKindleLastBackup(t *testing.T) {
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.DataDir = t.TempDir() })
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, ks := admin.do("GET", "/api/me/kosync", nil, false)
	sum := md5.Sum([]byte(ks["code"].(string)))
	key := hex.EncodeToString(sum[:])
	post := func(path string, body any) map[string]any {
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", srv.URL+"/kosync/plugin/"+path, bytes.NewReader(b))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", key)
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != 200 {
			t.Fatalf("%s: %v %v", path, err, res)
		}
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return out
	}
	report := map[string]any{"device": "Test Kindle", "plugin_version": "app 1.0.0", "books": []any{}}
	if got := post("device", report)["backup_last"]; got != float64(0) {
		t.Fatalf("before any backup: %v", got)
	}
	post("kindle/check", map[string]any{"device": "Test Kindle", "files": []any{}})
	if got, _ := post("device", report)["backup_last"].(float64); got < 1e9 {
		t.Fatalf("after a backup check: %v", got)
	}
}
