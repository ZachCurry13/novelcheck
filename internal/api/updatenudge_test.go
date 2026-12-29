package api

import (
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
	xteinkapp "github.com/zachcurry13/novelcheck/xteink-app"
)

func TestVersionsBehind(t *testing.T) {
	if versionsBehind("1.2.0", "1.26.0") != 24 || versionsBehind("1.26.0", "1.26.0") != 0 || versionsBehind("1.30.0", "1.26.0") != 0 || versionsBehind("1.2.0", "2.0.0") != 0 {
		t.Fatal("versions behind")
	}
}

// One notice per person, Kindle and version; a new version is new again; a Kindle that is up to date or long silent gets none.
func TestNudgeOncePerVersion(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	s := &Server{Store: st}
	u, err := st.CreateUser("alex", "hash", store.RoleEditor)
	if err != nil {
		t.Fatal(err)
	}
	id := u.ID
	st.SaveDeviceInfo(id, "Her Kindle", "app 1.2.0")
	if n := s.nudgeOnce(); n != 1 {
		t.Fatalf("first look: %d", n)
	}
	if n := s.nudgeOnce(); n != 0 {
		t.Fatalf("told once: %d", n)
	}
	_ = st.SetSetting(nudgeKey(id, "Her Kindle", "app"), "1.1.0") // as if told about an older version
	if n := s.nudgeOnce(); n != 1 {
		t.Fatalf("a new version is told again: %d", n)
	}
	_, _ = st.DB.Exec(`UPDATE device_info SET reported_at = 1`) // silent for ages
	_ = st.SetSetting(nudgeKey(id, "Her Kindle", "app"), "")
	if n := s.nudgeOnce(); n != 0 {
		t.Fatalf("not nagged when silent: %d", n)
	}
	st.SaveDeviceInfo(id, "Her Xteink", "xteink 0.9.0")
	st.SaveDeviceInfo(id, "Her new Xteink", "xteink "+xteinkapp.Version)
	if n := s.nudgeOnce(); n != 1 {
		t.Fatalf("the older of two Xteinks: %d", n)
	}
	st.SaveDeviceInfo(id, "Her KOReader", "1.83.0")
	st.SaveDeviceInfo(id, "Her other KOReader", selfUpdating)
	if n := s.nudgeOnce(); n != 1 {
		t.Fatalf("only the plugin that can't update itself: %d", n)
	}
	for _, c := range [][3]string{{"xteink", "1.0.0", "then tap the button to install it"}, {"plugin", "1.83.0", "After that it updates itself"}, {"plugin", selfUpdating, "It installs by itself"}} {
		if _, body := nudgeText(c[0], c[1], "2.0.0"); !strings.Contains(body, c[2]) {
			t.Fatalf("the way to update: %s", body)
		}
	}
}
