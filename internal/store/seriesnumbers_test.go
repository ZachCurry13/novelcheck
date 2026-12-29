package store_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// In the list of a series a novel has its own number, what stands between two novels counts on from the first of them, and a
// sequel series goes on after the last novel. A series nothing belongs to keeps the halves it has.
func TestSeriesNumbers(t *testing.T) {
	type book struct {
		series string
		n      float64
		day    string
	}
	const main, logs, reborn = "Tidewater", "Tidewater: The Lost Logs", "Tidewater Reborn"
	for name, c := range map[string]struct {
		books []book
		want  string
	}{
		"alone": {[]book{{main, 0.5, ""}, {main, 1, ""}, {main, 1.5, ""}, {main, 2, ""}, {main, 3.1, ""}, {main, 3.5, ""}, {main, 5, ""}, {main, 0, ""}},
			"0.5, 1, 1.5, 2, 3.1, 3.5, [4 Book 4], 5, –"},
		"with others": {[]book{{main, 0.5, "2009-01-05"}, {main, 1, "2010-08-03"}, {logs, 1, "2011-07-26"}, {main, 1.5, "2011-08-01"}, {main, 2, "2011-08-23"},
			{logs, 3, "2012-07-24"}, {main, 4, "2013-08-27"}, {logs, 4, "2013-12-01"}, {reborn, 1, "2018-06-26"}, {reborn, 3, "2020-06-26"}},
			"0.1 Tidewater #0.5, 1, 1.1 The Lost Logs #1, 1.2 Tidewater #1.5, 2, [2.1 The Lost Logs #2], 2.2 The Lost Logs #3, [3 Tidewater #3], 4, " +
				"4.1 The Lost Logs #4, 5 Reborn #1, [6 Reborn #2], 7 Reborn #3"},
	} {
		t.Run(name, func(t *testing.T) {
			st := newStore(t)
			u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
			cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
			for _, b := range c.books {
				title := fmt.Sprintf("%s Volume %g", b.series, b.n)
				id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
				_ = st.AddCopy(cat, id, "/c/"+title+".epub", "epub", title)
				_, _ = st.DB.Exec(`UPDATE books SET series = ?, series_index = ?, published = ? WHERE id = ?`, b.series, b.n, b.day, id)
			}
			_, list, err := st.SeriesInOrder(main, u)
			gaps, got := store.SeriesGaps(list), []string{}
			for i, b := range list {
				for _, g := range gaps {
					if g.Before == b.ID {
						got = append(got, "["+g.Order+" "+g.Place+"]")
						if g.At != len(got) {
							t.Errorf("%s is said to be at %d, not %d", g.Place, g.At, len(got))
						}
					}
				}
				got = append(got, strings.TrimSpace(b.Order+" "+b.Also))
				if b.Nth != len(got) {
					t.Errorf("book %d is number %d of the list, not %d", i, b.Nth, len(got))
				}
			}
			if s := strings.Join(got, ", "); err != nil || s != c.want {
				t.Errorf("%v\n%s\nwant\n%s", err, s, c.want)
			}
		})
	}
}
