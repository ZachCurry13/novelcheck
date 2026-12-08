package discover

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

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// fakeSources serves Hardcover (the token "good" works) and Open Library.
func fakeSources(t *testing.T) *httptest.Server {
	t.Helper()
	book := func(id int, title, genre string, year int) map[string]any {
		return map[string]any{"id": id, "title": title, "release_year": year, "description": "A story.",
			"cached_tags":   map[string]any{"Genre": []map[string]string{{"tag": genre}}},
			"cached_image":  map[string]string{"url": "https://assets.hardcover.app/x.jpg"},
			"contributions": []map[string]any{{"author": map[string]string{"name": "Author " + title}}}}
	}
	now := time.Now().Year()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/hc":
			raw, _ := io.ReadAll(r.Body)
			if r.Header.Get("Authorization") != "Bearer good" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			data := map[string]any{}
			switch q := string(raw); {
			case strings.Contains(q, "duration: month"):
				data["books_trending"] = map[string]any{"ids": []int{2, 1}}
			case strings.Contains(q, "duration: one_year"):
				data["books_trending"] = map[string]any{"ids": []int{3, 4, 5, 1}}
			default: // the books query answers in its own order
				all := []map[string]any{book(1, "Old Hit", "Fantasy", 2001), book(2, "Fresh", "Romance", now), book(3, "Facts", "Nonfiction", 2010),
					book(4, "Teen One", "Young Adult", 2012), book(5, "Kid One", "Children's", 2013)}
				found := []map[string]any{}
				for _, b := range all {
					if strings.Contains(q, fmt.Sprintf("_in: [%d,", b["id"])) || strings.Contains(q, fmt.Sprintf(" %d,", b["id"])) || strings.Contains(q, fmt.Sprintf(" %d]", b["id"])) {
						found = append(found, b)
					}
				}
				data["books"] = found
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
		case strings.HasPrefix(r.URL.Path, "/ol/subjects/"):
			subject := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/ol/subjects/"), ".json")
			_ = json.NewEncoder(w).Encode(map[string]any{"works": []map[string]any{
				{"key": "/works/OL1W", "title": "Old " + subject, "authors": []map[string]string{{"name": "Ann Author"}}, "cover_id": 42}}})
		case r.URL.Path == "/ol/trending/weekly.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"works": []map[string]any{
				{"key": "/works/OL2W", "title": "Trendy", "author_name": []string{"Tia Trend"}, "language": []string{"eng"}},
				{"key": "/works/OL3W", "title": "O Livro", "author_name": []string{"Rui"}, "language": []string{"por"}}}})
		default:
			http.NotFound(w, r)
		}
	}))
}

