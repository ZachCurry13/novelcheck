package calibre_test

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/calibre"
	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A new version reads Calibre when it starts, as it may keep more of it than the one before. After that the schedule counts.
func TestDueAfterAnUpdate(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	s := &calibre.Syncer{Store: st, Dir: t.TempDir()}
	now := time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)
	_ = st.SetSetting(store.KeyCalibreLastSync, now.Add(-time.Hour).Format(time.RFC3339))
	for _, c := range []struct {
		hours, since string
		due          bool
	}{
		{"6", "", false},
		{"6", "2.0.1|2026-05-04 10:00:00", false},
		{"6", "2.0.2|2026-05-04 11:30:00", true},
		{"0", "2.0.2|2026-05-04 11:30:00", false}, // only by hand
		{"1", "2.0.1|2026-05-04 10:00:00", true},
	} {
		_ = st.SetSetting(store.KeyCalibrePollHours, c.hours)
		_ = st.SetSetting(store.KeyVersionSince, c.since)
		if got := s.Due(now); got != c.due {
			t.Errorf("every %s hours, running since %q: %v", c.hours, c.since, got)
		}
	}
}
