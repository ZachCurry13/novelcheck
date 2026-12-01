package freebooks

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFindAndFetch(t *testing.T) {
	hits := 0
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/books/"):
			hits++
			_, _ = w.Write([]byte(`{"results":[
				{"id":1,"title":"Frankenstein Unbound","authors":[{"name":"Aldiss, Brian"}],"formats":{"application/epub+zip":"` + srv.URL + `/f1.epub"}},
				{"id":84,"title":"Frankenstein; Or, The Modern Prometheus","authors":[{"name":"Shelley, Mary Wollstonecraft"}],"formats":{"application/epub+zip":"` + srv.URL + `/f84.epub"}}]}`))
		case r.URL.Path == "/f84.epub":
			_, _ = w.Write([]byte("PK\x03\x04 pretend epub"))
		default:
			_, _ = w.Write([]byte("<html>not a book"))
		}
	}))
	defer srv.Close()
	c := New()
	c.Base, c.Mirror, c.OL = srv.URL, "http://127.0.0.1:1", "http://127.0.0.1:1" // no test reaches the real mirror
	m, ok := c.Find(context.Background(), "Frankenstein", "Mary Shelley")
	if !ok || m.ID != 84 || m.Author != "Shelley, Mary Wollstonecraft" {
		t.Fatalf("find: %+v %v", m, ok)
	}
	if _, ok := c.Find(context.Background(), "Frankenstein", "Mary Shelley"); !ok || hits != 1 {
		t.Fatalf("an answer is kept: hits %d", hits)
	}
	if _, ok := c.Find(context.Background(), "Frankenstein", "Stephen King"); ok {
		t.Fatal("the author has to agree")
	}
	if _, ok := c.Find(context.Background(), "Fr", ""); ok {
		t.Fatal("a very short title is not searched")
	}
	data, err := c.Fetch(context.Background(), m)
	if err != nil || !strings.HasPrefix(string(data), "PK") {
		t.Fatalf("fetch: %v", err)
	}
	if _, err := c.Fetch(context.Background(), Match{EPUB: srv.URL + "/other"}); err == nil {
		t.Fatal("not an e-book is refused")
	}
}

// After a failure nothing waits for the service again for a while, and Cached never goes to the network.
func TestFailureBacksOff(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		http.Error(w, "down", 500)
	}))
	defer srv.Close()
	c := New()
	c.Base, c.Mirror, c.OL = srv.URL, "http://127.0.0.1:1", "http://127.0.0.1:1" // no test reaches the real mirror
	if _, _, known := c.Cached("Frankenstein", "Mary Shelley"); known {
		t.Fatal("nothing is known yet")
	}
	c.Find(context.Background(), "Frankenstein", "Mary Shelley")
	first := hits
	c.Find(context.Background(), "Emma", "Jane Austen")
	if first == 0 || hits != first {
		t.Fatalf("a second look went to the network: %d then %d", first, hits)
	}
	if _, err := c.List(context.Background(), "", "Classics", 1); err == nil || hits != first {
		t.Fatalf("a list waited for the service again: %v, hits %d", err, hits)
	}
	if c.Status() == "" {
		t.Fatal("the failure should be remembered for the bug log")
	}
}

