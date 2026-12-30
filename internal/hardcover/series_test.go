package hardcover

import (
	"context"
	"errors"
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
		{"position": 1, "book": {"id": 11, "title": "Salt Letters", "cached_image": {"url": "https://img.example/salt.jpg"}}},
		{"position": 1, "book": {"id": 12, "title": "Salt Letters, a Workbook"}},
		{"position": 2, "book": {"id": 21, "title": "A balsa da noite", "release_date": "2014-03-04", "cached_image": {"url": "https://img.example/balsa.jpg"}}},
		{"position": 3, "book": {"id": 31, "title": "Maré viva"}},
		{"position": 3, "book": {"id": 32, "title": "Spring Tide", "release_year": 2015}},
		{"position": 4, "book": {"id": 41, "title": "Verão"}},
		{"position": 4.5, "book": {"id": 45, "title": "Porto de papel"}},
		{"position": 5, "book": {"id": 51, "title": "Marina"}},
		{"position": 6, "book": {"id": 61, "title": "Low Water"}}]}]}}`
	const eng, por, ger = `, "language": {"code3": "eng"}}`, `, "language": {"code3": "por"}}`, `, "language": {"code3": "ger"}}`
	editions := `{"data": {"editions": [{"book_id": 11, "title": "Tidewater, The Lost Logs: Salt Letters"` + eng + `, {"book_id": 11, "title": "Cartas de sal"` + por + `,
		{"book_id": 12, "title": "Salt Letters, a Workbook"` + eng + `, {"book_id": 21, "title": "Night Ferry", "cached_image": {"url": "https://img.example/ferry.jpg"}` + eng + `,
		{"book_id": 21, "title": "The Night Ferry"` + eng + `, {"book_id": 21, "title": "Die Nachtfähre"` + ger + `, {"book_id": 31, "title": "Maré Viva"` + por + `,
		{"book_id": 32, "title": "Spring Tide"` + eng + `, {"book_id": 41, "title": "Verão"` + por + `, {"book_id": 41, "title": "Verão "` + ger + `,
		{"book_id": 45, "title": "Porto de papel"` + por + `, {"book_id": 45, "title": "Papierhafen"` + ger + `,
		{"book_id": 45, "title": "Papierhafen", "language": null}, {"book_id": 45, "title": "The Paper Harbor", "language": null}, {"book_id": 51, "title": "Marina"` + por + `,
		{"book_id": 51, "title": "Marina", "language": null}, {"book_id": 61, "title": " "` + eng + `, {"book_id": 61, "title": "Niedrigwasser"` + ger + `]}}`
	languages := editions
	answer := second
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		switch q := string(raw); {
		case strings.Contains(q, "search("):
			io.WriteString(w, `{"data": {"search": {"ids": ["6", "7"]}}}`)
		case strings.Contains(q, "editions("):
			if !strings.Contains(q, "_in: [11, 12, 21, 31, 32, 41, 45, 51, 61]") && !strings.Contains(q, "_in: [11, 21, 61]") {
				t.Errorf("asked for other books: %s", q)
			}
			io.WriteString(w, languages)
		case strings.Contains(q, "_in: [7]"):
			io.WriteString(w, answer)
		default:
			io.WriteString(w, `{"data": {"series": [{"id": 6, "name": "The Lost Logs", "book_series": [{"position": 1, "book": {"title": "Another"}}]},
				{"id": 7, "name": "Tidewater: The Lost Logs", "book_series": [{"position": 0, "book": {"title": "All of them"}},
				{"position": 1, "book": {"id": 11, "title": "Salt Letters", "cached_contributors": [{"author": {"name": "Mara Ellison"}}]}},
				{"position": 2, "book": {"id": 21, "title": "A balsa da noite"}}, {"position": 6, "book": {"id": 61, "title": "Low Water"}}]}]}}`)
		}
	}))
	defer srv.Close()
	old := MinGap
	MinGap = 0
	defer func() { MinGap = old }()
	c := &Client{Token: "series", URL: srv.URL}
	var refused bool
	ask := func() string {
		t.Helper()
		list, err := c.SeriesBooks(context.Background(), "Tidewater - The Lost Logs", "Mara Ellison")
		if refused = errors.Is(err, ErrLanguages); err != nil && !refused {
			t.Fatal(err)
		}
		var got []string
		for _, e := range list {
			got = append(got, fmt.Sprintf("%g %s (%s)", e.Position, e.Title, strings.Join(e.Foreign, ", ")))
		}
		return strings.Join(got, "; ")
	}
	want := "1 Salt Letters (Cartas de sal); 2 Night Ferry (Die Nachtfähre, A balsa da noite); 3 Spring Tide (Maré Viva); 4  (Verão, Verão); 4.5 The Paper Harbor (Porto de papel, Papierhafen); 5 Marina (Marina); 6 Low Water (Niedrigwasser)"
	if got := ask(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if list, _ := c.SeriesBooks(context.Background(), "Tidewater: The Lost Logs", ""); len(list) != 7 || list[0].CoverURL != "https://img.example/salt.jpg" ||
		list[1].CoverURL != "https://img.example/ferry.jpg" || list[1].Released != "2014-03-04" || list[2].Year != 2015 {
		t.Errorf("covers and days: %+v", list)
	}
	const no = `{"errors": [{"message": "query is too deep"}]}`
	const short = "1 Salt Letters (Cartas de sal); 2 Night Ferry (Die Nachtfähre, A balsa da noite); 6 Low Water (Niedrigwasser)"
	const plain = "1 Salt Letters (); 2 A balsa da noite (); 6 Low Water ()"
	for _, x := range []struct {
		what, books, editions, want string
		refused                     bool
	}{
		{"all of it", second, editions, want, false},
		{"cut short", strings.Replace(second, `"position": 6`, `"position": 5.5`, 1), editions, short, false},
		{"the books refused", no, editions, plain, true},
		{"the languages refused", second, no, "1 Salt Letters (); 2 A balsa da noite (); 3 Maré viva (); 4 Verão (); 4.5 Porto de papel (); 5 Marina (); 6 Low Water ()", true},
	} {
		answer, languages = x.books, x.editions
		if got := ask(); got != x.want || refused != x.refused {
			t.Errorf("%s: %s, refused %v\nwant %s, %v", x.what, got, refused, x.want, x.refused)
		}
	}
}

// The editions are asked for 20 books at a time: much read books have hundreds of them, and an answer holds no more than 1,000.
func TestLanguagesInParts(t *testing.T) {
	var asked []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_, ids, _ := strings.Cut(string(raw), "_in: [")
		ids, _, _ = strings.Cut(ids, "]")
		asked = append(asked, len(strings.Split(ids, ",")))
		io.WriteString(w, `{"data": {"editions": [{"book_id": 44, "title": "Low Water"}]}}`)
	}))
	defer srv.Close()
	old := MinGap
	MinGap = 0
	defer func() { MinGap = old }()
	rows := make([]seriesRow, 45)
	for i := range rows {
		rows[i].Book.ID = i
	}
	if err := (&Client{Token: "parts", URL: srv.URL}).languages(context.Background(), rows); err != nil || fmt.Sprint(asked) != "[20 20 5]" || len(rows[44].unmarked) != 1 {
		t.Errorf("%v, asked for %v books, the last one has %v", err, asked, rows[44].unmarked)
	}
}
