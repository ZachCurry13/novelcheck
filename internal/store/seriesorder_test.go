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
	add("Tidewater: The Lost Logs", 2, "2012-07-24", me)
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
			got != "Tidewater #1, The Lost Logs #1, Tidewater #2, The Lost Logs #2, Tidewater #3, Tidewater #4, The Lost Logs #3, Tidewater #5, "+
				"The Lost Logs #5, Tidewater #7, Tidewater #8, Reborn #1" {
			t.Fatalf("%s: %q %v\n%s", name, first, err, got)
		}
		if gaps := store.SeriesGaps(list); len(gaps) != 2 || gaps[0].Place != "The Lost Logs #4" || gaps[0].Before != ids["Tidewater: The Lost Logs 5"] ||
			gaps[1].Place != "Tidewater #6" || gaps[1].Series != "Tidewater" || gaps[0].Order != "5.1" || gaps[1].Order != "6" {
			t.Fatalf("gaps: %+v", gaps)
		}
		var order []string // the two missing ones have their numbers
		for _, b := range list {
			order = append(order, b.Order)
		}
		if strings.Join(order, " ") != "1 1.1 2 2.1 3 4 4.1 5 5.2 7 8 9" {
			t.Fatalf("numbers: %v", order)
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
	if got := next(u); got != "Tidewater #1" {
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
	if got := next(u); got != "Tidewater #5" {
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
	if _, books, _ := st.SeriesInOrder("Tidewater", &child); places(books) != "Book 1, Book 2, Book 3, Book 4, Book 5, Book 7, Book 8" {
		t.Errorf("the child's list: %s", places(books))
	}
	if list, _ := st.SeriesList(&child); len(list) == 0 || list[0].Books != 7 || len(list[0].With) != 0 {
		t.Errorf("the child's series: %+v", list)
	}

	// Hardcover's day comes before Calibre's. January 1 stands for a year of which nobody knows more: a novella of its summer comes
	// before that book, unless the other one of the two has a day in that year.
	order := func(want string) {
		t.Helper()
		if _, books, _ := st.SeriesInOrder("Tidewater", u); !strings.HasPrefix(places(books), want) {
			t.Errorf("got %s, want %s", places(books), want)
		}
	}
	calibre := func(day string) {
		_, _ = st.DB.Exec(`UPDATE books SET published = ? WHERE id = ?`, day, ids["Tidewater 2"])
	}
	released := func(day string) {
		st.ReleasedInSeries("Tidewater", []store.SeriesFill{{Position: 2, Released: day}})
	}
	const before, after = "Tidewater #1, The Lost Logs #1, Tidewater #2, The Lost Logs #2", "Tidewater #1, The Lost Logs #1, The Lost Logs #2, Tidewater #2"
	order(before)
	calibre("2012-01-01")
	order(after)
	calibre("2012-02-01")
	order(before)
	released("2012")
	order(before) // Calibre knows the day
	calibre("2019-02-01")
	order(after) // of a later edition
	released("2012-02-03")
	order(before)
	released("2012")
	order(before) // a year alone doesn't take the day away
}

// What comes next is the next main book, whether the family has it or not. A novella that isn't here is only for someone who has
// begun with those.
func TestNextAfter(t *testing.T) {
	const novel, logs = "Tidewater", "Tidewater: The Lost Logs"
	list := func(read ...int) []store.SeriesBook {
		books := []store.SeriesBook{
			{Book: store.Book{ID: 1, Series: novel, SeriesIndex: 1}, Owned: true},
			{Book: store.Book{ID: 2, Series: novel, SeriesIndex: 1.5}},
			{Book: store.Book{ID: 3, Series: logs, SeriesIndex: 1}, Side: "The Lost Logs"},
			{Book: store.Book{ID: 4, Series: logs, SeriesIndex: 2}, Side: "The Lost Logs", Owned: true},
			{Book: store.Book{ID: 5, Series: novel, SeriesIndex: 2}},
			{Book: store.Book{ID: 6, Series: logs, SeriesIndex: 3}, Side: "The Lost Logs"},
			{Book: store.Book{ID: 7, Series: novel, SeriesIndex: 2.5}, Owned: true},
			{Book: store.Book{ID: 8, Series: novel, SeriesIndex: 3}, Owned: true}}
		for _, id := range read {
			books[id-1].MyStatus = "finished"
		}
		return books
	}
	for _, c := range []struct {
		read []int
		next int64
	}{{nil, 1}, {[]int{1}, 4}, {[]int{1, 4}, 5}, {[]int{1, 5}, 8}, {[]int{1, 4, 5}, 6}, {[]int{1, 2, 5}, 7}, {[]int{1, 8}, 0}} {
		if got := store.NextInSeries(list(c.read...)); got != c.next {
			t.Errorf("read %v: next is %d, want %d", c.read, got, c.next)
		}
	}
	if got := store.NextAfter(list(1, 8), 0); got != 4 {
		t.Errorf("after the first one again: %d", got)
	}
	missing := list()
	missing[0].Owned = false
	if got := store.NextInSeries(missing); got != 1 {
		t.Errorf("nothing read, and the first one isn't here: %d", got)
	}
}

// A series is often spelled in two ways, and a book of it called something else elsewhere: its number says it is here.
func TestLacking(t *testing.T) {
	books := []store.SeriesBook{
		{Book: store.Book{ID: 1, Title: "The Glass Harbor", Series: "Tidewater", SeriesIndex: 1}, Owned: true},
		{Book: store.Book{ID: 2, Title: "The Iron Quay", Series: "The Tidewater Series", SeriesIndex: 2}, Owned: true}}
	got := store.Lacking("Tidewater", []store.SeriesFill{{Position: 1, Title: "The Glass Harbor", Released: "2010"},
		{Position: 2, Title: "The Dock of Iron", Released: "2012"}, {Position: 3, Title: "The Far Shore", Released: "2014"}}, books)
	if len(got) != 1 || got[0].Position != 3 {
		t.Errorf("to add: %+v", got)
	}
}

// The days still missing are asked for by the books' numbers at Hardcover: of the library's books that are in a series.
func TestDaysToCheck(t *testing.T) {
	st := newStore(t)
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	for i, series := range []string{"Tidewater", "Tidewater", "Tidewater", "", "Tidewater"} {
		title := fmt.Sprintf("Volume %d", i+1)
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		if i != 4 { // the last one is in no library
			_ = st.AddCopy(cat, id, "/c/"+title+".epub", "epub", title)
		}
		_, _ = st.DB.Exec(`UPDATE books SET series = ?, series_index = ?, hc_id = ? WHERE id = ?`, series, i+1, i*100, id)
	}
	if ids := st.DaysToCheck(10); !slices.Equal(ids, []int{100, 200}) {
		t.Fatalf("to ask for: %v", ids)
	}
	st.SaveDays(map[int]string{100: "2012-08-21", 200: "2013"})
	if ids := st.DaysToCheck(10); !slices.Equal(ids, []int{200}) {
		t.Fatalf("one has only its year: %v", ids)
	}
}
