package api

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHalfFinishedDownloadsAreLeftAlone(t *testing.T) {
	dir := t.TempDir()
	old := time.Now().Add(-time.Hour)
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, old, old)
		_ = os.Chtimes(filepath.Dir(p), old, old)
		return p
	}
	for name, want := range map[string]bool{"Emma.epub": true, "Emma.epub.part": false, "Emma.crdownload": false, "placeholder.epub": false} {
		body := "book"
		if name == "placeholder.epub" {
			body = ""
		}
		if got := settled(write(name, body)); got != want {
			t.Errorf("%s: settled %v, want %v", name, got, want)
		}
	}
	write("set/one.epub", "book")
	write("set/two.epub.part", "bo")
	if settled(filepath.Join(dir, "set")) {
		t.Error("a folder with a file still downloading was taken")
	}
}
