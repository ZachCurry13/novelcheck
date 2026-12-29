package enrich

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A record that a search or an ISBN gives is only taken when its title can be the book's.
func TestBlurbOfAnotherBook(t *testing.T) {
	long := strings.Repeat("The keeper of the low lighthouse finds what the sea has hidden from her town. ", 2)
	var open, google string // the titles the two sites answer with
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search.json":
			_, _ = io.WriteString(w, `{"docs": [{"key": "/works/1", "title": "`+open+`"}]}`)
		case "/works/1.json":
			_, _ = io.WriteString(w, `{"description": "open: `+long+`"}`)
		default:
			_, _ = io.WriteString(w, `{"items": [{"volumeInfo": {"title": "`+google+`", "description": "google: `+long+`"}}]}`)
		}
	}))
	defer srv.Close()
	c := New("")
	c.OpenLibraryURL, c.GoogleBooksURL = srv.URL, srv.URL
	for _, k := range []struct{ open, google, want string }{
		{"Low Water", "", "open"},
		{"", "", "open"},
		{"A Tale of the Coast", "Low water: a novel", "google"},
		{"A Tale of the Coast", "The Far Shore", "calibre's"},
	} {
		open, google = k.open, k.google
		if got, _ := c.Blurb(t.Context(), "Low Water", "Mara Ellison", "9780141439518", "calibre's own"); !strings.HasPrefix(got, k.want) {
			t.Errorf("%+v: %q", k, got)
		}
	}
}
