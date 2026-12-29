package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
)

// A zipped copy is whole when it can be read to its end; one that was damaged is found out. Nothing else is left beside it.
func TestBackupIsReadBack(t *testing.T) {
	dir := t.TempDir()
	d, err := db.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	target := filepath.Join(dir, "copy.zip")
	if err := New(d).Backup(target); err != nil {
		t.Fatal(err)
	}
	if err := readBack(target); err != nil {
		t.Fatal(err)
	}
	if left, _ := filepath.Glob(target + ".*"); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
	raw, _ := os.ReadFile(target)
	raw[len(raw)/2] ^= 1
	_ = os.WriteFile(target, raw, 0o600)
	if readBack(target) == nil {
		t.Error("a damaged copy passes")
	}
}
