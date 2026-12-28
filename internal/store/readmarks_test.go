package store_test

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Every page asks one place whether a book is read and when it was finished: the last day it was really read, whoever noticed
// it later, and whichever way it was marked.
func TestReadMarksAgree(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	st.SaveDeviceInfo(u.ID, "Xteink", "xteink 1.1.1")
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	now := time.Now()
	day := func(ago int) string { return now.AddDate(0, 0, -ago).Format("2006-01-02") }
	at := func(ago int) int64 {
		d := now.AddDate(0, 0, -ago)
		return time.Date(d.Year(), d.Month(), d.Day(), 21, 0, 0, 0, time.Local).Unix() // an evening, which is another day in some time zones
	}
	n := 0.0
	add := func(title string) int64 {
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_ = st.AddCopy(cat, id, "/c/"+title+".epub", "epub", title)
		n++
		_, _ = st.DB.Exec(`UPDATE books SET series = 'Tidewater', series_index = ? WHERE id = ?`, n, id)
		return id
	}
	var log []store.ReadingSession
	read := func(id int64, ago int, to float64) {
		log = append(log, store.ReadingSession{SID: st.FinishedOn(u.ID, 0) + time.Unix(at(ago), 0).String() + string(rune('a'+len(log))), BookID: &id, Title: "x", StartedAt: at(ago) - 1800, EndedAt: at(ago), Seconds: 1700, FromPct: to - 0.1, ToPct: to})
		if err := st.ReplaceKOReaderSessions(u.ID, log); err != nil {
			t.Fatal(err)
		}
	}
	shelf := func(id int64, status string, ago int) {
		_ = st.Enqueue(u.ID, id)
		_, _ = st.DB.Exec(`UPDATE queue_items SET status = ?, updated_at = datetime(?, 'unixepoch') WHERE book_id = ?`, status, at(ago), id)
	}
	hardcover := func(id int64, ago int) {
		_, _ = st.DB.Exec(`INSERT INTO hardcover_books (user_id, title, book_id, status, finished_at, updated_at) VALUES (?, ?, ?, 3, ?, ?)`, u.ID, "h"+day(ago), id, day(ago), at(ago))
	}
	flag := func(title string, seconds int64) {
		t.Helper()
		if _, err := st.SaveDeviceBooks(u.ID, "Xteink", []store.DeviceBook{{Filename: title + ".epub", Title: title, Author: "Mara Ellison", Percent: 1, Finished: true,
			FinishedOn: day(3), OpenedOn: day(3), Seconds: seconds}}); err != nil {
			t.Fatal(err)
		}
	}
	want := func(id int64, what, day string) {
		t.Helper()
		if got, ok := st.BooksRead(u.ID)[id]; !ok || got != day || st.FinishedOn(u.ID, id) != day || !st.HasRead(u.ID, id) {
			t.Errorf("%s: read %v on %q, not on %q", what, ok, got, day)
		}
	}
	unread := func(id int64, what string) {
		t.Helper()
		if got, ok := st.BooksRead(u.ID)[id]; ok || st.HasRead(u.ID, id) {
			t.Errorf("%s: read on %q", what, got)
		}
	}

	noticed := add("Noticed Late")
	read(noticed, 90, 1)
	read(noticed, 0, 0.02) // looked into again
	shelf(noticed, "finished", 3)
	hardcover(noticed, 40)
	want(noticed, "a sync noticed it later than the reader", day(90))

	novella := add("The Glass Harbor")
	read(novella, 80, 0.76)
	unread(novella, "stopped at 76 percent")
	st.SaveStoryEnd(store.StoryEndToFind{BookID: novella}, 0.79)
	want(novella, "the story ends at 79 percent", day(80))

	unknown := add("The Sand Clock")
	read(unknown, 70, 0.59)
	shelf(unknown, "finished", 3)
	want(unknown, "finished by hand where nobody knows that a sample follows", day(70))

	paper := add("On Paper")
	hardcover(paper, 60)
	want(paper, "only Hardcover knows it", day(60))
	nights := add("Only The Nightstand")
	shelf(nights, "finished", 5)
	want(nights, "only the Nightstand knows it", day(5))

	guard := add("The Watchman")
	shelf(guard, "queued", 50)
	flag("The Watchman", 0)
	unread(guard, "marked finished on an Xteink where nobody read it")
	flag("The Watchman", 900)
	want(guard, "marked finished with fifteen minutes of reading", day(3))

	earlier := add("The Old Mill")
	read(earlier, 65, 0.7)
	flag("The Old Mill", 0)
	want(earlier, "marked on the Xteink, read on the Kindle long before", day(65))

	// the person's own word beats all of it, until they read the book again
	if err := st.SetFinishedOn(u.ID, noticed, day(100)); err != nil {
		t.Fatal(err)
	}
	want(noticed, "a day by hand", day(100))
	if err := st.SetFinishedOn(u.ID, novella, ""); err != nil {
		t.Fatal(err)
	}
	_ = st.SetFinishedOn(u.ID, nights, "")
	_ = st.SetFinishedOn(u.ID, paper, "")
	for id, what := range map[int64]string{novella: "a reader", nights: "the Nightstand", paper: "Hardcover"} {
		unread(id, "they say they haven't, "+what+" says otherwise")
	}
	if q, _ := st.ListQueue(u.ID, false); len(q) != 1 || q[0].BookID != nights || q[0].Status != "queued" {
		t.Errorf("back on the Nightstand: %+v", q)
	}
	_, _ = st.DB.Exec(`UPDATE not_read SET at = ?`, at(20))
	read(novella, 10, 0.77)
	want(novella, "read after saying so", day(10))

	// every page says the same
	series, _ := st.SeriesBooks("Tidewater", u)
	status := map[int64]string{}
	for _, b := range series {
		status[b.ID] = b.MyStatus
	}
	list, _, err := st.ListBooks(store.BookFilter{Read: "1", Limit: 50}, u)
	if err != nil {
		t.Fatal(err)
	}
	filter := map[int64]bool{}
	for _, b := range list {
		filter[b.ID] = true
	}
	pool, err := st.SuggestPool(u, 0)
	if err != nil {
		t.Fatal(err)
	}
	offered := map[int64]bool{}
	for _, b := range pool {
		offered[b.ID] = true
	}
	between := map[int64]bool{}
	for _, id := range st.FinishedBetween(u.ID, day(200), day(0)) {
		between[id] = true
	}
	for id := range status {
		yes := st.HasRead(u.ID, id)
		if (status[id] == "finished") != yes || filter[id] != yes || between[id] != yes || yes && offered[id] {
			t.Errorf("book %d: read %v, series %q, list %v, challenge %v, suggested %v", id, yes, status[id], filter[id], between[id], offered[id])
		}
	}
	if sum, _ := st.SeriesList(u); len(sum) != 1 || sum[0].Read != 5 || sum[0].Books != 7 {
		t.Errorf("the series: %+v", sum)
	}
	if signals, err := st.SuggestSignals(u.ID); err != nil || len(signals) != 7-1 {
		t.Errorf("what suggestions learn from: %d, %v", len(signals), err)
	}
}

