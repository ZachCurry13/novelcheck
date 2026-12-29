package api_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// "Find the missing books": the numbers of a series the family lacks are filled in from Hardcover as looked-up
// books in their place, so they show on the Series page and can be requested or found at a library.
func TestSeriesFill(t *testing.T) {
	token := "tok"
	hc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, _ := io.ReadAll(r.Body)
		switch {
		case r.Header.Get("Authorization") != "Bearer tok":
			w.WriteHeader(401)
			return
		case token != "tok" || strings.Contains(string(q), "_ilike"): // switched off at Hardcover
			w.WriteHeader(403)
			fmt.Fprint(w, `{"error":"insufficient_scope","error_description":"this token may not read series"}`)
			return
		case strings.Contains(string(q), "search("):
			fmt.Fprint(w, `{"data":{"search":{"ids":["9","8","7"]}}}`)
			return
		case strings.Contains(string(q), "id: {_in: [8]}"): // the languages of that one's books: this server can't say
			fmt.Fprint(w, `{"errors":[{"message":"field 'editions' not found in type: 'books'"}]}`)
			return
		case !strings.Contains(string(q), "id: {_in: [9, 8, 7]}"):
			t.Errorf("asked: %s", q)
		}
		// a companion series, and another writer's series of the same name with more books, are not it
		fmt.Fprint(w, `{"data":{"series":[{"name":"The Lunar Chronicles Companions","book_series":[
		 {"position":7,"book":{"title":"Coloring Book","cached_contributors":[{"author":{"name":"Marissa Meyer"}}]}}]},
		 {"name":"Lunar Chronicles","book_series":[{"position":8,"book":{"title":"Wrong","cached_contributors":[]}}]},
		 {"name":"The Lunar Chronicles","book_series":[
		 {"position":1,"book":{"title":"A"}},{"position":2,"book":{"title":"B"}},{"position":3,"book":{"title":"C"}},{"position":4,"book":{"title":"D"}},
		 {"position":5,"book":{"title":"E"}},{"position":6,"book":{"title":"F","cached_contributors":[{"author":{"name":"Somebody Else"}}]}}]},
		 {"id":8,"name":"The Lunar Chronicles","book_series":[
		 {"position":1,"book":{"title":"Cinder","release_year":2012,"release_date":"2012-01-03","cached_image":{"url":"https://img.example/cinder.jpg"},"cached_contributors":[{"author":{"name":"Marissa Meyer"}}]}},
		 {"position":2,"book":{"title":"Scarlet","release_year":2013,"cached_image":{"url":"https://img.example/scarlet.jpg"},"cached_contributors":[{"author":{"name":"Marissa Meyer"}}]}},
		 {"position":3,"book":{"title":"Cress","release_year":2014,"cached_image":{},"cached_contributors":[]}},
		 {"position":3.5,"book":{"title":"Fairest","release_year":2015,"cached_image":{},"cached_contributors":[{"author":{"name":"Marissa Meyer"}}]}},
		 {"position":4,"book":{"title":"Winter","release_year":2015,"cached_image":{},"cached_contributors":[{"author":{"name":"Marissa Meyer"}}]}}]}]}}`)
	}))
	defer hc.Close()
	api.SetHardcoverURL(hc.URL)
	t.Cleanup(func() { api.SetHardcoverURL("") })
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	u, _ := st.UserByName("admin")
	for _, b := range []struct {
		t string
		n float64
	}{{"Cinder", 1}, {"Cress", 3}} {
		id, _ := st.UpsertBook(b.t, "Marissa Meyer", "", "")
		_ = st.AddCopy(cal, id, "/c/"+b.t+".epub", "epub", b.t)
		st.DB.MustExec(`UPDATE books SET series = 'The Lunar Chronicles', series_index = ? WHERE id = ?`, b.n, id)
	}
	if res, _ := admin.do("POST", "/api/series/fill?name=The%20Lunar%20Chronicles", map[string]string{}, true); res.StatusCode != 400 {
		t.Fatalf("no Hardcover token yet: %d", res.StatusCode)
	}
	_ = st.SetHardcoverToken(u.ID, "tok")
	token = "a token that may not"
	if res, out := admin.do("POST", "/api/series/fill?name=The%20Lunar%20Chronicles", map[string]string{}, true); res.StatusCode != 502 || out["error"] != "Hardcover refused this request: this token may not read series" {
		t.Fatalf("refused, with Hardcover's own reason: %d %v", res.StatusCode, out)
	}
	token = "tok"
	res, out := admin.do("POST", "/api/series/fill?name=The%20Lunar%20Chronicles", map[string]string{}, true)
	if res.StatusCode != 200 || out["found"] != float64(5) || out["added"] != float64(3) {
		t.Fatalf("fill: %d %v", res.StatusCode, out)
	}
	_, one := admin.do("GET", "/api/series/one?name=The%20Lunar%20Chronicles", nil, false)
	books, _ := one["books"].([]any)
	if len(books) != 5 {
		t.Fatalf("the family's two and the three that were missing: %d", len(books))
	}
	if gaps, _ := one["gaps"].([]any); len(gaps) != 0 {
		t.Fatalf("no number is missing any more: %v", gaps)
	}
	// Filling again adds nothing: the missing books are there now.
	if _, again := admin.do("POST", "/api/series/fill?name=The%20Lunar%20Chronicles", map[string]string{}, true); again["added"] != float64(0) {
		t.Fatalf("again: %v", again)
	}
	// The days the books came out are kept, for the order of a series with novellas.
	var days []string
	st.DB.Select(&days, `SELECT hc_released FROM books WHERE series = 'The Lunar Chronicles' AND series_index IN (1, 3) ORDER BY series_index`)
	if len(days) != 2 || days[0] != "2012-01-03" || days[1] != "2014" {
		t.Fatalf("released: %v", days)
	}
	// A filled-in book is a looked-up one: not in a library, with its cover address kept.
	var owned bool
	var cover string
	st.DB.Get(&cover, `SELECT cover_url FROM books WHERE title = 'Scarlet'`)
	for _, b := range books {
		m := b.(map[string]any)
		if m["title"] == "Scarlet" {
			owned, _ = m["owned"].(bool)
		}
	}
	if owned || cover != "https://img.example/scarlet.jpg" {
		t.Fatalf("Scarlet: owned=%v cover=%q", owned, cover)
	}
}

