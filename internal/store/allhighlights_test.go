package store_test

import (
	"fmt"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestAllHighlights(t *testing.T) {
	conn, err := db.OpenDSN(fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=foreign_keys(1)", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	st := store.New(conn)
	u, _ := st.CreateUser("reader", "x", "admin")
	other, _ := st.CreateUser("other", "x", "admin")
	a, _ := st.UpsertBook("Morning Star", "Pierce Brown", "", "")
	b, _ := st.UpsertBook("Circe", "Madeline Miller", "", "")
	_, _ = st.SaveHighlights(u.ID, a, []store.Highlight{{Text: "Break the chains.", TakenAt: "2026-12-03 21:00:00", Device: "K"}})
	_, _ = st.SaveHighlights(u.ID, b, []store.Highlight{{Text: "A witch of the island", Note: "100% of a mood", TakenAt: "2026-11-28 20:00:00", Device: "K"}})
	_, _ = st.SaveHighlights(other.ID, b, []store.Highlight{{Text: "Not yours", TakenAt: "2026-12-05 20:00:00", Device: "K"}})
	all := st.AllHighlights(u.ID, "", 50)
	if len(all) != 2 || all[0].Title != "Morning Star" || all[1].Author != "Madeline Miller" {
		t.Fatalf("own highlights, newest first, with their books: %+v", all)
	}
	if got := st.AllHighlights(u.ID, "circe", 50); len(got) != 1 || got[0].Text != "A witch of the island" {
		t.Fatalf("search by title: %+v", got)
	}
	if got := st.AllHighlights(u.ID, "100%", 50); len(got) != 1 {
		t.Fatalf("a percent sign is a letter, not a wildcard: %+v", got)
	}
}