// The marks of the first Xteink apps: a book read before takes the day it was read, one nobody read is not read, and a day
// someone gave for a paper book stays.
func TestRepairXteinkFinishes(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	st.SaveDeviceInfo(u.ID, "Xteink", "xteink 1.1.1")
	june := time.Date(2026, 6, 24, 21, 0, 0, 0, time.Local).Unix()
	add := func(title string) int64 {
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_, _ = st.DB.Exec(`INSERT INTO imported_reads (user_id, book_id, finished) VALUES (?, ?, '2026-12-25')`, u.ID, id)
		_ = st.Enqueue(u.ID, id)
		_, _ = st.DB.Exec(`UPDATE queue_items SET status = 'finished', updated_at = '2026-12-26 01:24:00' WHERE book_id = ?`, id)
		return id
	}
	before, never, paper := add("The Glass Harbor"), add("The Watchman"), add("On Paper")
	_ = st.ReplaceKOReaderSessions(u.ID, []store.ReadingSession{
		{SID: "a", BookID: &before, StartedAt: june - 1800, EndedAt: june, Seconds: 1700, ToPct: 0.76},
		{SID: "b", StartedAt: time.Date(2026, 12, 27, 20, 0, 0, 0, time.Local).Unix(), EndedAt: time.Date(2026, 12, 27, 21, 0, 0, 0, time.Local).Unix(), Seconds: 3000, Title: "Another"},
	})
	if _, err := st.SaveDeviceBooks(u.ID, "Xteink", []store.DeviceBook{{Filename: "w.epub", Title: "The Watchman", Author: "Mara Ellison", OpenedOn: "2026-12-25"}}); err != nil {
		t.Fatal(err)
	}
	st.RepairXteinkFinishes()
	if day := st.FinishedOn(u.ID, before); day != "2026-06-24" {
		t.Errorf("read in June, marked in December: %q", day)
	}
	if st.HasRead(u.ID, never) {
		t.Errorf("never read: %q", st.FinishedOn(u.ID, never))
	}
	if day := st.FinishedOn(u.ID, paper); day != "2026-12-25" {
		t.Errorf("a book the readers know nothing about: %q", day)
	}
	_ = st.SetFinishedOn(u.ID, never, "2026-12-28")
	st.RepairXteinkFinishes()
	if day := st.FinishedOn(u.ID, never); day != "2026-12-28" {
		t.Errorf("the repair runs once: %q", day)
	}
}
