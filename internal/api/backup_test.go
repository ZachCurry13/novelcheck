package api

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/config"
	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The daily backup is a zip with a real, readable copy of the database, and only the newest week is kept, with those from before
// they were zipped. A copy someone made by hand stays.
func TestBackupMakesAReadableCopy(t *testing.T) {
	d, err := db.OpenDSN(fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=foreign_keys(1)", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	if _, err := st.UpsertBook("Mort", "Terry Pratchett", "", ""); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	s := &Server{Store: st, Cfg: config.Config{DataDir: dir}}
	for i := 1; i <= 9; i++ { // older days: only the newest week stays
		_ = os.MkdirAll(filepath.Join(dir, "backups"), 0o755)
		_ = os.WriteFile(filepath.Join(dir, "backups", fmt.Sprintf("novelcheck-2020-01-%02d.db", i)), []byte("old"), 0o644)
	}
	if _, ok := s.lastBackup(); !ok {
		t.Fatal("the copies from before they were zipped aren't seen")
	}
	today, byHand := "novelcheck-"+time.Now().UTC().Format("2006-01-02"), "novelcheck-20200101-120000.zip"
	for _, name := range []string{today + ".db", byHand} {
		_ = os.WriteFile(filepath.Join(dir, "backups", name), []byte("old"), 0o644)
	}
	for range 2 { // the second one takes the place of the first
		if err := s.BackupNow(); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "backups"))
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if got := strings.Join(names, " "); len(names) != keepBackups+1 || names[0] != "novelcheck-2020-01-04.db" || names[6] != byHand || names[7] != today+".zip" {
		t.Fatalf("kept: %s", got)
	}
	if at, ok := s.lastBackup(); !ok || time.Since(at) > time.Minute {
		t.Fatalf("the new copy isn't seen: %v", at)
	}
	z, err := zip.OpenReader(filepath.Join(dir, "backups", today+".zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 1 || z.File[0].Name != "novelcheck.db" {
		t.Fatalf("in the zip: %v", z.File)
	}
	f, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(f) // open a working copy of the backup (opening runs the migrations, which write)
	if err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(t.TempDir(), "restored.db")
	if err := os.WriteFile(work, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	copyDB, err := db.OpenDSN("file:" + work)
	if err != nil {
		t.Fatal(err)
	}
	defer copyDB.Close()
	var n int
	if err := copyDB.Get(&n, `SELECT COUNT(*) FROM books WHERE title = 'Mort'`); err != nil || n != 1 {
		t.Fatalf("the copy doesn't hold the book: %d %v", n, err)
	}
}
