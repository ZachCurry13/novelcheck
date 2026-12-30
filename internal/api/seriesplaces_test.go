package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A series that was looked up when Hardcover gave the titles of translations: once it says which titles are English, the family's
// own books take the places of those, wherever Calibre has them, each once, and stay there when Calibre is read again.
func TestOwnBooksTakeTheirPlaces(t *testing.T) {
	languages := `{"errors": [{"message": "query is too deep"}]}`
	hc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		switch q := string(raw); {
		case !strings.Contains(q, "Lost Logs") && strings.Contains(q, "search("):
			io.WriteString(w, `{"data": {"search": {"ids": []}}}`)
		case strings.Contains(q, "search("):
			io.WriteString(w, `{"data": {"search": {"ids": ["7"]}}}`)
		case strings.Contains(q, "editions("):
			io.WriteString(w, languages)
		default:
			io.WriteString(w, `{"data": {"series": [{"id": 7, "name": "Tidewater: The Lost Logs", "book_series": [
				{"position": 1, "book": {"id": 1, "title": "Salt Letters", "release_date": "2011-07-26", "cached_contributors": [{"author": {"name": "Mara Ellison"}}]}},
				{"position": 2, "book": {"id": 2, "title": "A Balsa da Noite", "release_date": "2011-12-20"}},
				{"position": 3, "book": {"id": 3, "title": "Maré Viva", "release_date": "2012-08-21"}},
				{"position": 4, "book": {"id": 4, "title": "O Guarda do Farol", "release_date": "2012-10-16"}},
				{"position": 5, "book": {"id": 5, "title": "The Slack Tide", "release_date": "2012-12-18"}},
				{"position": 6, "book": {"id": 6, "title": "The Breakwater", "release_date": "2013-02-05"}},
				{"position": 7, "book": {"id": 7, "title": "Tidewater: The Lost Logs: Nine Summers", "release_date": "2013-06-04"}}]}]}}`)
		}
	}))
	defer hc.Close()
	api.SetHardcoverURL(hc.URL)
	t.Cleanup(func() { api.SetHardcoverURL("") })
	var server *api.Server
	srv, st := setupWith(t, func(s *api.Server) { server = s })
	admin := login(t, srv, "admin", "adminpass1")
	u, _ := st.UserByName("admin")
	_ = st.SetHardcoverToken(u.ID, "tok")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	fromCalibre := func(ext, title, series string, n float64) {
		id, err := st.UpsertCalibreBook(cal, store.CalibreEntry{ExtID: ext, Title: title, Authors: "Mara Ellison", Series: series, SeriesIndex: n})
		if err != nil {
			t.Fatal(err)
		}
		_ = st.AddCopy(cal, id, "/c/"+title+".epub", "epub", ext)
	}
	library := func() {
		fromCalibre("1", "The Glass Harbor", "Tidewater", 1)
		fromCalibre("2", "Salt Letters", "Tidewater: The Lost Logs", 1)
		fromCalibre("3", "The Lantern Keeper", "Tidewater", 5.7) // the novella, filed with the novels
		fromCalibre("4", "Spring Tide", "", 0)                   // uploaded, and Calibre has no series for it
	}
	library()
	another, _ := st.UpsertCalibreBook(cal, store.CalibreEntry{ExtID: "9", Title: "Night Ferry", Authors: "Theo Marsh"})
	_, _ = st.AddSeriesBooks("Tidewater: The Lost Logs", "Mara Ellison", []store.SeriesFill{{Position: 2, Title: "A Balsa da Noite"}, {Position: 3, Title: "Maré Viva"}, {Position: 4, Title: "O Guarda do Farol"},
		{Position: 5, Title: "The Slack Tide"}, {Position: 7, Title: "Tidewater: The Lost Logs: Nine Summers"}})
	st.DB.MustExec(`DELETE FROM series_places`) // the versions before didn't remember them
	fromCalibre("8", "Nine Summers", "", 0)     // uploaded since
	list := func() string {
		admin.do("PUT", "/api/books/1/rating", map[string]int{"stars": 5}, true) // a change, so that the kept answer isn't given again
		_, out := admin.do("GET", "/api/series/one?name=Tidewater:%20The%20Lost%20Logs", nil, false)
		raw, _ := json.Marshal(out["books"])
		var books []struct {
			Place, Title string
			Owned        bool
		}
		_ = json.Unmarshal(raw, &books)
		var got []string
		for _, b := range books {
			got = append(got, fmt.Sprintf("%s %s %v", b.Place, b.Title, b.Owned))
		}
		return strings.Join(got, ", ")
	}
	want := func(when, books string) {
		t.Helper()
		if got := list(); got != books {
			t.Errorf("%s:\n%s\nwant\n%s", when, got, books)
		}
	}
	const before = "Tidewater #1 The Glass Harbor true, Tidewater #5.7 The Lantern Keeper true, The Lost Logs #1 Salt Letters true, " +
		"The Lost Logs #2 A Balsa da Noite false, The Lost Logs #3 Maré Viva false, The Lost Logs #4 O Guarda do Farol false, The Lost Logs #5 The Slack Tide "
	want("as it was", before+"false, The Lost Logs #7 Tidewater: The Lost Logs: Nine Summers false")
	if !server.FillSeries(context.Background()) { // a refusal of the languages alone is no reason to come back within the hour
		t.Error("Hardcover answered")
	}
	want("Hardcover doesn't say which titles are English", before+"false, The Lost Logs #6 The Breakwater false, The Lost Logs #7 Nine Summers true")
	fromCalibre("6", "The Slack Tide", "", 0)
	fromCalibre("7", "The Breakwater", "", 0)
	const arrived = "true, The Lost Logs #6 The Breakwater true, The Lost Logs #7 Nine Summers true"
	want("two that were only looked up came into the library, without a series", before+arrived)

	languages = `{"data": {"editions": [{"book_id": 2, "title": "Night Ferry", "language": {"code3": "eng"}}, {"book_id": 2, "title": "A Balsa da Noite", "language": {"code3": "por"}},
		{"book_id": 3, "title": "Tidewater: The Lost Logs: Spring Tide", "language": {"code3": "eng"}}, {"book_id": 3, "title": "Spring Tide", "language": {"code3": "eng"}},
		{"book_id": 3, "title": "Maré Viva", "language": {"code3": "por"}}, {"book_id": 4, "title": "O Guarda do Farol", "language": {"code3": "por"}}, {"book_id": 4, "title": "The Lantern Keeper"}]}}`
	server.FillSeries(context.Background())
	want("not asked again the same day", before+arrived)
	const due = "places: tidewater: the lost logs"
	if st.SeriesDue(due, time.Now().Add(23*time.Hour)) || !st.SeriesDue(due, time.Now().Add(25*time.Hour)) {
		t.Error("the languages are asked for again after a day")
	}
	st.SeriesAgain(due, time.Now(), 0)
	server.FillSeries(context.Background())
	const after = "Tidewater #1 The Glass Harbor true, The Lost Logs #1 Salt Letters true, The Lost Logs #2 Night Ferry %v, " +
		"The Lost Logs #3 Spring Tide true, The Lost Logs #4 The Lantern Keeper true, The Lost Logs #5 The Slack Tide " + arrived
	want("the day after", fmt.Sprintf(after, false))
	if b, _ := st.BookByID(another, nil); b.Series != "" {
		t.Errorf("another writer's book of that title: %+v", b)
	}
	library()
	want("Calibre was read again", fmt.Sprintf(after, false))
	fromCalibre("5", "Night Ferry", "", 0)
	want("the missing one came into the library, without a series", fmt.Sprintf(after, true))
}
