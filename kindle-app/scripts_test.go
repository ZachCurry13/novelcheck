package kindleapp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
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
	if !strings.Contains(checked, "My Book.epub") || strings.Contains(checked, "EBOK") || !strings.Contains(checked, `"device":"Test Kindle (Amazon reader)"`) {
		t.Fatalf("asked for: %s", checked)
	}
	if !strings.Contains(put, "device=Test%20Kindle%20(Amazon%20reader)&") || !strings.Contains(put, "My%20Book.epub") {
		t.Fatalf("uploaded as: %q", put)
	}
}

// One background copy runs, and after an update of the app it is the new version's.
func TestBackgroundCopyFollowsAnUpdate(t *testing.T) {
	for _, tool := range []string{"sh", "nohup", "grep"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool + " here")
		}
	}
	if _, err := os.Stat("/proc/self/cmdline"); err != nil {
		t.Skip("no /proc here")
	}
	app := t.TempDir()
	pidfile := filepath.Join(app, "pid")
	alive := func(pid string) bool {
		b, _ := os.ReadFile("/proc/" + pid + "/cmdline")
		return strings.Contains(string(b), "nc-bg.sh")
	}
	stop := func(pid string) {
		if n, err := strconv.Atoi(pid); err == nil && alive(pid) {
			if p, err := os.FindProcess(n); err == nil {
				_ = p.Kill()
			}
		}
	}
	// start does what the app does when it is opened, and gives the number of the copy that runs then
	start := func(version string) string {
		t.Helper()
		_ = os.WriteFile(filepath.Join(app, "config.js"), []byte(`var NC = {"server":"http://127.0.0.1:1","user":"u","key":"k","device":"Test Kindle","version":"`+version+`"};`), 0o644)
		cmd := exec.Command("sh", "app/nc-bg.sh", "start")
		cmd.Env = append(os.Environ(), "NC_APP="+app, "NC_ROOT="+app, "NC_PID="+pidfile, "NC_FIRST=1", "NC_EVERY=1")
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 100; i++ {
			b, _ := os.ReadFile(pidfile)
			if f := strings.Fields(string(b)); len(f) == 2 && f[1] == version && alive(f[0]) {
				t.Cleanup(func() { stop(f[0]) })
				return f[0]
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("no copy of version %s runs", version)
		return ""
	}
	first := start("1.0.0")
	if again := start("1.0.0"); again != first {
		t.Fatalf("a second copy: %s beside %s", again, first)
	}
	if next := start("1.1.0"); next == first {
		t.Fatal("the old version's copy goes on")
	}
	for i := 0; i < 100 && alive(first); i++ {
		time.Sleep(50 * time.Millisecond)
	}
	if alive(first) {
		t.Fatal("the old version's copy still runs beside the new one")
	}
}
