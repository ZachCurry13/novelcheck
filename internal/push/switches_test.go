package push

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A kind a person switched off is not sent to them; everything else, and the same notice to others, still is.
func TestSwitchedOffNoticesAreNotSent(t *testing.T) {
	dir := t.TempDir()
	d, err := db.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	st := store.New(d)
	if err := auth.Bootstrap(st, "admin", "adminpass1"); err != nil {
		t.Fatal(err)
	}
	svc := New(st)
	st.OnNotify = svc.FromNotice
	ph := newPhone(t)
	_ = st.SavePushSub(ph.sub(1, "all"))

	if sw := st.NoticeSwitches(1); !sw["new_books"] || !sw["problems"] || len(sw) != len(store.NoticeKinds) {
		t.Fatalf("everything starts on: %v", sw)
	}
	if err := st.SetNoticeSwitches(1, map[string]bool{"new_books": false, "events": false, "nonsense": false}); err != nil {
		t.Fatal(err)
	}
	if sw := st.NoticeSwitches(1); sw["new_books"] || sw["events"] || !sw["reading"] || !sw["problems"] {
		t.Fatalf("switches: %v", sw)
	}

	svc.ToUser(1, Message{Title: "new", Tag: "new-books", Kind: "new_books"}) // off
	st.NotifyRoutine("batch-done", "Rating finished", "#/usage")              // everyday event: off
	svc.ToUser(1, Message{Title: "mine", Tag: "reading", Kind: "reading"})    // on
	st.Notify("error", "calibre-sync", "Calibre sync failed", "#/admin")      // problem: on
	svc.ToUser(1, Message{Title: "plain", Tag: "plain"})                      // no kind: always sent
	got := ph.wait(t, 3)
	time.Sleep(300 * time.Millisecond)
	got = ph.wait(t, 3)
	tags := map[string]bool{}
	for _, m := range got {
		tags[m.Tag] = true
	}
	if len(got) != 3 || !tags["reading"] || !tags["calibre-sync"] || !tags["plain"] {
		t.Fatalf("got %+v", got)
	}

	// Turning one back on works.
	_ = st.SetNoticeSwitches(1, map[string]bool{"new_books": true})
	if st.NoticeOff(1, "new_books") {
		t.Fatal("new_books should be on again")
	}

	// Devices set to "Only problems" before the switches existed become "everyday events" off, once.
	_ = st.SavePushSub(ph.sub(1, "problems"))
	_ = st.SetNoticeSwitches(1, map[string]bool{"events": true})
	d.Close()
	d, err = db.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st = store.New(d)
	if !st.NoticeOff(1, "events") {
		t.Fatal("old problems-only device should mute everyday events")
	}
	if subs, _ := st.UserPushSubs(1); len(subs) != 1 || subs[0].Scope != "all" {
		t.Fatalf("scope should be reset: %+v", subs)
	}
	_ = st.SetNoticeSwitches(1, map[string]bool{"events": true})
	d.Close()
	d, _ = db.Open(dir)
	defer d.Close()
	if store.New(d).NoticeOff(1, "events") {
		t.Fatal("the conversion must run only once")
	}
}
