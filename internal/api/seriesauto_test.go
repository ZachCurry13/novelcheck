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

// A series someone reads or has on a Nightstand is completed by itself once a week: what Hardcover knows of it and the family
// doesn't have stands in its place, and gives way to the book when that comes into the library.
func TestSeriesCompletedByItself(t *testing.T) {
	var asked []string
	down := true
	hc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if q := string(raw); strings.Contains(q, "search(") {
			name, _, _ := strings.Cut(q[strings.Index(q, `query: \"`)+9:], `\"`)
			asked = append(asked, name)
			if down {
				w.WriteHeader(500)
				return
			}
			io.WriteString(w, `{"data": {"search": {"ids": ["1", "2"]}}}`)
			return
		}
		io.WriteString(w, `{"data": {"series": [
			{"name": "Tidewater", "book_series": [
				{"position": 1, "book": {"title": "The Glass Harbor", "release_date": "2010-08-03", "cached_contributors": [{"author": {"name": "Mara Ellison"}}]}},
				{"position": 1.5, "book": {"title": "Night Ferry", "release_date": "2011-12-20"}},
				{"position": 2, "book": {"title": "The Iron Quay", "release_date": "2012-08-21"}},
				{"position": 3, "book": {"title": "The Far Shore", "release_date": "2014-03-04"}},
				{"position": 4, "book": {"title": "Only an Idea"}},
				{"position": 5, "book": {"title": "Spring Tide", "release_year": 2099}}]},
			{"name": "Tidewater: The Lost Logs", "book_series": [
				{"position": 1, "book": {"title": "Salt Letters", "release_date": "2011-07-26", "cached_contributors": [{"author": {"name": "Mara Ellison"}}]}},
				{"position": 2, "book": {"title": "Night Ferry", "release_date": "2011-12-20"}},
				{"position": 4, "book": {"title": "Low Water", "release_date": "2012-10-16"}}]}]}}`)
	}))
	defer hc.Close()
	api.SetHardcoverURL(hc.URL)
	t.Cleanup(func() { api.SetHardcoverURL("") })
	var server *api.Server
	srv, st := setupWith(t, func(s *api.Server) { server = s })
	admin := login(t, srv, "admin", "adminpass1")
	u, _ := st.UserByName("admin")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	add := func(title, series string, n float64) int64 {
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_ = st.AddCopy(cal, id, "/c/"+title+".epub", "epub", title)
		_, _ = st.DB.Exec(`UPDATE books SET series = ?, series_index = ? WHERE id = ?`, series, n, id)
		return id
	}
	glass := add("The Glass Harbor", "Tidewater", 1)
	add("The Iron Quay", "Tidewater", 2)
	add("Salt Letters", "Tidewater: The Lost Logs", 1)
	add("Tidewater: The Lost Logs 3: Low Water", "Tidewater: The Lost Logs", 3) // another number than at Hardcover, so its day isn't known: it stays behind #2
	add("Somewhere Else", "The Other Shelf", 1)                                 // nobody reads it
	_ = st.Enqueue(u.ID, glass)
	list := func() string {
		_, out := admin.do("GET", "/api/series/one?name=Tidewater", nil, false)
		raw, _ := json.Marshal(out["books"])
		var books []struct {
			Order, Title, Short, Missing string
			Owned                        bool
		}
		_ = json.Unmarshal(raw, &books)
		var got []string
		for _, b := range books {
			if b.Owned == (b.Missing != "") {
				t.Errorf("%s: owned %v, missing %q", b.Title, b.Owned, b.Missing)
			}
			if b.Short != "" {
				b.Title = b.Short
			}
			got = append(got, strings.TrimSuffix(fmt.Sprintf("%s %s (%s)", b.Order, b.Title, b.Missing), " ()"))
		}
		return strings.Join(got, ", ")
	}
	want := func(when, requests, books string) {
		t.Helper()
		if answered := server.FillSeries(context.Background()); answered == (requests == "Tidewater") { // the round that found Hardcover down
			t.Errorf("%s: Hardcover answered: %v", when, answered)
		}
		if got := strings.Join(asked, ", "); got != requests {
			t.Fatalf("%s: asked for %q, want %q", when, got, requests)
		}
		if got := list(); got != books {
			t.Fatalf("%s:\n%s\nwant\n%s", when, got, books)
		}
	}
	const own = "1 The Glass Harbor, 2 The Iron Quay, 3 Salt Letters, 5 Low Water"
	want("nobody connected Hardcover yet", "", own)
	_ = st.SetHardcoverToken(u.ID, "tok")
	st.SeriesDue("list: tidewater", time.Now()) // looked up by 2.1.114, with titles in any language: not good for a week
	want("Hardcover is down: one request is enough to see it", "Tidewater", own)
	if said := st.Setting("hardcover_series_error"); !strings.Contains(said, "unexpected answer from Hardcover") {
		t.Errorf("the bug log says %q", said)
	}
	down = false // the next round asks again: one that failed doesn't count for the week
	const both = "Tidewater, Tidewater, Tidewater: The Lost Logs"
	want("completed", both, "1 The Glass Harbor, 1.1 Salt Letters, 1.2 Night Ferry (Not in your library), 1.3 Low Water, 2 The Iron Quay, "+
		"3 The Far Shore (Not in your library), 5 Spring Tide (Comes out in 2099)")
	want("not again this week", both, list())
	if said := st.Setting("hardcover_series_error"); said != "" {
		t.Errorf("the bug log still says %q", said)
	}

	// Nobody checked these books, so they are not among the last ones checked.
	var lookedUp, added int64
	_ = st.DB.Get(&added, `SELECT COUNT(*) FROM catalog_books cb JOIN catalogs c ON c.id = cb.catalog_id WHERE c.name = ?`, store.LookedUpCatalog)
	if added != 3 {
		t.Errorf("%d books added, want the 3 that aren't here", added)
	}
	_ = st.DB.Get(&lookedUp, `SELECT id FROM catalogs WHERE name = ?`, store.LookedUpCatalog)
	if _, out := admin.do("GET", fmt.Sprintf("/api/books?catalog=%d&sort=recent", lookedUp), nil, false); lookedUp == 0 || out["total"] != 0.0 {
		t.Errorf("recently checked: %v", out["total"])
	}
	// One of them arrives, named as the publisher does.
	add("Tidewater: The Lost Logs 2: Night Ferry", "Tidewater: The Lost Logs", 2)
	_, _ = st.DB.Exec(`UPDATE books SET published = '2011-12-20' WHERE title LIKE '%2: Night Ferry'`)
	admin.do("PUT", fmt.Sprintf("/api/books/%d/rating", glass), map[string]int{"stars": 5}, true) // a change, so that the kept answer isn't given again
	if got := list(); strings.Count(got, "Night Ferry") != 1 || !strings.Contains(got, "1.2 Night Ferry, 1.3") {
		t.Errorf("it is there now: %s", got)
	}
	// At the end of a book the web reader asks for the next one after it.
	if _, out := admin.do("GET", fmt.Sprintf("/api/series/one?name=Tidewater&after=%d", glass), nil, false); out["next"] == nil || int64(out["next"].(float64)) == glass {
		t.Errorf("next after the first one: %v", out["next"])
	}
}
