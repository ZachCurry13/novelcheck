package store_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Novellas and a sequel series stand in one list with the main books, in the order to read them, and the next book is the next of
// that list.
func TestSeriesInOrder(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	ids := map[string]int64{}
	add := func(series string, n float64, day, author string) {
		title := fmt.Sprintf("%s Volume %g", series, n)
		id, _ := st.UpsertBook(title, author, "", "")
		_ = st.AddCopy(cat, id, "/c/"+title+".epub", "epub", title)
		_, _ = st.DB.Exec(`UPDATE books SET series = ?, series_index = ?, published = ? WHERE id = ?`, series, n, day, id)
		ids[fmt.Sprintf("%s %g", series, n)] = id
	}
	const me = "Mara Ellison"
	add("Tidewater", 1, "2021-03-02", me) // the day of a later edition
	add("Tidewater", 2, "2011-08-23", me)
	add("Tidewater", 3, "", me)
	add("Tidewater", 4, "2013-08-27", me)
	add("Tidewater", 5, "2014-08-26", "Ellison, Mara")
	add("Tidewater", 7, "2016-06-28", me)
	add("The Tidewater Trilogy", 8, "2017-01-10", me) // the same series by another name
	add("Tidewater: The Lost Logs", 1, "2011-07-26", me)
	add("Tidewater: The Lost Logs", 2, "2012-02-28", me)
	add("Tidewater: The Lost Logs", 3, "2014-02-11", me)
	add("Tidewater: The Lost Logs", 5, "2014-10-07", me)
	add("Tidewater Reborn", 1, "2018-06-26", me)
	add("Tidewater (Graphic Novel)", 1, "2012-01-01", me)   // the same story once more
	add("Tidewater Nights", 1, "2012-01-01", "Orin Castle") // someone else's

	places := func(list []store.SeriesBook) string {
		var out []string
		for _, b := range list {
			out = append(out, b.Place)
		}
		return strings.Join(out, ", ")
	}
	for _, name := range []string{"Tidewater", "tidewater reborn", "Tidewater: The Lost Logs"} {
		first, list, err := st.SeriesInOrder(name, u)
		if got := places(list); err != nil || first != "Tidewater" ||
			got != "#1, The Lost Logs #1, #2, The Lost Logs #2, #3, #4, The Lost Logs #3, #5, The Lost Logs #5, #7, #8, Reborn #1" {
			t.Fatalf("%s: %q %v\n%s", name, first, err, got)
		}
		if gaps := store.SeriesGaps(list); len(gaps) != 2 || gaps[0].Place != "The Lost Logs #4" || gaps[0].Before != ids["Tidewater: The Lost Logs 5"] ||
			gaps[1].Place != "#6" || gaps[1].Series != "Tidewater" {
			t.Fatalf("gaps: %+v", gaps)
		}
	}
	if _, alone, _ := st.SeriesInOrder("Tidewater (Graphic Novel)", u); len(alone) != 1 {
		t.Errorf("the graphic novels stand alone: %s", places(alone))
	}
	if _, alone, _ := st.SeriesInOrder("Tidewater Nights", u); len(alone) != 1 {
		t.Errorf("another author's series stands alone: %s", places(alone))
	}

	next := func(reader *store.User) string {
		_, list, _ := st.SeriesInOrder("Tidewater", reader)
		id := store.NextInSeries(list)
		return list[slices.IndexFunc(list, func(b store.SeriesBook) bool { return b.ID == id })].Place
	}
	if got := next(u); got != "#1" {
		t.Errorf("nothing read yet: %s", got)
	}
	shelf := func(book, status string) {
		_ = st.Enqueue(u.ID, ids[book])
		_, _ = st.DB.Exec(`UPDATE queue_items SET status = ? WHERE book_id = ?`, status, ids[book])
	}
	for _, b := range []string{"Tidewater 1", "Tidewater 2", "Tidewater 3"} {
		shelf(b, "finished")
	}
	shelf("Tidewater 4", "reading")
	if got := next(u); got != "#5" {
		t.Errorf("someone who passes over the novellas goes on with the main books: %s", got)
	}
	shelf("Tidewater: The Lost Logs 1", "finished")
	if got := next(u); got != "The Lost Logs #3" {
		t.Errorf("someone who reads the novellas gets the one after the book they are in: %s", got)
	}

	list, err := st.SeriesList(u)
	if err != nil || len(list) != 3 || list[0].Name != "Tidewater" || list[0].Books != 12 || list[0].Read != 4 || list[0].Reading != 1 ||
		!slices.Equal(list[0].With, []string{"Reborn", "The Lost Logs"}) {
		t.Fatalf("one entry for the series that belong together: %+v %v", list, err)
	}

	// A child sees neither the books nor the names of what their rules hide.
	child := *u
	child.HideOpenDoor = true
	_, _ = st.DB.Exec(`UPDATE books SET status = 'analyzed', classification = 'Open Door' WHERE series LIKE 'Tidewater: %' OR series = 'Tidewater Reborn'`)
	if _, books, _ := st.SeriesInOrder("Tidewater", &child); places(books) != "#1, #2, #3, #4, #5, #7, #8" {
		t.Errorf("the child's list: %s", places(books))
	}
	if list, _ := st.SeriesList(&child); len(list) == 0 || list[0].Books != 7 || len(list[0].With) != 0 {
		t.Errorf("the child's series: %+v", list)
	}

	// Hardcover's day comes before Calibre's.
	st.ReleasedInSeries("Tidewater", []store.SeriesFill{{Position: 2, Released: "2012-05-01"}})
	if _, books, _ := st.SeriesInOrder("Tidewater", u); !strings.HasPrefix(places(books), "#1, The Lost Logs #1, The Lost Logs #2, #2, #3") {
		t.Errorf("with Hardcover's day: %s", places(books))
	}
}
