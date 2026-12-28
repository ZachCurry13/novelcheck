package api_test

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Reading stats count a book read on several readers once, with the time from each: KOReader's hours, sittings in
// NovelCheck's reader, and an Xteink's sittings and days. A finish keeps its day when the book is read again.
func TestReadingStatsFromEveryReader(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("POST", "/api/admin/users", map[string]string{"username": "mom", "password": "editorpass1", "role": "editor"}, true)
	mom := login(t, srv, "mom", "editorpass1")
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	add := func(title string) *int64 {
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_ = st.AddCopy(cat, id, "/c/"+title+".epub", "epub", title)
		return &id
	}
	harbor, field, winter, mill := add("The Quiet Harbor"), add("Golden Field"), add("A Winter Map"), add("The Old Mill")
	noon := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -5).Unix() + 12*3600
	hour, day := int64(3600), int64(86400)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := st.SaveKOReaderBooks(1, []store.KOReaderBook{
		{Title: "The Quiet Harbor", Authors: "Mara Ellison", MD5: "m1", Pages: 300, Percent: 0.3, ReadSeconds: 600, LastOpen: noon - 9*day},
		{Title: "The Old Mill", Authors: "Mara Ellison", MD5: "m2", Pages: 200, Percent: 0.99, ReadSeconds: 900, LastOpen: noon - 40*day},
	})
	must(err)
	must(st.SaveReadingHours(1, []store.ReadingHour{
		{Title: "The Quiet Harbor", Authors: "Mara Ellison", MD5: "m1", Hour: noon - 9*day, Seconds: 600, Pages: 20},
		{Title: "The Old Mill", Authors: "Mara Ellison", MD5: "m2", Hour: noon - 40*day, Seconds: 900, Pages: 30},
	}))
	must(st.SaveReaderSitting(1, store.ReadingSession{SID: "r1:a", BookID: harbor, Title: "The Quiet Harbor", StartedAt: noon, EndedAt: noon + 1500, Seconds: 1500, FromPct: 0.3, ToPct: 0.98},
		time.Unix(noon, 0).UTC().Format("2006-01-02")))
	must(st.SaveAppSession(1, store.ReadingSession{SID: "s1", BookID: field, Title: "Golden Field", StartedAt: noon + hour/2, EndedAt: noon + 2*hour, Seconds: 5400, Pages: 91, ToPct: 0.4}))
	must(st.SaveAppSession(1, store.ReadingSession{SID: "s2", BookID: mill, Title: "The Old Mill", StartedAt: noon + 3*hour, EndedAt: noon + 3*hour + 60, Seconds: 60, Pages: 2, ToPct: 0.05}))
	last := time.Unix(noon, 0).UTC().Format("2006-01-02")
	must(st.SaveReaderDay(1, store.ReaderDay{BookID: *winter, Title: "A Winter Map", Authors: "Mara Ellison", Day: last, Seconds: 700}))
	must(st.SaveReaderDay(1, store.ReaderDay{Title: "Someone's Diary", Day: last, Seconds: 300})) // a file of one's own
	st.FinishOnDevice(1, *winter, last)

	_, out := admin.do("GET", "/api/me/reading-stats", nil, false)
	books := map[string]map[string]any{}
	names := []string{}
	for _, b := range out["books"].([]any) {
		m := b.(map[string]any)
		books[m["title"].(string)] = m
		names = append(names, m["title"].(string))
	}
	if len(names) != 5 {
		t.Fatalf("each book once: %v", names)
	}
	rows := map[string][][]any{}
	for _, h := range out["hours"].([]any) {
		r := h.([]any)
		title := names[int(r[1].(float64))]
		rows[title] = append(rows[title], r)
	}
	same := func(what string, got []any, want ...float64) {
		t.Helper()
		ok := len(got) == len(want)
		for i := range want {
			ok = ok && got[i] == want[i]
		}
		if !ok {
			t.Fatalf("%s: %v, not %v", what, got, want)
		}
	}
	place := func(title string) float64 {
		for i, n := range names {
			if n == title {
				return float64(i)
			}
		}
		return -1
	}
	at := float64(noon)
	// read on the Kindle, finished on the Xteink
	if b := books["The Quiet Harbor"]; b["percent"] != 1.0 || b["done_at"] != at+1500 || b["read_seconds"] != 2100.0 || b["pages"] != 300.0 || len(rows["The Quiet Harbor"]) != 2 {
		t.Fatalf("two readers, one book: %v %v", b, rows["The Quiet Harbor"])
	}
	same("a sitting without pages", rows["The Quiet Harbor"][1], at, place("The Quiet Harbor"), 1500, 0, 1)
	// 90 minutes over three hours, no minute and no page lost
	if b := books["Golden Field"]; b["percent"] != 0.4 || b["done_at"] != nil || b["done_on"] != nil || len(rows["Golden Field"]) != 2 {
		t.Fatalf("NovelCheck's reader: %v %v", b, rows["Golden Field"])
	}
	same("its first half hour", rows["Golden Field"][0], at, place("Golden Field"), 1800, 30)
	same("the hour after", rows["Golden Field"][1], at+3600, place("Golden Field"), 3600, 61)
	// a day without a clock time, finished that day
	if b := books["A Winter Map"]; b["percent"] != 1.0 || b["done_on"] != last || len(rows["A Winter Map"]) != 1 {
		t.Fatalf("a day's total: %v %v", b, rows["A Winter Map"])
	}
	same("the day", rows["A Winter Map"][0], at, place("A Winter Map"), 700, 0, 3)
	// finished on the Kindle long ago, opened again yesterday
	if b := books["The Old Mill"]; b["percent"] != 1.0 || b["done_at"] != at-40*86400 {
		t.Fatalf("read again: %v", b)
	}

	// someone else sees the library's books, not a file of one's own
	admin.do("PUT", "/api/me/sharing", map[string]bool{"profile": true, "current": true}, true)
	_, out = mom.do("GET", "/api/readers/1/stats", nil, false)
	if n := len(out["books"].([]any)); n != 4 || len(out["hours"].([]any)) != 7 {
		t.Fatalf("for someone else: %d books, %v", n, out["hours"])
	}
	since := itoa(noon - day) // the midnight before, as good as
	_, out = mom.do("GET", "/api/readers?week="+since+"&month="+since+"&year="+since, nil, false)
	for _, x := range out["readers"].([]any) {
		r := x.(map[string]any)
		if now, _ := r["now"].(map[string]any); r["username"] == "admin" && (r["month_sec"] != 7960.0 || r["finished_year"] != 2.0 || now["title"] != "The Old Mill" || now["percent"] != 0.05) {
			t.Fatalf("the family page: %v", r)
		}
	}
}

