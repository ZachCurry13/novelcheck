package store_test

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// A day's reading arrives from the app and from the reader's own sync, and timed sittings are part of the same day: every
// minute counts once.
func TestReaderDaysCountOnce(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	uid := u.ID
	id, _ := st.UpsertBook("The Quiet Harbor", "Mara Ellison", "", "")
	total := func() (n int64) {
		for _, s := range st.ReadingByDay(uid, time.Now().AddDate(-1, 0, 0), time.Local) {
			n += s
		}
		return n
	}
	today := time.Now().Format("2006-01-02")
	day := store.ReaderDay{Title: "The Quiet Harbor", Authors: "Mara Ellison", Device: "Xteink", Day: today, Seconds: 1200}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(st.SaveReaderDay(uid, day)) // before the book was known: by its title
	day.BookID = id
	must(st.SaveReaderDay(uid, day)) // the same reading, now matched
	if total() != 1200 {
		t.Fatalf("matched later: %d", total())
	}
	day.Seconds = 900
	must(st.SaveReaderDay(uid, day)) // an older copy arriving late
	if total() != 1200 {
		t.Fatalf("a smaller value came later: %d", total())
	}
	start := time.Now().Add(-time.Hour).Unix()
	sit := store.ReadingSession{SID: "r1:s1", BookID: &id, Title: "The Quiet Harbor", StartedAt: start, EndedAt: start + 500, Seconds: 500, FromPct: 0.1, ToPct: 0.12}
	must(st.SaveReaderSitting(uid, sit, today))
	sit.EndedAt, sit.Seconds = start+800, 800 // it went on
	must(st.SaveReaderSitting(uid, sit, today))
	if total() != 1200 {
		t.Fatalf("a sitting is part of the day: %d", total())
	}
	list, err := st.ReadingSessions(uid, time.Now().AddDate(0, 0, -2).Unix(), time.Now().AddDate(0, 0, 2).Unix())
	must(err)
	if len(list) != 2 {
		t.Fatalf("a sitting and the rest of the day: %+v", list)
	}
	for _, r := range list {
		if want := int64(800); r.WholeDay {
			if want = 400; r.Seconds != want {
				t.Fatalf("the rest of the day: %d", r.Seconds)
			}
		} else if r.Seconds != want {
			t.Fatalf("the sitting: %d", r.Seconds)
		}
	}
	if st.SaveReaderDay(uid, store.ReaderDay{Title: "X", Day: "yesterday", Seconds: 60}) == nil {
		t.Fatal("a day without a date was kept")
	}
}

func TestReaderItemsMergeAndPage(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	uid := u.ID
	save := func(kind string, items ...store.ReaderItem) {
		t.Helper()
		if err := st.SaveReaderItems(uid, kind, "doc", items); err != nil {
			t.Fatal(err)
		}
	}
	c := store.ReaderClippings
	save(c, store.ReaderItem{ID: "a", Body: `{"text":"one","note":"mine"}`}, store.ReaderItem{ID: "b", Body: `{"text":"two"}`})
	save(c, store.ReaderItem{ID: "a", Body: `{"text":"one, longer"}`}) // no note sent: the stored one stays
	list, more, err := st.ReaderItems(uid, c, "doc", 0, false, 1)
	if err != nil || !more || len(list) != 1 || list[0].ID != "b" {
		t.Fatalf("oldest change first, one at a time: %+v %v %v", list, more, err)
	}
	list, more, _ = st.ReaderItems(uid, c, "doc", list[0].Revision, false, 1)
	if more || len(list) != 1 || list[0].Body != `{"note":"mine","text":"one, longer"}` {
		t.Fatalf("merged: %+v", list)
	}
	save(c, store.ReaderItem{ID: "a", Deleted: true, Body: `{}`})
	save(c, store.ReaderItem{ID: "a", Body: `{"text":"one"}`}) // a late copy doesn't bring it back
	save(store.ReaderBookmarks, store.ReaderItem{ID: "a", Deleted: true, Body: `{}`})
	save(store.ReaderBookmarks, store.ReaderItem{ID: "a", Body: `{"xpath":"/body"}`}) // a bookmark set again does
	list, _, _ = st.ReaderItems(uid, c, "doc", 0, false, 50)
	marks, _, _ := st.ReaderItems(uid, store.ReaderBookmarks, "doc", 0, false, 50)
	if len(list) != 2 || !list[1].Deleted || len(marks) != 1 || marks[0].Deleted {
		t.Fatalf("deleted highlight %+v, bookmark set again %+v", list, marks)
	}
}

// An Xteink says how far a book is and on which day it was read, not when. Its place counts from when it moved, so that the
// newest of two readers wins, and a book that moves is being read.
func TestXteinkPlaceGetsATime(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	id, _ := st.UpsertBook("The Quiet Harbor", "Mara Ellison", "", "")
	st.SaveDeviceInfo(u.ID, "Xteink", "xteink 1.0.0")
	day := time.Now().AddDate(0, 0, -3)
	// the app was there before NovelCheck knew the day a book was read
	_, _ = st.SaveDeviceBooks(u.ID, "Xteink", []store.DeviceBook{{Filename: "harbor.epub", Title: "The Quiet Harbor", Author: "Mara Ellison", Percent: 0.4}})
	report := func(percent float64) store.Progress {
		t.Helper()
		if _, err := st.SaveDeviceBooks(u.ID, "Xteink", []store.DeviceBook{{Filename: "harbor.epub", Title: "The Quiet Harbor", Author: "Mara Ellison",
			Percent: percent, OpenedOn: day.Format("2006-01-02")}}); err != nil {
			t.Fatal(err)
		}
		return st.ReadingProgress(u.ID)[id]
	}
	first := report(0.4)
	if at := time.Unix(first.At, 0); first.Percent != 0.4 || first.Device != "Xteink" || at.Format("2006-01-02 15:04") != day.Format("2006-01-02")+" 23:59" {
		t.Fatalf("a book without a time was read on its day: %+v %s", first, at)
	}
	if again := report(0.4); again != first {
		t.Fatalf("nothing moved: %+v, then %+v", first, again)
	}
	if q, _ := st.ListQueue(u.ID, false); len(q) != 0 {
		t.Fatalf("an old place is not reading: %+v", q)
	}
	if now := report(0.5); now.Percent != 0.5 || time.Now().Unix()-now.At > 5 {
		t.Fatalf("it moved now: %+v", now)
	}
	if q, _ := st.ListQueue(u.ID, false); len(q) != 1 || q[0].Status != "reading" {
		t.Fatalf("a book that moves is being read: %+v", q)
	}
}
