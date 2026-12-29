package api

import (
	"context"
	"testing"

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
