package store_test

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// A book that a reader has under another title is told to it with that title.
func TestOwnTitles(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("sam", "x", store.RoleAdmin)
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	ids := map[string]int64{}
	for _, title := range []string{"The Quiet Harbor", "Salt Letters", "The Iron Quay"} {
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_ = st.AddCopy(cat, id, "/c/"+title+".epub", "epub", title)
		ids[title] = id
	}
	if _, err := st.SaveDeviceBooks(u.ID, "Xteink", []store.DeviceBook{
		{Filename: "a.epub", Title: "The Quiet Harbor", Author: "Mara Ellison"},
		{Filename: "b.epub", Title: "Salt Letters - Mara Ellison", Author: "Mara Ellison"},
		{Filename: "c.epub", Title: "The Iron Quay", Author: "Mara Ellison"},
		{Filename: "d.epub", Title: "The Iron Quay - Mara Ellison", Author: "Mara Ellison"},
	}); err != nil {
		t.Fatal(err)
	}
	own := st.OwnTitles(u.ID, "Xteink")
	if n := own[ids["Salt Letters"]]; len(own) != 2 || n.Title != "Salt Letters - Mara Ellison" || n.Filename != "b.epub" {
		t.Errorf("the reader's own titles: %+v", own)
	}
	if own = st.OwnTitles(u.ID, "Kindle"); len(own) != 0 {
		t.Errorf("another reader: %+v", own)
	}
}

// A download that a reader had reported twice, by its file and under a title of its own, comes as one book from a newer app: its
// place did not move, so it was not read just now.
func TestJoinedReportKeepsItsDay(t *testing.T) {
	st := newStore(t)
	u, _ := st.CreateUser("sam", "x", store.RoleAdmin)
	const file, own = "The Iron Quay - Mara Ellison.epub", "Tidewater 2 - The Iron Quay"
	for _, report := range [][]store.DeviceBook{
		{{Filename: file, MD5: "a1", Title: "The Iron Quay"}, {Filename: own + ".epub", Title: own, Percent: 0.33, OpenedOn: "2026-12-20"}},
		{{Filename: file, MD5: "a1", Title: own, Percent: 0.33, OpenedOn: "2026-12-20"}},
	} {
		if _, err := st.SaveDeviceBooks(u.ID, "Xteink", report); err != nil {
			t.Fatal(err)
		}
	}
	var at []int64
	_ = st.DB.Select(&at, `SELECT opened_at FROM device_books`)
	if len(at) != 1 || time.Unix(at[0], 0).Format("2006-01-02") != "2026-12-20" {
		t.Errorf("read at %v", at)
	}
}