func newService(t *testing.T, srv *httptest.Server, token string) (*Service, *[]int64) {
	t.Helper()
	d, err := db.OpenDSN("file:" + t.Name() + "?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	var queued []int64
	s := New(store.New(d), func(ids ...int64) { queued = append(queued, ids...) })
	s.Client.HardcoverURL, s.Client.OpenLibraryURL = srv.URL+"/hc", srv.URL+"/ol"
	if token != "" {
		if _, err := d.Exec(`INSERT INTO users (username, password_hash, role, hardcover_token) VALUES ('p', 'x', 'admin', ?)`, token); err != nil {
			t.Fatal(err)
		}
	}
	return s, &queued
}

func rowsOf(t *testing.T, s *Service) string {
	t.Helper()
	items, _ := s.Store.DiscoverItems(nil)
	rows, _ := Compose(items, nil, nil, nil, false)
	var out []string
	for _, r := range rows {
		var titles []string
		for _, b := range r.Books {
			titles = append(titles, b.Title)
		}
		out = append(out, r.Key+":"+strings.Join(titles, "+"))
	}
	return strings.Join(out, ", ")
}

func TestRefreshFromHardcover(t *testing.T) {
	hardcover.MinGap = 0
	srv := fakeSources(t)
	defer srv.Close()
	s, queued := newService(t, srv, "good")
	_ = s.Store.SetSetting(store.KeyDiscoverDaily, "4")
	if summary, err := s.Refresh(context.Background()); err != nil || len(*queued) != 4 || s.Due(timeNow()) {
		t.Fatalf("%q %v, queued %v", summary, err, *queued)
	}
	want := "popular:Fresh+Old Hit, new:Fresh, nonfiction:Facts, teen:Teen One+Old young_adult_fiction, kids:Kid One+Old juvenile_fiction, classics:Old classics"
	if got := rowsOf(t, s); got != want {
		t.Fatalf("rows:\n%s\nwant\n%s", got, want)
	}
	items, _ := s.Store.DiscoverItems(nil)
	for _, b := range items {
		if b.Title == "Fresh" && s.Store.DiscoverCoverURL(b.ID) != "https://assets.hardcover.app/x.jpg" {
			t.Fatal("no cover")
		}
	}
	// Hardcover stops answering: the lists just fetched stay up; once they are old they go.
	s.Client.HardcoverURL = srv.URL + "/gone"
	if summary, _ := s.Refresh(context.Background()); !strings.Contains(summary, "Problems") || rowsOf(t, s) != want {
		t.Fatalf("kept: %q %s", summary, rowsOf(t, s))
	}
	_ = s.Store.SetSetting(keyHCFetched, time.Now().Add(-15*24*time.Hour).UTC().Format(time.RFC3339))
	_, _ = s.Refresh(context.Background())
	if got := rowsOf(t, s); strings.Contains(got, "Fresh") || !strings.HasPrefix(got, "popular:Trendy") {
		t.Fatalf("old lists left up: %s", got)
	}
}

func TestRefreshWithoutHardcover(t *testing.T) {
	srv := fakeSources(t)
	defer srv.Close()
	s, _ := newService(t, srv, "")
	if _, err := s.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := rowsOf(t, s); got != "popular:Trendy, teen:Old young_adult_fiction, kids:Old juvenile_fiction, classics:Old classics" {
		t.Fatalf("fallback rows: %s", got)
	}
}

func TestKidsSeeTheirRowsFirst(t *testing.T) {
	book := func(list string, id int64) store.DiscoverBook {
		return store.DiscoverBook{Book: store.Book{ID: id}, List: list}
	}
	items := []store.DiscoverBook{book(listPopular, 1), book(listTeen, 2), book(listKids, 3), book(listClassics, 4)}
	order := func(u *store.User) string {
		var keys []string
		rows, _ := Compose(items, nil, nil, u, false)
		for _, r := range rows {
			keys = append(keys, r.Key)
		}
		return strings.Join(keys, ",")
	}
	if got := order(nil); got != "popular,teen,kids,classics" {
		t.Fatalf("adults: %s", got)
	}
	if got := order(&store.User{Role: store.RoleRestricted, AgeLevel: 2}); got != "kids,teen,classics,popular" {
		t.Fatalf("middle grade: %s", got)
	}
}

func timeNow() time.Time { return time.Now() }

func TestOwnedBooksLeftOutOfTheLists(t *testing.T) {
	book := func(list string, id int64, owned bool) store.DiscoverBook {
		return store.DiscoverBook{Book: store.Book{ID: id}, List: list, Owned: owned}
	}
	items := []store.DiscoverBook{book(listPopular, 1, true), book(listPopular, 2, false), book(listClassics, 3, true), book(listClassics, 1, true)}
	family := []store.DiscoverBook{book("family", 1, true)}
	rows, owned := Compose(items, nil, family, nil, false)
	keys := []string{}
	for _, r := range rows {
		keys = append(keys, fmt.Sprintf("%s:%d", r.Key, len(r.Books)))
	}
	// Book 1 is on two lists but counts once; the family's own row keeps it.
	if strings.Join(keys, ",") != "popular:1,family:1" || owned != 2 {
		t.Fatalf("rows %v, owned %d", keys, owned)
	}
	if rows, owned = Compose(items, nil, family, nil, true); len(rows) != 3 || owned != 0 {
		t.Fatalf("with owned: %d rows, %d", len(rows), owned)
	}
}
