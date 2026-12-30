package store_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// What someone else's list of a series says of the books that are here: a novella filed as number 5.7 of the main series is number
// 12 of the novellas, and stands there once; a book looked up under the title of a translation gets its English one.
func TestSettleSeries(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("reader", "x", store.RoleAdmin)
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	looked, _ := st.EnsureCatalog(store.LookedUpCatalog, "custom")
	const me, main, logs = "Mara Ellison", "Tidewater", "Tidewater: The Lost Logs"
	add := func(catalog int64, title, series string, n float64) int64 {
		id, err := st.UpsertBook(title, me, "", "")
		if err != nil {
			t.Fatal(err)
		}
		path := "series:" + title
		if catalog == cat {
			path = "/c/" + title + ".epub"
		}
		_ = st.AddCopy(catalog, id, path, "epub", title)
		_, _ = st.DB.Exec(`UPDATE books SET series = ?, series_index = ?, blurb = 'found under ' || title, status = 'analyzed' WHERE id = ?`, series, n, id)
		return id
	}
	add(cat, "The Glass Harbor", main, 1)
	add(cat, "The Iron Quay", main, 2)
	keeper := add(cat, "The lantern keeper", main, 1.7) // the novella
	alone := add(cat, "Winter at Fallow House", "", 0)  // Calibre has no series for it
	add(cat, "Salt Letters", logs, 1)
	add(cat, "Low Water", logs, 7.5) // Hardcover has another number for it, and the series in front
	ferry := add(looked, "A Balsa da Noite", logs, 2)
	tide := add(looked, "Maré Viva", logs, 3)
	guard := add(looked, "O Guarda do Farol", logs, 4)
	wanted := add(looked, "Só em Português", logs, 6)
	add(looked, "Outra Coisa", logs, 7)              // named by hand, or another book: left alone
	gone := add(looked, "Verão", logs, 8)            // there is no such book in English
	nine := add(looked, "Nine Summers", "Other", 12) // only looked up as well, for another series
	loose := add(looked, "The Paper Orchard", "", 0) // checked once, by its title
	checked := add(looked, "Neun Sommer", logs, 6.5) // a person checked it under that title
	_, _ = st.DB.Exec(`UPDATE catalog_books SET path = 'checked' WHERE book_id = ?`, checked)
	_ = st.Enqueue(u.ID, tide)
	_ = st.Enqueue(u.ID, wanted)

	list := []store.SeriesFill{
		{Position: 1, Title: "Salt Letters"},
		{Position: 2, Title: "Night Ferry", CoverURL: "https://img.example/ferry.jpg", Foreign: []string{"A balsa da noite", "Die Nachtfähre"}},
		{Position: 3, Title: "Spring Tide", Foreign: []string{"Maré viva"}},
		{Position: 4, Title: "The Lantern Keeper", Foreign: []string{"O Guarda do Farol"}},
		{Position: 5, Title: "Winter at Fallow House"},
		{Position: 6, Foreign: []string{"Só em Português"}},
		{Position: 6.5, Title: "Nine Summers at Sea", Foreign: []string{"Neun Sommer"}},
		{Position: 6.6, Title: "The Paper Orchard"},
		{Position: 6.7, Title: "Nine Summers"},
		{Position: 7, Title: "The Breakwater", Foreign: []string{"O quebra-mar"}},
		{Position: 8, Foreign: []string{"Verão"}},
		{Position: 7.6, Title: "Tidewater: The Lost Logs: Low Water"},
	}
	for range 2 { // the second time changes nothing
		st.SettleSeries(logs, me, list)
		if n, err := st.AddSeriesBooks(logs, me, list); err != nil || n != 0 {
			t.Fatalf("added %d, %v", n, err)
		}
		_, books, err := st.SeriesInOrder(main, u)
		var got []string
		for _, b := range books {
			got = append(got, fmt.Sprintf("%s = %s", b.Place, b.Title))
		}
		want := "Tidewater #1 = The Glass Harbor, Tidewater #2 = The Iron Quay, The Lost Logs #1 = Salt Letters, The Lost Logs #2 = Night Ferry, " +
			"The Lost Logs #3 = Spring Tide, The Lost Logs #4 = The lantern keeper, The Lost Logs #5 = Winter at Fallow House, " +
			"The Lost Logs #6 = Só em Português, The Lost Logs #6.5 = Neun Sommer, The Lost Logs #6.6 = The Paper Orchard, " +
			"The Lost Logs #6.7 = Nine Summers, The Lost Logs #7 = Outra Coisa, The Lost Logs #7.5 = Low Water"
		if s := strings.Join(got, ", "); err != nil || s != want {
			t.Fatalf("%v\n%s\nwant\n%s", err, s, want)
		}
		if gaps := store.SeriesGaps(books); len(gaps) != 0 {
			t.Errorf("gaps: %+v", gaps)
		}
	}
	b, _ := st.BookByID(ferry, u)
	if b == nil || b.Title != "Night Ferry" || b.Blurb != "" || b.Status != "pending" || st.BookCoverURL(ferry) != "https://img.example/ferry.jpg" {
		t.Errorf("what was found under the other title is looked for again: %+v", b)
	}
	if n, _ := st.UpsertBook("A Balsa da Noite", me, "", ""); n != ferry {
		t.Errorf("found again under the translation's title: %d, want %d", n, ferry)
	}
	if b, _ := st.BookByID(keeper, u); b == nil || b.Series != main || b.SeriesIndex != 1.7 {
		t.Errorf("its own page says what Calibre does: %+v", b)
	}
	if b, _ := st.BookByID(alone, u); b == nil || b.Series != "" {
		t.Errorf("Calibre has no series for it: %+v", b)
	}
	if b, _ := st.BookByID(nine, u); b == nil || b.Series != "Other" || b.SeriesIndex != 12 {
		t.Errorf("the other series lost it: %+v", b)
	}
	if b, _ := st.BookByID(loose, u); b == nil || b.Series != logs || b.SeriesIndex != 6.6 {
		t.Errorf("a book nobody has a series for gets this one: %+v", b)
	}
	for what, id := range map[string]int64{"joined with the library's": guard, "only in another language": gone} {
		if b, _ := st.BookByID(id, u); b != nil {
			t.Errorf("%s: %q is still there", what, b.Title)
		}
	}
	st.ReleasedInSeries(logs, []store.SeriesFill{{Position: 4, Released: "2015-07-14"}})
	var day string
	if _ = st.DB.Get(&day, `SELECT hc_released FROM books WHERE id = ?`, keeper); day != "2015-07-14" {
		t.Errorf("the day the novella came out: %q", day)
	}
	if as := st.SeriesSpelled("tidewater - the lost logs"); as != logs {
		t.Errorf("a series' name as the library writes it: %q", as)
	}
	// Hardcover had nothing to say this time: what it said before stays.
	st.SettleSeries(logs, me, nil)
	if _, books, _ := st.SeriesInOrder(logs, u); len(books) != 13 || books[5].ID != keeper {
		t.Errorf("no answer: %d books", len(books))
	}
	// Later its list counts the novella another way.
	st.SettleSeries(logs, me, []store.SeriesFill{{Position: 4.5, Title: "The Lantern Keeper"}})
	if books, _ := st.SeriesBooks(logs, u); !slices.ContainsFunc(books, func(b store.SeriesBook) bool { return b.ID == keeper && b.SeriesIndex == 4.5 }) {
		t.Errorf("not at its new number: %+v", books)
	}
	// Someone else's book of the same title isn't it.
	st.SettleSeries("Night Harbor", "Orin Castle", []store.SeriesFill{{Position: 1, Title: "The Glass Harbor"}})
	if books, _ := st.SeriesBooks("Night Harbor", u); len(books) != 0 {
		t.Errorf("another author's series: %q", books[0].Title)
	}
	if books, _ := st.SeriesBooks("", u); len(books) != 0 {
		t.Errorf("no series: %d books", len(books))
	}
}

