package opdsclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A catalog with a members-only search but an open list (like Standard Ebooks' newest books) is searched in its list.
func TestSearchFallsBackToTheList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/new":
			_, _ = w.Write([]byte(`<feed><link rel="search" href="/members?q={searchTerms}"/><link rel="next" href="/new2"/>
				<entry><title>When We Were Very Young</title><author><name>A. A. Milne</name></author><link rel="enclosure" type="application/epub+zip" href="/a.epub"/></entry></feed>`))
		case "/new2":
			_, _ = w.Write([]byte(`<feed><entry><title>Another Book</title><author><name>Someone</name></author><link rel="http://opds-spec.org/acquisition/open-access" type="application/epub+zip" href="/b.epub"/></entry></feed>`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer srv.Close()
	c := &Client{HTTP: srv.Client()}
	got, err := c.Search(context.Background(), Catalog{URL: srv.URL + "/new"}, "milne young")
	if err != nil || len(got) != 1 || got[0].Href != srv.URL+"/a.epub" {
		t.Fatalf("%+v %v", got, err)
	}
	if got, err = c.Search(context.Background(), Catalog{URL: srv.URL + "/new"}, "another"); err != nil || len(got) != 1 {
		t.Fatalf("second page: %+v %v", got, err)
	}
}
