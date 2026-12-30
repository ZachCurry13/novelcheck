package api

import (
	"context"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestUnshout(t *testing.T) {
	for in, want := range map[string]string{
		"THE IRON QUAY":                          "The Iron Quay",
		"THE LOST LOGS: THE KEEPER OF LOW WATER": "The Lost Logs: The Keeper of Low Water",
		"ÉTOILE":                                 "Étoile",
		"The Iron Quay":                          "The Iron Quay",
		"1984":                                   "1984",
		"":                                       "",
	} {
		if got := unshout(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

// By itself nothing is renamed on a guess: not to a title that Hardcover does not have for the ISBN in the file, and not from a real
// title to one that Hardcover has never heard of.
func TestNoRenameOnAGuess(t *testing.T) {
	b := newConfirmBench(t)
	b.connect()
	b.answer = `{"title": "Tidewater", "author": "Mara Ellison", "certain": true}`
	junk := b.have("tidewater_12_final", "Mara Ellison", "", "", 0, "Tidewater: The Lost Logs: Low Water<br/>Mara Ellison", "ISBN 978-0-14-143951-8")
	b.hc = `{"title": "Low Tide", "isbn_13": "9780141439518", "book": {"id": 5, "title": "Unter Wasser", "contributions": [{"author": {"name": "Mara Ellison"}}]}}`
	if b.s.nameFromPages(context.Background(), junk) || b.shelf.books[0]["title"] != "tidewater_12_final" {
		t.Errorf("renamed to a title of another book: %v", b.shelf.books[0])
	}
	b.s.Store.ForgetUnsaid()
	b.hc = `{"title": "Tidewater: The Lost Logs: Low Water", "isbn_13": "9780141439518", "book": {"id": 5, "title": "Unter Wasser", "contributions": [{"author": {"name": "Mara Ellison"}}]}}`
	if !b.s.nameFromPages(context.Background(), junk) || b.shelf.books[0]["title"] != "Tidewater: The Lost Logs: Low Water" {
		t.Errorf("the edition's own title is printed there: %v", b.shelf.books[0])
	}
	b.hc, b.answer = "", `{"title": "Night Ferry", "author": "Lena Voss", "certain": true}`
	real := b.have("The Far Shore", "Tomas Reed", "", "", 0, "NIGHT FERRY<br/>Lena Voss", "")
	if b.s.nameFromPages(context.Background(), real) || b.shelf.books[1]["title"] != "The Far Shore" {
		t.Errorf("a real title went for one that Hardcover does not have: %v", b.shelf.books[1])
	}
}

// A file may only say whose world it is: what it calls itself, or all that its pages say, is the name of the series, the title of the
// first book. No book gets the title of another one here that way, unless both hold the same text.
func TestTheNameOfASeriesIsNoTitle(t *testing.T) {
	const code = "q27k4ab8s91mvvx3cd0pqrz5t6"
	b := newConfirmBench(t)
	text := b.text
	b.text = wordsOf(1)
	b.have("Tidewater", "Mara Ellison", "", "Tidewater", 1, "TIDEWATER<br/>Mara Ellison", "")
	for i, x := range []struct {
		title, label, pages string
		want                deepread.FileVerdict
	}{
		{"Night Ferry", "Tidewater", "TIDEWATER<br/>THE LOST LOGS<br/>NIGHT FERRY<br/>Mara Ellison", deepread.FileAgrees}, // both titles are on the title page
		{"Spring Tide", "Tidewater", "TIDEWATER<br/>Mara Ellison", deepread.FileUnsure},                                   // nothing in the file says that it is Spring Tide
		{"The Lost Logs", "The Slack Tide", "THE LOST LOGS<br/>THE SLACK TIDE<br/>Mara Ellison", deepread.FileIs},         // filed under the name of its series
	} {
		b.label, b.text = x.label, wordsOf(uint64(10+i))
		book, _ := b.s.Store.BookByID(b.have(x.title, "Mara Ellison", "", "", 0, x.pages, ""), nil)
		if _, _, said := b.s.FixWrongFile(context.Background(), book); said != x.want {
			t.Errorf("%q in a file that calls itself %q: %v, want %v", x.title, x.label, said, x.want)
		}
	}
	b.label = ""
	gap, _ := b.s.Store.UpsertBook("Low Water", "Mara Ellison", "", "")
	list, _ := b.s.Store.EnsureCatalog(store.LookedUpCatalog, "custom")
	_ = b.s.Store.AddCopy(list, gap, "series:Low Water", "list", "") // on the series page, not in the library
	for _, x := range []struct {
		what, author, pages, says, text, want string
	}{
		{"only the series' name", "Mara Ellison", "TIDEWATER<br/>Mara Ellison", "Tidewater", wordsOf(3), code},
		{"and Calibre has no author", "Unknown", "TIDEWATER<br/>Mara Ellison", "Tidewater", wordsOf(4), code},
		{"the same text", "Mara Ellison", "TIDEWATER<br/>Mara Ellison", "Tidewater", wordsOf(1), "Tidewater"},
		{"a book that is only known of", "Mara Ellison", "TIDEWATER<br/>LOW WATER<br/>Mara Ellison", "Low Water", text, "Low Water"},
	} {
		b.answer, b.text = `{"title": "`+x.says+`", "author": "Mara Ellison", "certain": true}`, x.text
		id := b.have(code, x.author, "", "", 0, x.pages, "")
		if done := b.s.nameFromPages(context.Background(), id); done != (x.want != code) || b.shelf.books[len(b.shelf.books)-1]["title"] != x.want {
			t.Errorf("%s: %v, %v", x.what, done, b.shelf.books[len(b.shelf.books)-1])
		}
		_, _ = b.s.Store.DB.Exec(`DELETE FROM books WHERE id = ?`, id)
	}
}

// A description in another language, found before English ones came first, is replaced on the next look at Hardcover: by Calibre's
// own when that is English, else by Hardcover's.
func TestForeignDescriptionsAreReplaced(t *testing.T) {
	b := newConfirmBench(t)
	b.connect()
	b.hc = lowWater
	st := b.s.Store
	id := b.have("Low Water", "Mara Ellison", "9780141439518", "", 0, "", "")
	right := b.have("Night Ferry", "Lena Voss", "", "", 0, "", "")
	for _, x := range []struct{ blurb, calibre, want string }{
		{auslaendisch, "<p>" + aboutShore + "</p>", aboutShore},
		{auslaendisch, auslaendisch, aboutWater},
		{aboutShore, aboutWater, aboutShore},
	} {
		_, _ = st.DB.Exec(`UPDATE books SET blurb = ?, description = ?, hc_rated_at = strftime('%s', 'now') WHERE id = ?`, x.blurb, x.calibre, id)
		_, _ = st.DB.Exec(`UPDATE books SET blurb = ?, hc_rated_at = strftime('%s', 'now') WHERE id = ?`, aboutShore, right)
		st.RecheckBlurbs(b.s.foreign)
		if again, _ := st.RatingsToCheck(9); len(again) != map[bool]int{true: 1}[x.blurb == auslaendisch] {
			t.Errorf("asked about again: %+v", again)
		}
		b.s.FillRatings(context.Background(), 9)
		if got, _ := st.BookByID(id, nil); got.Blurb != x.want {
			t.Errorf("%.20q and %.20q gave %.20q", x.blurb, x.calibre, got.Blurb)
		}
	}
	_ = st.SetSetting(store.KeyLanguage, "Deutsch")
	b.s.Worker.NewEnricher = nil
	if b.s.foreign(auslaendisch) {
		t.Error("a family that reads another language keeps its descriptions")
	}
}
