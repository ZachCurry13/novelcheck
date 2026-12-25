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
	day.Title, day.Own = "The Quiet Harbor: A Novel", "The Quiet Harbor"
	day.BookID = id
	must(st.SaveReaderDay(uid, day)) // the same reading, now matched to a book of a longer name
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

// The week's summary adds up every reader, and a day read on an Xteink belongs to that day wherever the summary is made.
func TestReadingBetweenCountsEveryReader(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	id, _ := st.UpsertBook("The Quiet Harbor", "Mara Ellison", "", "")
	if len(st.SummaryUsers()) != 0 {
		t.Fatal("nobody has read yet")
	}
	for _, zone := range []int{-10, 0, 13} {
		loc := time.FixedZone("there", zone*3600)
		from := time.Date(2026, 11, 2, 0, 0, 0, 0, loc) // a Monday
		to := from.AddDate(0, 0, 7)
		for _, day := range []string{"2026-11-01", "2026-11-02", "2026-11-08", "2026-11-09"} { // the Sunday before, the week's first and last day, the Monday after
			if err := st.SaveReaderDay(u.ID, store.ReaderDay{BookID: id, Title: "The Quiet Harbor", Day: day, Seconds: 600}); err != nil {
				t.Fatal(err)
			}
		}
		_ = st.SaveAppSession(u.ID, store.ReadingSession{SID: "s1", BookID: &id, Title: "The Quiet Harbor", StartedAt: from.Unix() + 60, EndedAt: from.Unix() + 360, Seconds: 300, Pages: 9})
		_ = st.SaveReadingHours(u.ID, []store.ReadingHour{{Title: "The Quiet Harbor", Hour: from.AddDate(0, 0, 3).Unix(), Seconds: 900, Pages: 20}})
		if secs, pages, days := st.ReadingBetween(u.ID, from, to, loc); secs != 2400 || pages != 29 || days != 3 {
			t.Errorf("at UTC%+d: %d s, %d pages, %d days", zone, secs, pages, days)
		}
		_, _ = st.DB.Exec(`DELETE FROM reading_sessions; DELETE FROM reading_hours; DELETE FROM reader_days`)
	}
	_ = st.SaveReaderDay(u.ID, store.ReaderDay{BookID: id, Title: "The Quiet Harbor", Day: "2026-11-02", Seconds: 600})
	if got := st.SummaryUsers(); len(got) != 1 || got[0] != u.ID {
		t.Fatalf("someone who reads only on an Xteink: %v", got)
	}
}

// A book finished on an Xteink keeps its day, also when the reader no longer has it; a day given by hand stays.
func TestFinishDayFromAnXteink(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	harbor, _ := st.UpsertBook("The Quiet Harbor", "Mara Ellison", "", "")
	field, _ := st.UpsertBook("Golden Field", "Mara Ellison", "", "")
	st.SaveDeviceInfo(u.ID, "Xteink", "xteink 1.0.0")
	_ = st.SetFinishedOn(u.ID, field, "2025-03-04")
	report := func(books ...store.DeviceBook) {
		t.Helper()
		if _, err := st.SaveDeviceBooks(u.ID, "Xteink", books); err != nil {
			t.Fatal(err)
		}
	}
	book := func(title string, percent float64, day string) store.DeviceBook {
		return store.DeviceBook{Filename: title + ".epub", Title: title, Author: "Mara Ellison", Percent: percent, OpenedOn: day}
	}
	report(book("The Quiet Harbor", 0.9, "2026-11-01"), book("Golden Field", 0.9, "2026-11-01"))
	if day := st.FinishedOn(u.ID, harbor); day != "" {
		t.Fatalf("not finished yet: %q", day)
	}
	report(book("The Quiet Harbor", 0.98, "2026-11-03"), book("Golden Field", 1, "2026-11-03"))
	report(book("The Quiet Harbor", 0.98, "2026-11-20")) // looked into again later
	report()
	if day := st.FinishedOn(u.ID, harbor); day != "2026-11-03" {
		t.Fatalf("the day it was finished: %q", day)
	}
	if day := st.FinishedOn(u.ID, field); day != "2025-03-04" {
		t.Fatalf("a day given by hand: %q", day)
	}
}

// A book on an Xteink that was taken for the wrong one: its days are dropped (the app sends them again), its passages move.
func TestMoveReaderBook(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	was, _ := st.UpsertBook("The Lantern Keeper", "Theo Marsh", "", "")
	to, _ := st.UpsertBook("The Lantern Keeper", "Ida Brandt", "", "")
	today := time.Now().Format("2006-01-02")
	day := store.ReaderDay{BookID: was, Title: "The Lantern Keeper", Device: "Xteink", Day: today, Seconds: 1200}
	if err := st.SaveReaderDay(u.ID, day); err != nil {
		t.Fatal(err)
	}
	mine := store.Highlight{Text: "Nobody lit it that night.", TakenAt: "2026-11-02 21:00:00", Device: "Xteink"}
	_, _ = st.SaveHighlights(u.ID, was, []store.Highlight{mine, {Text: "From the Kindle.", Device: "Kindle"}})
	if err := st.MoveReaderBook(u.ID, "Xteink", was, to); err != nil {
		t.Fatal(err)
	}
	if n := st.ReadingByDay(u.ID, time.Now().AddDate(0, 0, -2), time.Local); len(n) != 0 {
		t.Errorf("reading time left with the wrong book: %v", n)
	}
	if a, b := st.Highlights(u.ID, was), st.Highlights(u.ID, to); len(a) != 1 || a[0].Device != "Kindle" || len(b) != 1 || b[0].Text != mine.Text {
		t.Errorf("the passages: %+v and %+v", a, b)
	}
}
