package store_test

import (
	"fmt"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// "Wrong book?": a Kindle book linked to the wrong library book by its Amazon ID is unlinked, stays unlinked after the
// next report, and the Amazon ID no longer leads to that book; the report says how each book was matched.
func TestWrongBookStaysUnlinked(t *testing.T) {
	conn, err := db.OpenDSN(fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=foreign_keys(1)", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	st := store.New(conn)
	u, _ := st.CreateUser("rachel", "x", "admin")
	wrong, _ := st.UpsertBook("The Faraway Inn", "Sarah Beth Durst", "", "")
	st.SetDocBook("asin:B0HOLIDAZE", wrong) // how a wrong link can come about
	report := []store.DeviceBook{{MD5: "asin:B0HOLIDAZE", Filename: "In a Holidaze [B0HOLIDAZE]", Title: "In a Holidaze", Author: "Christina Lauren", Format: "cloud"}}
	_, _ = st.SaveDeviceBooks(u.ID, "Kindle", report)
	lib := st.KindleLibrary(u.ID, "Kindle")
	if len(lib) != 1 || lib[0].BookID != wrong || lib[0].How != "fingerprint" {
		t.Fatalf("linked wrongly, by the Amazon ID: %+v", lib)
	}
	ref := store.MatchRef{Kind: "device", Device: "Kindle", Filename: lib[0].File, MD5: lib[0].MD5}
	if err := st.UnlinkDevice(u.ID, ref, wrong); err != nil {
		t.Fatal(err)
	}
	_, _ = st.SaveDeviceBooks(u.ID, "Kindle", report) // the next report
	if lib = st.KindleLibrary(u.ID, "Kindle"); lib[0].BookID != 0 {
		t.Fatalf("stays unlinked: %+v", lib)
	}
	if st.DocBook("asin:B0HOLIDAZE") != 0 {
		t.Fatal("the Amazon ID no longer leads to the wrong book")
	}
	right, _ := st.UpsertBook("In a Holidaze", "Christina Lauren", "", "") // the right book shows up later
	_, _ = st.SaveDeviceBooks(u.ID, "Kindle", report)
	if lib = st.KindleLibrary(u.ID, "Kindle"); lib[0].BookID != right || lib[0].How != "title and author" {
		t.Fatalf("the right book is still found: %+v", lib)
	}
}