// Two titles at one number of a series are one book only when more than the number says so.
func TestPairsAtOneNumber(t *testing.T) {
	st := newStore(t)
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	const keeper, ferry = "The keeper of the lantern has a secret, and the harbor town finds out what it is before the winter storms begin to blow.",
		"Every night a ferry leaves without passengers, until two sisters hide on board and learn who has been paying for the crossing."
	for i, b := range [][2]string{{"Lost Logs 12", keeper}, {"The Lantern Keeper", keeper}, {"Night Ferry", ferry}, {"Spring Tide", ""}} {
		ext := fmt.Sprint(i + 1)
		id, err := st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: ext, Title: b[0], Authors: "Mara Ellison", Series: "Tidewater", SeriesIndex: 5.7, Description: b[1]})
		if err != nil || st.AddCopy(cat, id, "/c/"+ext, "epub", ext) != nil {
			t.Fatal(err)
		}
	}
	pairs, _ := st.SamePairs()
	if len(pairs) != 1 || pairs[0].Kind != "number" || pairs[0].Confidence == "sure" || pairs[0].A.Title+pairs[0].B.Title != "Lost Logs 12The Lantern Keeper" && pairs[0].A.Title+pairs[0].B.Title != "The Lantern KeeperLost Logs 12" {
		t.Fatalf("%+v", pairs)
	}
	if !strings.Contains(fmt.Sprint(pairs[0].Reasons), "The titles are different") {
		t.Errorf("a person is not told: %v", pairs[0].Reasons)
	}
}
