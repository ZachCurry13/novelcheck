package api_test

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
	xteinkapp "github.com/zachcurry13/novelcheck/xteink-app"
)

// The first screen of the Xteink app with more books being read than fit on a page: on this reader and on another one.
func TestXteinkReadingTab(t *testing.T) {
	x := newXteink(t)
	u, _ := x.st.UserByName("admin")
	for _, b := range []struct {
		title, series, day string
		n                  float64
	}{{"The Long Way Round the Outer Islands in a Very Small Boat", "Chronicles of the Outer Islands and Their Keepers", "2013-05-01", 12.5}, {"Low Water", "Ebb and Flow", "2012-02-28", 3},
		{"Salt Letters", "Tidewater", "2010-08-03", 1}, {"The Iron Quay", "Tidewater", "2011-08-23", 2}, {"The Far Shore", "Tidewater", "2014-03-04", 3}} {
		x.book(b.title, "Mara Ellison", b.series, b.n, "epub", 3<<10, 1)
		_, _ = x.st.DB.Exec(`UPDATE books SET published = ? WHERE id = ?`, b.day, x.ids[b.title])
		if b.title != "The Iron Quay" && b.title != "The Far Shore" {
			x.st.EnqueueAuto(u.ID, x.ids[b.title], "reading")
		}
	}
	doc := "0123456789abcdef0123456789abcdef"
	x.st.SetDocBook(doc, x.ids["Low Water"])
	if err := x.st.SaveKosync(u.ID, store.KosyncProgress{Document: doc, Percentage: 0.58, Device: "Sam's Kindle", DeviceID: "k", Timestamp: time.Now().Unix() - 3*86400}); err != nil {
		t.Fatal(err)
	}
	code, _ := x.st.KosyncCode(u.ID, false)
	x.source(xteinkapp.NewSignIn(x.srv.URL, "admin", code, "Sam's Xteink"))
	x.run("reading.lua")

	// one row for a download that the reader knows under another title, with the reader's place and the download's fingerprint
	for title, want := range map[string]struct {
		own     string
		percent float64
	}{"The Iron Quay": {"TQ2 retail", 0.15}, "The Far Shore": {"The Iron Quay", 0}} {
		var rows []store.DeviceFile
		for _, f := range x.st.DeviceFiles(u.ID, "Sam's Xteink") {
			if f.BookID == x.ids[title] {
				rows = append(rows, f)
			}
		}
		if len(rows) != 1 || rows[0].MD5 == "" || rows[0].Percent != want.percent || rows[0].Title != want.own {
			t.Errorf("%s, a download with a title of its own: %+v", title, rows)
		}
	}
	if !x.st.ReallyRead(u.ID, x.ids["The Iron Quay"], 0) {
		t.Error("its reading time went to no book")
	}
}
