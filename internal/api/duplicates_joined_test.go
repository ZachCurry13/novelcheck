package api_test

import (
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jmoiron/sqlx"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Two Calibre entries with different titles that were joined into one book: the extra one can go when the library folder has the
// same title under that number as the Content server, and stays when it has another (then it is another library).
func TestRemoveACopyWithATitleOfItsOwn(t *testing.T) {
	folder := t.TempDir()
	srv, st := setupWith(t, func(s *api.Server) { s.Syncer.Dir = folder })
	admin := login(t, srv, "admin", "adminpass1")
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	ferry, _ := st.UpsertBook("Night Ferry", "Mara Ellison", "", "")
	_ = st.AddCopy(cat, ferry, "/calibre/10.epub", "epub", "10")
	_ = st.AddCopy(cat, ferry, "/calibre/11.epub", "epub", "11")
	var removed atomic.Int32
	cs := fakeCalibre(t, map[string]string{"10": "Night Ferry", "11": "A Balsa da Noite"}, &removed)
	admin.do("PUT", "/api/admin/calibre/server", map[string]string{"url": cs.URL}, true)
	cdb, err := sqlx.Open("sqlite", filepath.Join(folder, "metadata.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer cdb.Close()
	cdb.MustExec(`CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT); INSERT INTO books VALUES (10, 'Night Ferry'), (11, 'Low Water')`)
	remove := func() (int, string) {
		res, out := admin.do("POST", "/api/admin/calibre/duplicates/remove", map[string]any{"remove": []string{"11"}, "later": true}, true)
		said, _ := out["error"].(string)
		return res.StatusCode, said
	}
	if code, said := remove(); code != 409 || !strings.Contains(said, "Nothing was removed") || removed.Load() != 0 {
		t.Errorf("another library: %d %s, %d removed", code, said, removed.Load())
	}
	cdb.MustExec(`UPDATE books SET title = 'A Balsa da Noite' WHERE id = 11`)
	if code, said := remove(); code != 200 || removed.Load() != 1 {
		t.Errorf("the joined copy: %d %s, %d removed", code, said, removed.Load())
	}
}
