package api_test

import (
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// A book on someone's list before its e-book arrived (so no author to match
// on) joins the library copy by itself; ambiguous pairs wait for a person.
func TestSameBooksJoin(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	look, _ := st.EnsureCatalog(store.LookedUpCatalog, "custom")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")

	listed, _ := st.UpsertBook("Cinder", "", "", "") // wished for without an author
	_ = st.AddCopy(look, listed, "lookup:cinder", "list", "")
	admin.do("POST", "/api/queue", map[string]int64{"book_id": listed}, true)
	if _, out := admin.do("POST", "/api/books/"+itoa(listed)+"/wish", map[string]string{}, true); out == nil {
		t.Fatal("wish")
	}
	real, _ := st.UpsertBook("Cinder (The Lunar Chronicles #1)", "Meyer, Marissa", "", "")
	_ = st.AddCopy(cal, real, "/c/cinder.epub", "epub", "7")
	if listed == real {
		t.Fatal("the test needs two separate entries")
	}

	_, out := admin.do("GET", "/api/admin/same-books", nil, false)
	if pairs, _ := out["pairs"].([]any); len(pairs) != 1 {
		t.Fatalf("one pair is offered: %v", out)
	}
	st.TidySame()
	admin.do("PUT", "/api/admin/settings", map[string]string{"scan_delay_seconds": "2"}, true) // any change request, as the app's own tidy is one
	_, out = admin.do("GET", "/api/admin/same-books", nil, false)
	if pairs, _ := out["pairs"].([]any); len(pairs) != 0 {
		t.Fatalf("the clear case is joined: %v", out)
	}
	if _, err := st.BookByID(listed, nil); err == nil && listed != real {
		if _, err2 := st.BookByID(real, nil); err2 == nil {
			t.Fatal("one of the two entries is gone")
		}
	}
	if _, items := admin.doList("GET", "/api/queue"); len(items) != 1 {
		t.Fatalf("the Nightstand entry followed the book: %v", items)
	}

	// two unowned entries stay for a person; "not the same" hides them
	a, _ := st.UpsertBook("Dust", "", "", "")
	b, _ := st.UpsertBook("Dust", "Hugh Howey", "", "")
	_ = st.AddCopy(look, a, "lookup:a", "list", "")
	_ = st.AddCopy(look, b, "lookup:b", "list", "")
	st.TidySame()
	admin.do("PUT", "/api/admin/settings", map[string]string{"scan_delay_seconds": "3"}, true)
	_, out = admin.do("GET", "/api/admin/same-books", nil, false)
	if pairs, _ := out["pairs"].([]any); len(pairs) != 1 {
		t.Fatalf("unowned pairs wait for a person: %v", out)
	}
	if res, _ := admin.do("POST", "/api/admin/same-books/not", map[string]int64{"a": a, "b": b}, true); res.StatusCode != 200 {
		t.Fatal("not the same")
	}
	_, out = admin.do("GET", "/api/admin/same-books", nil, false)
	if pairs, _ := out["pairs"].([]any); len(pairs) != 0 {
		t.Fatalf("hidden for good: %v", out)
	}
}

// A book and its spin-offs are different books. Only the clearest pairs are called "sure"; a
// plain title next to "Title: Subtitle" is offered with its evidence ("check"), two spin-offs
// are never paired, and clear contradictions (another number in the same series, descriptions
// about different things) take a pair off the list.
func TestSameBooksNotSpinoffs(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	look, _ := st.EnsureCatalog(store.LookedUpCatalog, "custom")
	ids := map[string]int64{}
	for _, b := range [][2]string{
		{"I Am Number Four", "Pittacus Lore"},
		{"I Am Number Four: The Lost Files: The Last Days of Lorien", "Pittacus Lore"},
		{"I Am Number Four : The Lost Files Six's Legacy", "Pittacus Lore"},
		{"Avatar, The Last Airbender: The Shadow of Kyoshi", "F. C. Yee"},
		{"Avatar, the Last Airbender", "F. C. Yee"},
		{"The Wide Window", "Lemony Snicket"},
		{"The Wide Window: Or, Disappearance!", "Lemony Snicket"},
	} {
		id, _ := st.UpsertBook(b[0], b[1], "", "")
		_ = st.AddCopy(look, id, "lookup:"+b[0], "list", "")
		ids[b[0]] = id
	}
	pairs := func() []any {
		_, out := admin.do("GET", "/api/admin/same-books?fresh=1", nil, false)
		p, _ := out["pairs"].([]any)
		return p
	}
	conf := func(p any) string { return p.(map[string]any)["confidence"].(string) }
	ps := pairs()
	if len(ps) != 4 { // Wide Window; the plain title with each of its two spin-offs; Avatar with Shadow of Kyoshi
		t.Fatalf("pairs: %d %v", len(ps), ps)
	}
	if conf(ps[0]) != "sure" || ps[0].(map[string]any)["a"].(map[string]any)["title"] != "The Wide Window" {
		t.Fatalf("the sure one comes first: %v", ps[0])
	}
	for _, p := range ps[1:] {
		if conf(p) != "check" {
			t.Fatalf("a subtitle pair with no evidence needs a look: %v", p)
		}
	}
	if len(st.AutoMergeSame()) != 0 {
		t.Fatal("nothing here is in a library, and subtitle pairs are never joined by themselves")
	}
	// Book 1 and book 5 of a series are different books: that pair leaves the list.
	four, five := ids["I Am Number Four"], ids["I Am Number Four: The Lost Files: The Last Days of Lorien"]
	st.DB.MustExec(`UPDATE books SET series = 'Lorien Legacies', series_index = 1 WHERE id = ?`, four)
	st.DB.MustExec(`UPDATE books SET series = 'Lorien Legacies', series_index = 5 WHERE id = ?`, five)
	if got := len(pairs()); got != 3 {
		t.Fatalf("different series numbers settle it: %d pairs", got)
	}
	// Descriptions that say the same thing make a subtitle pair "likely".
	text := "A boy hides on Earth with his guardian from the Mogadorians who destroyed his home planet Lorien and hunt the survivors one by one."
	shadow, plain := ids["Avatar, The Last Airbender: The Shadow of Kyoshi"], ids["Avatar, the Last Airbender"]
	st.DB.MustExec(`UPDATE books SET description = ? WHERE id IN (?, ?)`, text, shadow, plain)
	found := false
	for _, p := range pairs() {
		if p.(map[string]any)["a"].(map[string]any)["id"] == float64(shadow) || p.(map[string]any)["b"].(map[string]any)["id"] == float64(shadow) {
			found = conf(p) == "likely"
		}
	}
	if !found {
		t.Fatal("matching descriptions make the pair likely")
	}
	// Descriptions about different things take the pair off.
	st.DB.MustExec(`UPDATE books SET description = 'Zebras gallop across the Serengeti plains while rival herds migrate toward distant rivers and scarce grazing land.' WHERE id = ?`, plain)
	for _, p := range pairs() {
		if p.(map[string]any)["a"].(map[string]any)["id"] == float64(shadow) {
			t.Fatalf("different descriptions rule it out: %v", p)
		}
	}
}

// "I Am Number Four" (Lorien Legacies #1, a novel) and "Six's Legacy" (The Lost Files #1, a novella)
// both say #1, but of different series, and one calls itself a novella: never "probably the same".
func TestSameBooksNovelAndNovella(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	look, _ := st.EnsureCatalog(store.LookedUpCatalog, "custom")
	novel, _ := st.UpsertBook("I Am Number Four", "Pittacus Lore", "", "")
	novella, _ := st.UpsertBook("I Am Number Four: The Lost Files: Six's Legacy", "Pittacus Lore", "", "")
	for _, id := range []int64{novel, novella} {
		_ = st.AddCopy(look, id, "lookup:"+itoa(id), "list", "")
	}
	st.DB.MustExec(`UPDATE books SET series = 'Lorien Legacies', series_index = 1, description = 'A teenager hides on Earth from the Mogadorians who destroyed his home planet Lorien.' WHERE id = ?`, novel)
	st.DB.MustExec(`UPDATE books SET series = 'Lorien Legacies: The Lost Files', series_index = 1, description = 'This novella tells how Six escaped Lorien before the Mogadorians destroyed the planet, and was trained by her Cepan.' WHERE id = ?`, novella)
	_, out := admin.do("GET", "/api/admin/same-books", nil, false)
	pairs, _ := out["pairs"].([]any)
	if len(pairs) != 1 {
		t.Fatalf("one pair is offered: %v", out)
	}
	p := pairs[0].(map[string]any)
	if p["confidence"] != "check" {
		t.Fatalf("a novel and its novella need a careful look: %v", p["confidence"])
	}
	var texts []string
	for _, r := range p["reasons"].([]any) {
		texts = append(texts, r.(map[string]any)["text"].(string))
	}
	all := strings.Join(texts, " | ")
	if !strings.Contains(all, "different series") || !strings.Contains(all, "novella") || strings.Contains(all, "Same place in the series") {
		t.Fatalf("the evidence names the difference: %s", all)
	}
}

// Joining keeping a chosen entry: the joined book shows that entry's title and details, nothing
// on the Nightstand is lost, and the pair says which it would keep and why.
func TestSameBooksKeepChoice(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	look, _ := st.EnsureCatalog(store.LookedUpCatalog, "custom")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	listed, _ := st.UpsertBook("Cinder", "", "", "") // wished for before the e-book
	_ = st.AddCopy(look, listed, "lookup:cinder", "list", "")
	admin.do("POST", "/api/queue", map[string]int64{"book_id": listed}, true)
	real, _ := st.UpsertBook("Cinder (The Lunar Chronicles #1)", "Meyer, Marissa", "9781250007209", "A cyborg mechanic.")
	_ = st.AddCopy(cal, real, "/c/cinder.epub", "epub", "7")

	_, out := admin.do("GET", "/api/admin/same-books", nil, false)
	pairs, _ := out["pairs"].([]any)
	if len(pairs) != 1 {
		t.Fatalf("one pair: %v", out)
	}
	p := pairs[0].(map[string]any)
	if p["suggest"] == "" || !strings.Contains(p["suggest_why"].(string), "library") {
		t.Fatalf("it suggests the one in the library: %v", p)
	}
	// Keep the entry that has no author: the joined book shows its title.
	if res, _ := admin.do("POST", "/api/admin/same-books/merge", map[string]int64{"a": listed, "b": real, "keep": listed}, true); res.StatusCode != 200 {
		t.Fatalf("merge: %d", res.StatusCode)
	}
	left, _ := st.SamePairs()
	if len(left) != 0 {
		t.Fatalf("joined: %v", left)
	}
	var title, isbn string
	var n int
	st.DB.Get(&title, `SELECT title FROM books WHERE title LIKE 'Cinder%'`)
	st.DB.Get(&isbn, `SELECT isbn FROM books WHERE title LIKE 'Cinder%'`)
	st.DB.Get(&n, `SELECT COUNT(*) FROM books WHERE title LIKE 'Cinder%'`)
	if n != 1 || title != "Cinder" || isbn != "9781250007209" {
		t.Fatalf("one book, named as chosen, keeping the other's details: %d %q %q", n, title, isbn)
	}
	if _, items := admin.doList("GET", "/api/queue"); len(items) != 1 {
		t.Fatalf("the Nightstand entry followed: %v", items)
	}
	var copies int
	st.DB.Get(&copies, `SELECT COUNT(*) FROM catalog_books WHERE path = '/c/cinder.epub'`)
	if copies != 1 {
		t.Fatal("the Calibre copy stays with the joined book")
	}
}

// A series name put in front of a title ("I Am Number Four: The Lost Files: The Last Days of Lorien" and
// "The Last Days of Lorien", one from Hardcover and one from KOReader) is found, and called likely.
func TestSameBooksSeriesNameInFront(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	look, _ := st.EnsureCatalog(store.LookedUpCatalog, "custom")
	for _, b := range [][2]string{
		{"I Am Number Four: The Lost Files: The Last Days of Lorien", "Pittacus Lore"},
		{"The Last Days of Lorien", "Pittacus Lore"},
		{"I Am Number Four : The Lost Files Six's Legacy", "Pittacus Lore"},
	} {
		id, _ := st.UpsertBook(b[0], b[1], "", "")
		_ = st.AddCopy(look, id, "lookup:"+b[0], "list", "")
	}
	_, out := admin.do("GET", "/api/admin/same-books", nil, false)
	pairs, _ := out["pairs"].([]any)
	if len(pairs) != 1 {
		t.Fatalf("only the two Last Days entries are the same book: %v", out)
	}
	if c := pairs[0].(map[string]any)["confidence"]; c != "likely" {
		t.Fatalf("the whole shorter title at the end of the longer, same author: %v", c)
	}
}

// Entries named after files on an e-reader ("Glass Harbor, The" by "Mara Ellison (4006)") are the library's book: they wait for
// a person's yes, and joining them loses nothing: the Nightstand, a star rating, the reading log and the e-reader's own list
// follow, and the next entry with such a name is the library's book from the start.
func TestSameBooksNamedAfterFiles(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	u, _ := st.UserByName("admin")
	look, _ := st.EnsureCatalog(store.LookedUpCatalog, "custom")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	real, _ := st.UpsertBook("The Glass Harbor", "Mara Ellison", "", "")
	_ = st.AddCopy(cal, real, "/c/harbor.epub", "epub", "7")
	st.DB.MustExec(`UPDATE books SET series = 'Tidewater Chronicles', series_index = 1 WHERE id = ?`, real)
	var loose []int64
	for _, b := range [][2]string{{"Glass Harbor, The", "Mara Ellison (4006)"}, {"Mara Ellison", "The Glass Harbor"}} { // as older versions made them
		id, _ := st.UpsertBook(b[0], b[1], "", "")
		_ = st.AddCopy(look, id, "lookup:"+b[0], "list", "")
		loose = append(loose, id)
	}
	_ = st.Enqueue(u.ID, loose[0])
	st.DB.MustExec(`INSERT INTO user_ratings (user_id, book_id, stars) VALUES (?, ?, 4)`, u.ID, loose[0])
	st.AddReadingMark(u.ID, store.ReadingMark{BookID: loose[1], Device: "Reader", Pct: 0.4, At: 1700000000})
	if _, err := st.SaveDeviceBooks(u.ID, "Reader", []store.DeviceBook{{Filename: "Glass Harbor, The - Mara Ellison (4006).epub", Title: "Glass Harbor, The", Author: "Mara Ellison (4006)"}}); err != nil {
		t.Fatal(err)
	}
	st.TidySame()
	_, out := admin.do("GET", "/api/admin/same-books", nil, false)
	pairs, _ := out["pairs"].([]any)
	if len(pairs) != 2 {
		t.Fatalf("both wait for a person: %v", out)
	}
	for _, id := range loose {
		if res, out := admin.do("POST", "/api/admin/same-books/merge", map[string]int64{"a": id, "b": real, "keep": real}, true); res.StatusCode != 200 || out["id"] != float64(real) {
			t.Fatalf("joined: %d %v", res.StatusCode, out)
		}
	}
	for what, q := range map[string]string{
		"on the Nightstand":  `SELECT COUNT(*) FROM queue_items WHERE book_id = ?`,
		"rated":              `SELECT COUNT(*) FROM user_ratings WHERE book_id = ?`,
		"in the reading log": `SELECT COUNT(*) FROM reading_marks WHERE book_id = ?`,
		"on the e-reader":    `SELECT COUNT(*) FROM device_books WHERE book_id = ?`,
		"under its own name": `SELECT COUNT(*) FROM books WHERE title = 'The Glass Harbor' AND id = ?`,
	} {
		var n int
		if err := st.DB.Get(&n, q, real); err != nil || n != 1 {
			t.Errorf("%s: %d (%v)", what, n, err)
		}
	}
	for _, ref := range []store.MatchRef{{Filename: "Tidewater-Chronicles-1---The-Glass-Harbor.epub"}, {Title: "Tidewater Chronicles 1", Authors: "Ellison, Mara (9)"}} {
		if id, err := st.AddDeviceBook(u.ID, ref); id != real || err != nil {
			t.Errorf("%+v is the library's book: %d (%v)", ref, id, err)
		}
	}
	if id, _ := st.AddDeviceBook(u.ID, store.MatchRef{Filename: "Mara Ellison - Winter Light (12).epub", Title: "Mara Ellison", Authors: "Winter Light"}); id != real {
		if b, _ := st.BookByID(id, nil); b == nil || b.Title != "Winter Light" || b.Author != "Mara Ellison" {
			t.Errorf("a new book gets its title and author the right way round: %+v", b)
		}
	} else {
		t.Error("another book by the same author is not the library's book")
	}
}
