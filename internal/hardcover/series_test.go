package hardcover

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A series' books come under their English titles, whichever language the most read edition is in.
func TestSeriesInEnglish(t *testing.T) {
	second := `{"data": {"series": [{"id": 7, "name": "Tidewater: The Lost Logs", "book_series": [
		{"position": 1, "book": {"title": "Salt Letters", "cached_image": {"url": "https://img.example/salt.jpg"}, "english": [{"title": "Tidewater, The Lost Logs: Salt Letters"}], "foreign": [{"title": "Cartas de sal"}]}},
		{"position": 1, "book": {"title": "Salt Letters, a Workbook", "english": [{"title": "Salt Letters, a Workbook"}], "foreign": []}},
		{"position": 2, "book": {"title": "A balsa da noite", "release_date": "2014-03-04", "cached_image": {"url": "https://img.example/balsa.jpg"},
			"english": [{"title": "Night Ferry", "cached_image": {"url": "https://img.example/ferry.jpg"}}, {"title": "The Night Ferry"}], "foreign": [{"title": "Die Nachtfähre"}]}},
		{"position": 3, "book": {"title": "Maré viva", "english": [], "foreign": [{"title": "Maré Viva"}]}},
		{"position": 3, "book": {"title": "Spring Tide", "release_year": 2015, "english": [{"title": "Spring Tide"}], "foreign": []}},
		{"position": 4, "book": {"title": "Verão", "english": [], "foreign": [{"title": "Verão"}]}},
		{"position": 5, "book": {"title": "Marina", "english": [], "foreign": [{"title": "Marina"}], "unmarked": [{"title": "Marina"}]}},
		{"position": 6, "book": {"title": "Low Water", "english": [], "foreign": [{"title": "Niedrigwasser"}]}}]}]}}`
	answer := second
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		switch q := string(raw); {
		case strings.Contains(q, "search("):
			io.WriteString(w, `{"data": {"search": {"ids": ["6", "7"]}}}`)
		case strings.Contains(q, "_in: [7]"):
			io.WriteString(w, answer)
		default:
			io.WriteString(w, `{"data": {"series": [{"id": 6, "name": "The Lost Logs", "book_series": [{"position": 1, "book": {"title": "Another"}}]},
				{"id": 7, "name": "Tidewater: The Lost Logs", "book_series": [{"position": 0, "book": {"title": "All of them"}},
				{"position": 1, "book": {"title": "Salt Letters", "cached_contributors": [{"author": {"name": "Mara Ellison"}}]}},
				{"position": 2, "book": {"title": "A balsa da noite"}}, {"position": 6, "book": {"title": "Low Water"}}]}]}}`)
		}
	}))
	defer srv.Close()
	old := MinGap
	MinGap = 0
	defer func() { MinGap = old }()
	c := &Client{Token: "series", URL: srv.URL}
	ask := func() string {
		t.Helper()
		list, err := c.SeriesBooks(context.Background(), "Tidewater - The Lost Logs", "Mara Ellison")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, e := range list {
			got = append(got, fmt.Sprintf("%g %s (%s)", e.Position, e.Title, strings.Join(e.Foreign, ", ")))
		}
		return strings.Join(got, "; ")
	}
	want := "1 Salt Letters (Cartas de sal); 2 Night Ferry (Die Nachtfähre, A balsa da noite); 3 Spring Tide (Maré Viva); 4  (Verão); 5 Marina (Marina); 6 Low Water (Niedrigwasser)"
	if got := ask(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if list, _ := c.SeriesBooks(context.Background(), "Tidewater: The Lost Logs", ""); len(list) != 6 || list[0].CoverURL != "https://img.example/salt.jpg" ||
		list[1].CoverURL != "https://img.example/ferry.jpg" || list[1].Released != "2014-03-04" || list[2].Year != 2015 {
		t.Errorf("covers and days: %+v", list)
	}
	plain := "1 Salt Letters (); 2 A balsa da noite (); 6 Low Water ()"
	for what, a := range map[string]string{"refused": `{"errors": [{"message": "query is too deep"}]}`, "cut short": strings.Replace(second, `"position": 6`, `"position": 5.5`, 1)} {
		if answer = a; ask() != plain {
			t.Errorf("%s: %s\nwant %s", what, ask(), plain)
		}
	}
}
