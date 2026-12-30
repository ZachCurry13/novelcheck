package store_test

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// A library book that Calibre has no series for keeps its place: joining it with the looked-up entry writes the series' name on it,
// the list may be gone over again before Calibre is read, and reading Calibre empties the name.
func TestPlaceOutlivesCalibreSync(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	const me, logs = "Mara Ellison", "Tidewater: The Lost Logs"
	read := func() {
		id, err := st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: "1", Title: "Low Water", Authors: me})
		if err != nil || st.AddCopy(cat, id, "/c/1.epub", "epub", "1") != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.AddSeriesBooks(logs, me, []store.SeriesFill{{Position: 14, Title: "Maré Baixa"}}); err != nil {
		t.Fatal(err)
	}
	read()
	list := []store.SeriesFill{{Position: 14, Title: "Low Water", Foreign: []string{"Maré Baixa"}}}
	st.SettleSeries(logs, me, list) // joins the two
	st.SettleSeries(logs, me, list) // gone over again before Calibre is read
	read()
	if books, _ := st.SeriesBooks(logs, u); len(books) != 1 || books[0].Title != "Low Water" || books[0].SeriesIndex != 14 {
		t.Fatalf("%+v", books)
	}
}
