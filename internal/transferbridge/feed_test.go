package transferbridge

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const feedXML = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:torznab="http://torznab.com/schemas/2015/feed">
<channel>
  <item>
    <title>Low</title><guid>g1</guid><link>http://x/1.torrent</link><size>100</size>
    <torznab:attr name="seeders" value="3"/>
    <torznab:attr name="peers" value="5"/>
  </item>
  <item>
    <title>High</title><guid>g2</guid><link>http://x/2.torrent</link>
    <torznab:attr name="seeders" value="50"/>
    <torznab:attr name="peers" value="60"/>
    <torznab:attr name="size" value="2048"/>
    <torznab:attr name="magneturl" value="magnet:?xt=urn:btih:abc&amp;dn=High"/>
  </item>
  <item>
    <title>Mid</title><guid>g3</guid><link>http://x/3.torrent</link><size>300</size>
    <torznab:attr name="seeders" value="20"/>
  </item>
</channel>
</rss>`

func TestFeedQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/api" || q.Get("t") != "search" || q.Get("apikey") != "key" ||
			q.Get("q") != "debian iso" || q.Get("cat") != "2000,5000" {
			t.Errorf("unexpected request %s", r.URL)
		}
		w.Write([]byte(feedXML))
	}))
	defer srv.Close()

	items, err := FeedQuery(t.Context(), srv.URL+"/", "key", "debian iso", []int{2000, 5000})
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, it := range items {
		titles = append(titles, it.Title)
	}
	if got := strings.Join(titles, ","); got != "High,Mid,Low" {
		t.Fatalf("order = %s, want High,Mid,Low", got)
	}
	want := FeedItem{Title: "High", GUID: "g2", Link: "http://x/2.torrent", Size: 2048,
		Seeders: 50, Peers: 60, MagnetURL: "magnet:?xt=urn:btih:abc&dn=High"}
	if items[0] != want {
		t.Errorf("item = %+v\nwant   %+v", items[0], want)
	}
	if items[2].Size != 100 || items[2].Peers != 5 {
		t.Errorf("Low item = %+v", items[2])
	}
}

func TestFeedQueryErrors(t *testing.T) {
	cases := map[string]http.HandlerFunc{
		"indexer error": func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`<error code="100" description="Incorrect user credentials"/>`))
		},
		"bad status": func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "nope", http.StatusInternalServerError)
		},
		"bad xml": func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`<rss><channel><item>`))
		},
	}
	for name, h := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(h)
			defer srv.Close()
			_, err := FeedQuery(t.Context(), srv.URL, "secret", "q", nil)
			if err == nil {
				t.Fatal("expected error")
			}
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("error leaks API key: %v", err)
			}
		})
	}
}

func TestFeedQueryTransportErrorHidesKey(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close() // connection refused
	_, err := FeedQuery(t.Context(), srv.URL, "secret", "q", nil)
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("err = %v", err)
	}
}