// A book that was looked up under the title of a translation gets its English one, by "Find the missing books" as well.
func TestSeriesFillInEnglish(t *testing.T) {
	hc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, _ := io.ReadAll(r.Body)
		if strings.Contains(string(q), "search(") {
			fmt.Fprint(w, `{"data":{"search":{"ids":["7"]}}}`)
			return
		}
		if strings.Contains(string(q), "editions(") {
			fmt.Fprint(w, `{"data":{"editions":[{"book_id":2,"title":"Night Ferry","language":{"code3":"eng"}}]}}`)
			return
		}
		fmt.Fprint(w, `{"data":{"series":[{"id":7,"name":"Tidewater","book_series":[{"position":1,"book":{"id":1,"title":"Salt Letters"}},
			{"position":2,"book":{"id":2,"title":"A Balsa da Noite"}}]}]}}`)
	}))
	defer hc.Close()
	api.SetHardcoverURL(hc.URL)
	t.Cleanup(func() { api.SetHardcoverURL("") })
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	u, _ := st.UserByName("admin")
	_ = st.SetHardcoverToken(u.ID, "tok")
	for i, title := range []string{"Salt Letters", "A Balsa da Noite"} {
		name, source, path := store.CalibreCatalogName, "calibre", "/c/1.epub"
		if i == 1 {
			name, source, path = store.LookedUpCatalog, "custom", "series:"+title
		}
		cat, _ := st.EnsureCatalog(name, source)
		id, _ := st.UpsertBook(title, "", "", "")
		_ = st.AddCopy(cat, id, path, "epub", title)
		st.DB.MustExec(`UPDATE books SET series = 'Tidewater', series_index = ? WHERE id = ?`, i+1, id)
	}
	if res, out := admin.do("POST", "/api/series/fill?name=Tidewater", map[string]string{}, true); res.StatusCode != 200 || out["added"] != 0.0 {
		t.Fatalf("fill: %d %v", res.StatusCode, out)
	}
	_, one := admin.do("GET", "/api/series/one?name=Tidewater", nil, false)
	if books, _ := one["books"].([]any); len(books) != 2 || books[1].(map[string]any)["title"] != "Night Ferry" {
		t.Errorf("not in English: %d books", len(books))
	}
}
