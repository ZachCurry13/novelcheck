package store_test

import (
	"fmt"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A book on your own Nightstand opens even when its library is switched off for your pages. One you removed from your
// library leaves the Nightstand, and a kid's pepper limit still holds.
func TestNightstandBookOpens(t *testing.T) {
	conn, err := db.OpenDSN(fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=foreign_keys(1)", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	st := store.New(conn)
	u, _ := st.CreateUser("reader", "x", "admin")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	id, _ := st.UpsertBook("Divergent", "Veronica Roth", "", "")
	_ = st.AddCopy(cal, id, "/c/d.epub", "epub", "1")
	if err := st.SetCatalogShown(u.ID, cal, false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.BookByID(id, u); err == nil {
		t.Fatal("its library is off and it isn't on the Nightstand: hidden")
	}
	_ = st.Enqueue(u.ID, id)
	if _, err := st.BookByID(id, u); err != nil {
		t.Fatalf("on the Nightstand it opens: %v", err)
	}
	if _, err := st.DB.Exec(`INSERT INTO hidden_books (user_id, book_id) VALUES (?, ?)`, u.ID, id); err != nil {
		t.Fatal(err)
	}
	if _, err := st.BookByID(id, u); err == nil {
		t.Fatal("removed from my library stays hidden")
	}
	if items, _ := st.ListQueue(u.ID, false); len(items) != 0 {
		t.Fatalf("and leaves the Nightstand: %+v", items)
	}
	_, _ = st.DB.Exec(`DELETE FROM hidden_books`)
	kid := *u
	kid.Role, kid.MaxSpice = store.RoleRestricted, 0
	four := 4
	_ = st.SaveAnalysis(id, store.Analysis{SpiceLevel: &four, Model: "m"})
	if _, err := st.BookByID(id, &kid); err == nil {
		t.Fatal("a kid's pepper limit still applies")
	}
}
