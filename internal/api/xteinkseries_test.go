package api_test

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
	xteinkapp "github.com/zachcurry13/novelcheck/xteink-app"
)

// On the reader: a series with its novellas in the order to read it, and the next book when a novella is over, although a sample
// follows its end.
func TestXteinkSeries(t *testing.T) {
	x := newXteink(t)
	u, _ := x.st.UserByName("admin")
	for _, b := range []struct {
		title, series, day string
		n                  float64
	}{{"The Far Shore", "Tidewater", "2014-03-04", 3}, {"The Glass Harbor", "Tidewater", "2010-08-03", 1}, {"The Iron Quay", "Tidewater", "2011-08-23", 2},
		{"Salt Letters", "Tidewater: The Lost Logs", "2011-07-26", 1}, {"The Lost Logs: Low Water", "Tidewater: The Lost Logs", "2012-02-28", 3}} {
		x.book(b.title, "Mara Ellison", b.series, b.n, "epub", 3<<10, 1)
		_, _ = x.st.DB.Exec(`UPDATE books SET published = ? WHERE id = ?`, b.day, x.ids[b.title])
	}
	// Two more that Hardcover knows of: the library doesn't have the one, and the other isn't out yet.
	for series, b := range map[string]store.SeriesFill{"Tidewater: The Lost Logs": {Position: 4, Title: "The Slack Tide", Released: "2013-05-07"},
		"Tidewater": {Position: 4, Title: "High Water", Released: "2099-05-05"}} {
		if n, err := x.st.AddSeriesBooks(series, "Mara Ellison", []store.SeriesFill{b}); n != 1 || err != nil {
			t.Fatal(n, err)
		}
		x.st.ReleasedInSeries(series, []store.SeriesFill{b})
	}
	_ = x.st.SetFinishedOn(u.ID, x.ids["The Glass Harbor"], "2026-10-01")
	x.st.SaveStoryEnd(store.StoryEndToFind{BookID: x.ids["Salt Letters"]}, 0.85)
	code, _ := x.st.KosyncCode(u.ID, false)
	x.source(xteinkapp.NewSignIn(x.srv.URL, "admin", code, "Sam's Xteink"))
	x.run("series.lua")
	if s := x.st.RatingOf(u.ID, x.ids["Salt Letters"]); s != 5 || !x.st.HasRead(u.ID, x.ids["Salt Letters"]) {
		t.Errorf("the novella: %v stars, read %v", s, x.st.HasRead(u.ID, x.ids["Salt Letters"]))
	}
}