func TestListShowsOnlyEpubBooks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("topic") != "science fiction" || r.URL.Query().Get("page") != "2" {
			t.Errorf("query: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"next":"x","results":[
			{"id":1,"title":"A","authors":[{"name":"Shelley, Mary"}],"download_count":5,"formats":{"application/epub+zip":"u"}},
			{"id":2,"title":"B","authors":[],"formats":{"text/html":"h"}}]}`))
	}))
	defer srv.Close()
	c := New()
	c.Base, c.Mirror, c.OL = srv.URL, "http://127.0.0.1:1", "http://127.0.0.1:1" // no test reaches the real mirror
	p, err := c.List(context.Background(), "", "science fiction", 2)
	if err != nil || !p.More || len(p.Items) != 1 || p.Items[0].Author != "Mary Shelley" {
		t.Fatalf("%+v %v", p, err)
	}
}

// With the search service down, the mirror's catalog answers and the book comes from the mirror.
func TestMirrorAnswersWhenTheSearchServiceIsDown(t *testing.T) {
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write([]byte("\ufeffText#,Type,Issued,Title,Language,Authors,Subjects,LoCC,Bookshelves\n" +
		"84,Text,1993-10-01,\"Frankenstein; Or, The Modern Prometheus\",en,\"Shelley, Mary Wollstonecraft, 1797-1851\",Science fiction,PR,Gothic Fiction\n" +
		"85,Text,1993-10-01,Le Roi,fr,\"Hugo, Victor, 1802-1885\",x,x,x\n" +
		"158,Text,1994-01-01,Emma,en,\"Austen, Jane, 1775-1817\",Love stories,PR,Best Books Ever Listings\n"))
	_ = zw.Close()
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "pg_catalog.csv.gz"):
			_, _ = w.Write(gz.Bytes())
		case strings.HasSuffix(r.URL.Path, "/pg84.epub"):
			_, _ = w.Write([]byte("PK\x03\x04 epub from the mirror"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer mirror.Close()
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "down", 503) }))
	defer down.Close()
	c := New()
	c.Base, c.Mirror, c.OL = down.URL, mirror.URL, "http://127.0.0.1:1"
	m, ok := c.Find(context.Background(), "Frankenstein", "Mary Shelley")
	if !ok || m.ID != 84 || !strings.HasSuffix(m.EPUB, "/pg84.epub") {
		t.Fatalf("find through the mirror: %+v %v", m, ok)
	}
	if data, err := c.Fetch(context.Background(), m); err != nil || !strings.Contains(string(data), "mirror") {
		t.Fatalf("fetch: %v", err)
	}
	p, err := c.List(context.Background(), "emma", "", 1)
	if err != nil || len(p.Items) != 1 || p.Items[0].Author != "Jane Austen" && p.Items[0].Author != "Austen, Jane" {
		t.Fatalf("list through the mirror: %+v %v", p, err)
	}
	p, err = c.List(context.Background(), "", "gothic fiction", 1)
	if err != nil || len(p.Items) != 1 || p.Items[0].ID != 84 {
		t.Fatalf("a subject through the mirror: %+v %v", p, err)
	}
}

// Open Library is the quick stand-in: it names the Project Gutenberg number, and the book comes from the mirror.
func TestOpenLibraryStandsIn(t *testing.T) {
	ol := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"docs":[{"title":"Pride and Prejudice","author_name":["Jane Austen"],"id_project_gutenberg":["1342","42671"]},
			{"title":"Emma","author_name":["Jane Austen"],"id_project_gutenberg":["158"]},{"title":"Emma","author_name":["Someone Else"],"id_project_gutenberg":["9"]}]}`))
	}))
	defer ol.Close()
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "down", 503) }))
	defer down.Close()
	c := New()
	c.Base, c.OL, c.Mirror = down.URL, ol.URL, down.URL
	m, ok := c.Find(context.Background(), "Emma", "Jane Austen")
	if !ok || m.ID != 158 || !strings.HasSuffix(m.EPUB, "/cache/epub/158/pg158.epub") {
		t.Fatalf("find through Open Library: %+v %v", m, ok)
	}
	p, err := c.List(context.Background(), "austen", "", 1)
	if err != nil || len(p.Items) != 3 || p.Items[0].ID != 1342 {
		t.Fatalf("list through Open Library: %+v %v", p, err)
	}
}

// A subject is asked of Open Library as "subject X with a Project Gutenberg number"; a search with no match is an empty list, not a failure.
func TestOpenLibrarySubjectAndEmptySearch(t *testing.T) {
	ol := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if strings.Contains(q, `subject:"Mystery"`) && strings.Contains(q, "id_project_gutenberg") {
			_, _ = w.Write([]byte(`{"numFound":100,"docs":[{"title":"A Study in Scarlet","author_name":["Arthur Conan Doyle"],"id_project_gutenberg":["244"]},{"title":"No number","author_name":["X"]}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"numFound":0,"docs":[]}`))
	}))
	defer ol.Close()
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "down", 503) }))
	defer down.Close()
	c := New()
	c.Base, c.OL, c.Mirror = down.URL, ol.URL, down.URL
	p, err := c.List(context.Background(), "", "Mystery", 1)
	if err != nil || len(p.Items) != 1 || p.Items[0].ID != 244 || !p.More {
		t.Fatalf("subject: %+v %v", p, err)
	}
	p, err = c.List(context.Background(), "the grinch", "", 1)
	if err != nil || len(p.Items) != 0 {
		t.Fatalf("an empty search should be an empty list: %+v %v", p, err)
	}
}
