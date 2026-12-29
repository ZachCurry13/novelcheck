package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestSetNames(t *testing.T) {
	for title, want := range map[string][]string{
		"Tidewater: The Complete Series (Mara Ellison Bundles)": {"Tidewater", "Tidewater Series"},
		"The Tidewater Series: Books 1-3 : An Epic Adventure":   {"The Tidewater", "Tidewater", "The Tidewater Series"},
		"The Harbor Lights Collection, Books 1–3":               {"The Harbor Lights", "Harbor Lights", "The Harbor Lights Series"},
		"Low Water 8-Book Collection Set (Book 1 to Book 8)":    {"Low Water", "Low Water Series"},
		"The Complete Iron Quay Trilogy":                        {"Iron Quay", "Iron Quay Series"},
		"The Queen & The Pilot: A Harbor Romance Boxed Set":     {"The Queen & The Pilot: A Harbor Romance", "The Queen & The Pilot", "Queen & The Pilot", "The Queen & The Pilot Series"},
		"Box Set": nil,
	} {
		if got := setNames(title, ""); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", title, got, want)
		}
	}
	if got := setNames("Quay Collection 7 Books Set", "The Iron Quay"); got[0] != "The Iron Quay" {
		t.Errorf("the set's own series comes first: %q", got)
	}
	if got := setNames("Tidewater: The Complete Series", "Mara Ellison Bundle"); got[0] != "Tidewater" {
		t.Errorf("a series of bundles is not the books': %q", got)
	}
	for title, want := range map[string][2]int{"Quay Books 4-6": {4, 6}, "Quay (Book 1 to Book 8)": {1, 8}, "Quay Trilogy": {0, 0}} {
		if a, b := boxRange(title); a != want[0] || b != want[1] {
			t.Errorf("%q: %d to %d", title, a, b)
		}
	}
}

// harborSeries is a stand-in for Hardcover that knows the series "Tidewater", with a prequel and five books, by Mara Ellison.
func harborSeries(t *testing.T) {
	t.Helper()
	hc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, _ := io.ReadAll(r.Body)
		if strings.Contains(string(q), "search(") {
			ids := `[]`
			if strings.Contains(string(q), "Tidewater") {
				ids = `["7"]`
			}
			fmt.Fprint(w, `{"data":{"search":{"ids":`+ids+`}}}`)
			return
		}
		if strings.Contains(string(q), "editions(") {
			fmt.Fprint(w, `{"data":{"editions":[{"book_id":6,"title":"Winterlicht","language":{"code3":"ger"}}]}}`)
			return
		}
		var books []string
		for n, title := range map[string]string{"0.5": "A Tide Before", "1": "Tidewater", "2": "The Far Shore", "3": "Low Water", "4": "The Iron Quay", "5": "Harbor Lights"} {
			books = append(books, `{"position":`+n+`,"book":{"title":"`+title+`","cached_contributors":[{"author":{"name":"Mara Ellison"}}]}}`)
		}
		books = append(books, `{"position":6,"book":{"id":6,"title":"Winterlicht"}}`) // not in English
		slices.Sort(books)
		fmt.Fprint(w, `{"data":{"series":[{"name":"Tidewater","book_series":[`+strings.Join(books, ",")+`]}]}}`)
	}))
	t.Cleanup(hc.Close)
	SetHardcoverURL(hc.URL)
	t.Cleanup(func() { SetHardcoverURL("") })
}

func setServer(t *testing.T) (*Server, func(title string) int64) {
	t.Helper()
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	st := store.New(d)
	u, err := st.CreateUser("reader", "x", "admin")
	if err != nil {
		t.Fatal(err)
	}
	_ = st.SetHardcoverToken(u.ID, "tok")
	cat, _ := st.EnsureCatalog("A Kindle", "drive")
	return &Server{Store: st}, func(title string) int64 {
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_ = st.AddCopy(cat, id, title, "", title)
		return id
	}
}

// A set the library has no file of is looked up in Hardcover's list of its series. One whose title counts its books is split by
// itself, under their own numbers; any other is filled in for a person to confirm.
func TestASetWithoutAFileIsLookedUpInItsSeries(t *testing.T) {
	harborSeries(t)
	s, add := setServer(t)
	whole, part := add("Tidewater: The Complete Series"), add("Tidewater Books 2-4")
	if n := s.boxOnce(context.Background(), 4); n != 1 {
		t.Fatalf("split by itself: %d", n)
	}
	list, _ := s.Store.BoxSets()
	for _, b := range list {
		var got []string
		for _, e := range append(b.Members, b.Proposal...) {
			got = append(got, fmt.Sprintf("%g %s", e.Number, e.Title))
		}
		switch {
		case b.BookID == whole && (b.State != "found" || strings.Join(got, ", ") != "0.5 A Tide Before, 1 Tidewater, 2 The Far Shore, 3 Low Water, 4 The Iron Quay, 5 Harbor Lights"),
			b.BookID == part && (b.State != "split" || strings.Join(got, ", ") != "1 The Far Shore, 2 Low Water, 3 The Iron Quay"):
			t.Errorf("%s (%s): %q", b.Title, b.State, got)
		}
	}
	if b, err := s.Store.BookByID(s.Store.MatchBook("The Iron Quay", "Mara Ellison"), nil); err != nil || b.Series != "Tidewater" || b.SeriesIndex != 4 {
		t.Fatalf("its place in the series: %+v %v", b, err)
	}
}

// Sets that lost the books they were split into are put back in line, once. A set that has them all is left alone.
func TestSetsThatLostTheirBooksComeBack(t *testing.T) {
	harborSeries(t)
	s, add := setServer(t)
	lost, whole := add("Tidewater Books 2-4"), add("Quay Trilogy")
	_, _ = s.Store.FindBoxSets()
	books := func(titles ...string) (out []store.BoxEntry) {
		for i, t := range titles {
			out = append(out, store.BoxEntry{Title: t, Number: float64(i + 1)})
		}
		return out
	}
	for id, b := range map[int64][]store.BoxEntry{lost: books("One Shore", "Two Shores", "Three Shores"), whole: books("One Quay", "Two Quays", "Three Quays")} {
		if _, err := s.Store.SplitBox(id, b, "test"); err != nil {
			t.Fatal(err)
		}
	}
	s.Store.DB.MustExec(`DELETE FROM books WHERE title LIKE '%Shores'`) // what the clean-ups did
	s.reopenLostSets()
	if a, b := s.Store.BoxState(lost), s.Store.BoxState(whole); a != "found" || b != "split" {
		t.Fatalf("the one that lost books: %s, the whole one: %s", a, b)
	}
	if n := s.boxOnce(context.Background(), 4); n != 1 || s.Store.BoxState(lost) != "split" {
		t.Fatalf("it is split anew by itself: %d %s", n, s.Store.BoxState(lost))
	}
	s.Store.DB.MustExec(`DELETE FROM books WHERE title LIKE '%Quays'`)
	if s.reopenLostSets(); s.Store.BoxState(whole) != "split" {
		t.Fatal("only once: a person may have left books out on purpose")
	}
}
