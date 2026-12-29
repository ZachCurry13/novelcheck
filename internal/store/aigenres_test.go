package store_test

import (
	"slices"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// A book with only the AI's guess is asked about on Hardcover again before the others, so Hardcover's genres can take its place.
func TestRecheckGenres(t *testing.T) {
	st := newStore(t)
	cal, _ := st.EnsureCatalog("Calibre Main", "calibre")
	id, _ := st.UpsertBook("Genre Book", "Someone", "", "")
	_ = st.AddCopy(cal, id, "/c/g/genre.epub", "epub", "1")
	if _, err := st.DB.Exec(`UPDATE books SET genre_source = 'ai', genres = 'romance', hc_rated_at = 5 WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if g := st.GenreSources(); g["ai"] != 1 {
		t.Fatalf("sources: %v", g)
	}
	tagged, _ := st.UpsertCalibreBook(cal, store.CalibreEntry{ExtID: "2", Title: "Low Water", Authors: "Mara Ellison", Tags: []string{"Fantasy"}})
	_ = st.AddCopy(cal, tagged, "/c/l/low.epub", "epub", "2")
	now := time.Now().Unix()
	_, _ = st.DB.Exec(`UPDATE books SET hc_rated_at = ?`, now)
	next := func() (ids []int64) {
		due, _ := st.RatingsToCheck(10)
		for _, b := range due {
			ids = append(ids, b.ID)
		}
		return ids
	}
	if st.RecheckGenres(false); !slices.Equal(next(), []int64{id}) {
		t.Fatalf("only the AI's guess is looked up again: %v", next())
	}
	if st.RecheckGenres(true); !slices.Equal(next(), []int64{id, tagged}) {
		t.Fatalf("then all, the guesses first: %v", next())
	}
	st.SetHCGenres(tagged, []string{"Romance"})
	if g := st.GenreSources(); g["ai"] != 1 || g["calibre"] != 1 || g["readers"] != 1 {
		t.Fatalf("one of them has Hardcover's too: %v", g)
	}
}

// The same cleanup note again (only its numbers differ) updates the newest line instead of adding one.
func TestCleanupLogFoldsRepeats(t *testing.T) {
	st := newStore(t)
	st.AddCleanupLog("Cover finder", "no cover found for 89 of 89 books. Some: A | B")
	st.AddCleanupLog("Cover finder", "no cover found for 88 of 88 books. Some: A | B")
	st.AddCleanupLog("Cover finder", "no cover found for 5 of 5 books. Some: C")
	if n := len(st.CleanupLog(10)); n != 2 {
		t.Fatalf("entries: %d", n)
	}
	// other actions keep every line: their numbers are different books
	st.AddCleanupLog("POST /api/admin/title-fixes", `asked ids [1] answer skipped`)
	st.AddCleanupLog("POST /api/admin/title-fixes", `asked ids [2] answer skipped`)
	if n := len(st.CleanupLog(10)); n != 4 {
		t.Fatalf("entries kept: %d", n)
	}
}

// A book is left out of the cover lists only on a second sighting at least a day later (one search can miss a cover when a
// site is down).
func TestNothingFoundNeedsTwoSightings(t *testing.T) {
	st := newStore(t)
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	if got := st.ConfirmNothingFound([]int64{1, 2}, now, 20*time.Hour); len(got) != 0 {
		t.Fatalf("first sighting: %v", got)
	}
	if got := st.ConfirmNothingFound([]int64{1, 2}, now.Add(2*time.Hour), 20*time.Hour); len(got) != 0 {
		t.Fatalf("same day: %v", got)
	}
	if got := st.ConfirmNothingFound([]int64{1}, now.Add(24*time.Hour), 20*time.Hour); len(got) != 1 || got[0] != 1 {
		t.Fatalf("a day later, only the one still missing: %v", got)
	}
}

// "Show them again" forgets the sightings too, or the next search would leave the same books out at once.
func TestShowAgainForgetsSightings(t *testing.T) {
	st := newStore(t)
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	st.ConfirmNothingFound([]int64{7}, now, 20*time.Hour)
	_ = st.LeaveOut(7)
	if err := st.ShowAllLeftOut(); err != nil {
		t.Fatal(err)
	}
	if len(st.LeftOut()) != 0 {
		t.Fatal("still left out")
	}
	if got := st.ConfirmNothingFound([]int64{7}, now.Add(48*time.Hour), 20*time.Hour); len(got) != 0 {
		t.Fatalf("left out again at once: %v", got)
	}
}

// The printed page count from Hardcover is kept and offered to Reading stats (an e-reader's own count depends on its font).
func TestPrintPagesKept(t *testing.T) {
	st := newStore(t)
	id, _ := st.UpsertBook("I Am Number Four", "Pittacus Lore", "", "")
	st.SaveHCPages(id, 0)     // unknown: ignored
	st.SaveHCPages(id, 99999) // nonsense: ignored
	if st.BookBriefs([]int64{id})[id].HCPages != 0 {
		t.Fatal("kept a bad count")
	}
	st.SaveHCPages(id, 440)
	if got := st.BookBriefs([]int64{id})[id].HCPages; got != 440 {
		t.Fatalf("pages: %d", got)
	}
}

// One person's one unnamed app and one plugin are one Kindle; with two of either, nothing is guessed.
func TestTheOnlyPairIsOneKindle(t *testing.T) {
	st := newStore(t)
	u1, _ := st.CreateUser("one", "h", "admin")
	u2, _ := st.CreateUser("two", "h", "admin")
	st.SaveDeviceInfo(u1.ID, "Sam Paperwhite", "1.66.0")
	st.SaveDeviceInfo(u1.ID, "Kindle (Amazon reader)", "app 1.19.0")
	st.AutoLink(u1.ID, "Kindle (Amazon reader)")
	l := st.DeviceLinks(u1.ID)
	if l["Sam Paperwhite"] != "Sam Paperwhite" || l["Kindle (Amazon reader)"] != "Sam Paperwhite" {
		t.Fatalf("links: %v", l)
	}
	st.SaveDeviceInfo(u2.ID, "Dad's Kindle", "1.66.0")
	st.SaveDeviceInfo(u2.ID, "Mom's Kindle", "1.66.0")
	st.SaveDeviceInfo(u2.ID, "Kindle (Amazon reader)", "app 1.19.0")
	st.AutoLink(u2.ID, "Kindle (Amazon reader)")
	if l := st.DeviceLinks(u2.ID); len(l) != 0 {
		t.Fatalf("two plugins: a guess, so nothing linked: %v", l)
	}
}
