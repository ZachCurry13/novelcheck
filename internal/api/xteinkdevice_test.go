package api_test

import (
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
	xteinkapp "github.com/zachcurry13/novelcheck/xteink-app"
)

// An Xteink next to a Kindle with the app and the plugin: it stays a reader of its own, is measured against its own app's
// version, and is asked only for what its app can do.
func TestXteinkNextToAKindle(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	u, _ := st.UserByName("admin")
	st.SaveDeviceInfo(u.ID, "Sam's Xteink", "xteink 0.9.0")
	st.AutoLink(u.ID, "Sam's Xteink")
	st.SaveDeviceInfo(u.ID, "Sam's Kindle", "1.2.0")
	st.AutoLink(u.ID, "Sam's Kindle")
	if l := st.DeviceLinks(u.ID); len(l) != 0 {
		t.Fatalf("an Xteink and a Kindle are not one reader: %v", l)
	}
	st.SaveDeviceInfo(u.ID, "Kindle (Amazon reader)", "app 1.2.0")
	st.AutoLink(u.ID, "Kindle (Amazon reader)")
	if l := st.DeviceLinks(u.ID); l["Sam's Xteink"] != "" || l["Kindle (Amazon reader)"] != "Sam's Kindle" {
		t.Fatalf("the app and the plugin are one Kindle, the Xteink is not part of it: %v", l)
	}
	if _, k := admin.do("GET", "/api/me/kindles", nil, false); k["xteink_latest"] != xteinkapp.Version {
		t.Fatalf("the newest version: %v", k)
	}
	for device, want := range map[string]string{"Sam's Xteink": "xteink", "Sam's Kindle": "plugin", "Kindle (Amazon reader)": "app"} {
		if _, r := admin.do("GET", "/api/me/kindle-tasks?device="+strings.ReplaceAll(device, " ", "%20"), nil, false); r["kind"] != want {
			t.Errorf("%s is a %v, not a %s", device, r["kind"], want)
		}
	}
	if res, _ := admin.do("POST", "/api/me/kindle-tasks", map[string]any{"device": "Sam's Xteink", "kind": "remove_store", "filenames": []string{"a"}}, true); res.StatusCode != 400 {
		t.Errorf("an Xteink has no Amazon books: %d", res.StatusCode)
	}
	_, h := admin.do("GET", "/api/admin/health", nil, false)
	if s := toJSON(h); !strings.Contains(s, "Xteink app 0.9.0 is out of date (newest "+xteinkapp.Version+")") || !strings.Contains(s, "A newer version shows under More in the app.") {
		t.Errorf("health: %s", s)
	}
	if store.DeviceKind("xteinkish 1.0") != "plugin" || store.DeviceKind("") != "plugin" {
		t.Error("only the app's own mark makes an Xteink")
	}
}
