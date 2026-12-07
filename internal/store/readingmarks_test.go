package store_test

import (
	"fmt"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The Kindle app's report (how far each book is, when Amazon's reader last opened it) becomes synced places for the
// reading log; a report without an opening time (KOReader's) does not, and the same place twice is kept once.
func TestKindleReportMakesReadingMarks(t *testing.T) {
	conn, err := db.OpenDSN(fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=foreign_keys(1)", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	st := store.New(conn)
	u, err := st.CreateUser("reader", "x", "admin")
	if err != nil {
		t.Fatal(err)
	}
	id, _ := st.UpsertBook("Red Rising", "Pierce Brown", "", "")
	st.SetDocBook("abc", id)
	report := []store.DeviceBook{{MD5: "abc", Title: "Red Rising", Percent: 0.42, OpenedAt: 1_000_000}}
	for range 2 {
		if _, err := st.SaveDeviceBooks(u.ID, "Kindle (Amazon reader)", report); err != nil {
			t.Fatal(err)
		}
	}
	_, _ = st.SaveDeviceBooks(u.ID, "KOReader", []store.DeviceBook{{MD5: "abc", Title: "Red Rising", Percent: 0.5}})
	marks, err := st.ReadingMarks(u.ID, 0, 2_000_000)
	if err != nil || len(marks) != 1 || marks[0].Pct != 0.42 || marks[0].At != 1_000_000 || marks[0].Device != "Kindle (Amazon reader)" {
		t.Fatalf("marks: %+v %v", marks, err)
	}
}