// An Xteink counts no pages. How far its place moved says how many there were: in the reading log and in the stats, as "about".
func TestXteinkPages(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	id, _ := st.UpsertBook("The Quiet Harbor", "Mara Ellison", "", "")
	_, _ = st.DB.Exec(`UPDATE books SET hc_pages = 400 WHERE id = ?`, id)
	day := time.Now().AddDate(0, 0, -3)
	noon := time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, time.Local).Unix()
	st.SaveDeviceInfo(1, "Sam's Xteink", "xteink 1.2.0")
	st.AddReadingMark(1, store.ReadingMark{BookID: id, Device: "KindlePaperWhite5", Pct: 0.1, At: noon - 90000})
	st.AddReadingMark(1, store.ReadingMark{BookID: id, Device: "GanCao", Pct: 0.12, At: noon + 100})
	st.AddReadingMark(1, store.ReadingMark{BookID: id, Device: "Sam's Xteink", Pct: 0.15, At: noon + 900})
	if err := st.SaveReaderDay(1, store.ReaderDay{BookID: id, Title: "The Quiet Harbor", Device: "Sam's Xteink", Day: day.Format("2006-01-02"), Seconds: 1200}); err != nil {
		t.Fatal(err)
	}
	_, out := admin.do("GET", "/api/me/reading-log?from="+itoa(noon-43200)+"&to="+itoa(noon+43200), nil, false)
	list := out["sessions"].([]any)
	if one := list[0].(map[string]any); len(list) != 1 || one["pages"] != 20.0 || one["about"] != true || one["seconds"] != 1200.0 {
		t.Fatalf("the log: %v", list)
	}
	_, out = admin.do("GET", "/api/me/reading-stats", nil, false)
	if row := out["hours"].([]any)[0].([]any); row[2] != 1200.0 || row[3] != 20.0 || row[4] != 2.0 {
		t.Fatalf("the stats: %v", row)
	}
}
