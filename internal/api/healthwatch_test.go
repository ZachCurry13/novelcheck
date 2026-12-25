package api

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/version"
)

// One problem that keeps happening is one alert a day, however often it happens and whatever its numbers are, and only
// the last day's errors are counted.
func TestARepeatingErrorAlertsOnceADay(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	s := &Server{Store: store.New(d)}
	s.Cfg.DataDir = t.TempDir()
	var alerts []string
	s.Store.OnNotify = func(_, source, message, _ string) {
		if strings.HasPrefix(source, "health-repeat-") {
			alerts = append(alerts, message)
		}
	}
	n, now := 0, time.Now()
	fail := func(at time.Time) {
		n++
		if _, err := d.Exec(`INSERT INTO error_log (code, at, method, path, status, username, detail) VALUES (?, ?, 'background', 'smart library', 0, '', ?)`,
			fmt.Sprintf("BG-%04x", n), at.UTC().Format("2006-01-02 15:04:05"),
			fmt.Sprintf("smart library: book %d, part %d: main AI (m): Post: read tcp: connection timed out", 900+n, n)); err != nil {
			t.Fatal(err)
		}
	}
	for range 50 {
		fail(now.Add(-48 * time.Hour))
	}
	for range 5 {
		fail(now)
	}
	firstBad := map[string]time.Time{}
	for m := 0; m < 20*60; m += 10 { // twenty hours, looked at every ten minutes, with a new one every fifty
		if m%50 == 0 {
			fail(now)
		}
		if m == 600 {
			firstBad = map[string]time.Time{} // a restart
		}
		s.watchHealthOnce(now.Add(time.Duration(m)*time.Minute), firstBad)
	}
	if len(alerts) != 1 || !strings.HasPrefix(alerts[0], "The same error 6 times in the last day") {
		t.Fatalf("%d alerts: %v", len(alerts), alerts)
	}
	s.watchHealthOnce(now.Add(25*time.Hour), firstBad)
	if len(alerts) != 2 {
		t.Fatalf("still going on the next day: %d alerts, want 2", len(alerts))
	}
	for _, it := range s.healthItems() {
		if strings.HasPrefix(it.ID, "repeat-") && !strings.Contains(it.Fix, "router") {
			t.Fatalf("a cut connection to the AI doesn't say what can cause it: %q", it.Fix)
		}
	}

	// an update may have fixed it: what happened before it no longer counts, until it happens again
	repeats := func() (n int) {
		for _, it := range s.healthItems() {
			if strings.HasPrefix(it.ID, "repeat-") || it.ID == "errors" {
				n++
			}
		}
		return n
	}
	was := version.Version
	defer func() { version.Version = was }()
	if s.noteVersion(now.Add(-time.Hour)); repeats() == 0 {
		t.Fatal("errors since the running version started count")
	}
	version.Version = "9.9.9"
	if s.noteVersion(now.Add(time.Second)); repeats() != 0 {
		t.Fatal("errors from before the update still count")
	}
	s.noteVersion(now.Add(time.Hour)) // a restart of the same version changes nothing
	for range 6 {
		fail(now.Add(2 * time.Second))
	}
	if repeats() == 0 {
		t.Fatal("the update didn't fix it, and nobody is told")
	}
}
