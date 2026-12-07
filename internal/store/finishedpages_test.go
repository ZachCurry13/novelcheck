package store_test

import (
	"fmt"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A book finished elsewhere without a page count takes the printed page count NovelCheck knows, so Stats doesn't
// say 0 pages for it.
func TestFinishedElsewhereGetsPrintPages(t *testing.T) {
	conn, err := db.OpenDSN(fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=foreign_keys(1)", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	st := store.New(conn)
	u, _ := st.CreateUser("reader", "x", "admin")
	id, _ := st.UpsertBook("Grim Tidings", "B. K. Borison", "", "")
	_, _ = st.DB.Exec(`UPDATE books SET hc_pages = 384 WHERE id = ?`, id)
	_, _ = st.DB.Exec(`INSERT INTO hardcover_books (user_id, title, authors, book_id, status, finished_at, pages) VALUES (?, 'Grim Tidings', 'B. K. Borison', ?, 3, '2026-12-05', 0)`, u.ID, id)
	_ = st.SaveImportedRead(u.ID, id, store.ImportedRead{HardcoverRead: store.HardcoverRead{Finished: "2026-12-05"}})
	if hr := st.HardcoverFinished(u.ID); len(hr) != 1 || hr[0].Pages != 384 {
		t.Fatalf("Hardcover's read: %+v", hr)
	}
	if ir := st.ImportedFinished(u.ID); len(ir) != 1 || ir[0].Pages != 384 {
		t.Fatalf("an imported list's read: %+v", ir)
	}
}
