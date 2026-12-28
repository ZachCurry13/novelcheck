package store_test

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// An Xteink's own sync knows a file only by its fingerprint. When its app says that one book moved to the same percentage, the
// file is that book; with two such books, or one that was there long before, nothing is guessed.
func TestLinkXteinkFiles(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("sam", "samspass1", "admin")
	one, _ := st.UpsertBook("The Quiet Harbor", "Mara Ellison", "", "")
	two, _ := st.UpsertBook("A Lantern in Snow", "Theo Brandt", "", "")
	at := time.Now().Unix()
	place := func(doc, device string, pct float64) {
		_ = st.SaveKosync(u.ID, store.KosyncProgress{Document: doc, Percentage: pct, Device: device, DeviceID: device, Timestamp: at - 60})
	}
	st.SaveDeviceInfo(u.ID, "Sam's Xteink", "xteink 1.2.0")
	list := func(a, b float64) {
		day := time.Now().Format("2006-01-02")
		_, _ = st.SaveDeviceBooks(u.ID, "Sam's Xteink", []store.DeviceBook{
			{Filename: "harbor.epub", Title: "The Quiet Harbor", Author: "Mara Ellison", Percent: a, OpenedOn: day},
			{Filename: "lantern.epub", Title: "A Lantern in Snow", Author: "Theo Brandt", Percent: b, OpenedOn: day}})
	}
	place("aa11", "GanCao", 0.334)
	place("bb22", "KindlePaperWhite5", 0.334) // KOReader names its books itself
	list(0.33, 0.33)
	if st.DocBook("aa11") != 0 {
		t.Fatal("two books at that place: it could be either")
	}
	list(0.33, 0.4)
	if st.DocBook("aa11") != one || st.DocBook("bb22") != 0 {
		t.Fatalf("got %d and %d, want %d and none", st.DocBook("aa11"), st.DocBook("bb22"), one)
	}
	if p := st.ReadingProgress(u.ID); p[one].Device != "Sam's Xteink" || p[two].Percent != 0.4 {
		t.Fatalf("progress: %+v", p)
	}
	_, _ = st.DB.Exec(`UPDATE device_books SET opened_at = ? WHERE book_id = ?`, at-90000, two)
	place("cc33", "GanCao", 0.4)
	if st.LinkXteinkFiles(u.ID); st.DocBook("cc33") != 0 {
		t.Fatal("that book was there the day before")
	}
}
