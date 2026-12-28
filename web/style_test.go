package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// The page's security rules refuse style="…" in markup without a word on the screen: set such styles from script.
func TestNoStylesInMarkup(t *testing.T) {
	inline := regexp.MustCompile(`[^-\w]style="[^"]`)
	err := fs.WalkDir(FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.Contains(p, "vendor/") || !strings.HasSuffix(p, ".js") && !strings.HasSuffix(p, ".html") {
			return err
		}
		b, err := fs.ReadFile(FS(), p)
		if m := inline.Find(b); m != nil {
			t.Errorf("%s has %s…", p, m)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
