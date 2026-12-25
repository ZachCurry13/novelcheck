package store_test

import "testing"

// The Kindle or Xteink app's log after a sync that went fine replaces the last such log; one with trouble in it is kept.
func TestCleanSyncLogsReplaceEachOther(t *testing.T) {
	st := newStore(t)
	u, err := st.CreateUser("tester", "hash", "admin")
	if err != nil {
		t.Fatal(err)
	}
	for i, app := range []string{"KINDLE", "XTEINK"} {
		ok := app + " APP LOG (after a sync)\n\n2026-11-25 sync: Reported 83 books."
		bad := app + " APP LOG (after a sync)\n\n2026-11-25 sync: Couldn't read the library."
		for _, body := range []string{ok, ok, bad, ok} {
			if err := st.SaveDeviceLog(u, app, "app 1.19.0", body); err != nil {
				t.Fatal(err)
			}
		}
		if logs, _ := st.DeviceLogs(); len(logs) != 2*(i+1) { // of each app: the last clean one, and the one with trouble
			t.Fatalf("logs kept after %s: %d", app, len(logs))
		}
	}
}
