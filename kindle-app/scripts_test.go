package kindleapp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The KindleForge package's scripts must at least parse as shell (a Kindle runs them with sh).
func TestKindleForgeScriptsParse(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh here")
	}
	scripts, _ := filepath.Glob("kindleforge/*.sh")
	if len(scripts) != 2 {
		t.Fatalf("install.sh and uninstall.sh: %v", scripts)
	}
	for _, s := range append(scripts, "NovelCheck.sh", "app/nc-bg.sh") {
		if out, err := exec.Command(sh, "-n", s).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", s, err, out)
		}
	}
}

// The background copy asks NovelCheck which books it needs and uploads exactly those (not a store book), under the right
// device name, with no screen involved.
func TestBackgroundCopy(t *testing.T) {
	for _, tool := range []string{"sh", "curl", "find"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool + " here")
		}
	}
	var checked, put string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/check"):
			b, _ := io.ReadAll(r.Body)
			checked = string(b)
			_, _ = w.Write([]byte(`{"send":["` + os.Getenv("NC_TEST_ROOT") + `/My Book.epub"],"have":0}`))
		case strings.HasSuffix(r.URL.Path, "/file"):
			put = r.URL.RawQuery
		}
	}))
	defer srv.Close()
	app, root := t.TempDir(), t.TempDir()
	t.Setenv("NC_TEST_ROOT", root)
	_ = os.WriteFile(filepath.Join(app, "config.js"), []byte(`var NC = {"server":"`+srv.URL+`","user":"u","key":"k","device":"Test Kindle","version":"1"};`), 0o644)
	_ = os.WriteFile(filepath.Join(root, "My Book.epub"), []byte("book"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "B012345678_EBOK.azw"), []byte("store"), 0o644)
	cmd := exec.Command("sh", "app/nc-bg.sh", "once")
	cmd.Env = append(os.Environ(), "NC_APP="+app, "NC_ROOT="+root)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if !strings.Contains(checked, "My Book.epub") || strings.Contains(checked, "EBOK") || !strings.Contains(checked, `"device":"Test Kindle"`) {
		t.Fatalf("asked for: %s", checked)
	}
	if !strings.Contains(put, "device=Test%20Kindle") || !strings.Contains(put, "My%20Book.epub") {
		t.Fatalf("uploaded as: %q", put)
	}
}
