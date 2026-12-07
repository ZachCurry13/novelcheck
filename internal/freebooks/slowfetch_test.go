package freebooks

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A slow mirror: the book arrives after longer than a search may take, and the download still succeeds.
func TestSlowDownloadOutlastsSearchTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("PK"))
		w.(http.Flusher).Flush()
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte("the rest of the book"))
	}))
	defer srv.Close()
	c := &Client{HTTP: &http.Client{Timeout: 100 * time.Millisecond}, cache: map[string]cached{}}
	data, err := c.Fetch(context.Background(), Match{EPUB: srv.URL + "/b.epub"})
	if err != nil || string(data) != "PKthe rest of the book" {
		t.Fatalf("%q %v", data, err)
	}
}
