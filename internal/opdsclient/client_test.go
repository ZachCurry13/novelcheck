package opdsclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearchAndFetchStayOnTheCatalogsHost(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/opds":
			_, _ = w.Write([]byte(`<feed><link rel="search" type="application/opensearchdescription+xml" href="/os.xml"/></feed>`))
		case "/os.xml":
			_, _ = w.Write([]byte(`<OpenSearchDescription><Url type="application/atom+xml" template="/opds/search?q={searchTerms}"/></OpenSearchDescription>`))
		case "/opds/search":
			if r.URL.Query().Get("q") != "moby dick" {
				t.Errorf("query %q", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`<feed><entry><title>Moby Dick</title><author><name>Herman Melville</name></author>
				<link rel="http://opds-spec.org/acquisition" type="application/epub+zip" href="/b/1.epub"/></entry>
				<entry><title>No epub</title><link rel="http://opds-spec.org/acquisition" type="application/pdf" href="/b/2.pdf"/></entry></feed>`))
		case "/b/1.epub":
			_, _ = w.Write([]byte("PK\x03\x04 epub"))
		}
	}))
	defer srv.Close()
	c, cat := New(), Catalog{ID: "x", Name: "T", URL: srv.URL + "/opds"}
	items, err := c.Search(context.Background(), cat, "moby dick")
	if err != nil || len(items) != 1 || items[0].Author != "Herman Melville" || !strings.HasSuffix(items[0].Href, "/b/1.epub") {
		t.Fatalf("search: %+v %v", items, err)
	}
	if _, err := c.Fetch(context.Background(), cat, items[0].Href); err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if _, err := c.Fetch(context.Background(), cat, "http://evil.example/b/1.epub"); err == nil {
		t.Fatal("another host was followed")
	}
}

func TestOPDS2KeepsOnlyDownloadableEpubs(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/opds":
			_, _ = w.Write([]byte(`{"metadata":{"title":"T"},"links":[{"rel":"search","templated":true,"href":"` + srv.URL + `/cat{?query}&type=search"}]}`))
		case r.URL.Path == "/cat":
			if r.URL.Query().Get("query") != "emma austen" || r.URL.Query().Get("type") != "search" {
				t.Errorf("query %q", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"publications":[
			 {"metadata":{"title":"Emma","author":[{"name":"Jane Austen"}]},"links":[{"rel":"http://opds-spec.org/acquisition/open-access","type":"application/pdf","href":"/book/has?glob_pattern=*pdf"}]},
			 {"metadata":{"title":"Emma (no epub)","author":"Jane Austen"},"links":[{"rel":"http://opds-spec.org/acquisition/open-access","type":"application/pdf","href":"/book/none?glob_pattern=*pdf"}]},
			 {"metadata":{"title":"Emma (borrow)","author":[{"name":"Jane Austen"}]},"links":[{"rel":"http://opds-spec.org/acquisition/borrow","type":"application/opds-publication+json","href":"/loan"}]},
			 {"metadata":{"title":"Emma (audio)","author":[{"name":"Jane Austen"}]},"links":[{"rel":"http://opds-spec.org/acquisition/open-access","type":"application/audiobook+json","href":"/audio"}]},
			 {"metadata":{"title":"Direct epub","author":["Jane Austen"]},"links":[{"rel":"http://opds-spec.org/acquisition/open-access","type":"application/epub+zip","href":"/direct.epub"}]}]}`))
		case r.URL.Path == "/book/has":
			if r.URL.Query().Get("glob_pattern") != "*epub" {
				t.Errorf("the epub was not asked for: %q", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte("PK\x03\x04 epub"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c, cat := New(), Catalog{ID: "x", Name: "T", URL: srv.URL + "/opds"}
	items, err := c.Search(context.Background(), cat, "emma austen")
	if err != nil || len(items) != 2 || items[0].Title != "Emma" || items[0].Author != "Jane Austen" || items[1].Title != "Direct epub" {
		t.Fatalf("items: %+v %v", items, err)
	}
	if _, err := c.Fetch(context.Background(), cat, items[0].Href); err != nil {
		t.Fatalf("fetch: %v", err)
	}
}

func TestSameSiteAllowsSubdomains(t *testing.T) {
	if !sameSite("dn790003.ca.archive.org", "archive.org") || !sameSite("archive.org", "archive.org") || sameSite("evilarchive.org", "archive.org") || sameSite("archive.org.evil.com", "archive.org") {
		t.Fatal("sameSite is wrong")
	}
}
