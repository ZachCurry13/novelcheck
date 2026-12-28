package tunnel

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// connectorScript behaves like a cloudflared of one version: it connects or doesn't, and "update" puts another script in its place.
func connectorScript(version string, connects bool, next string) string {
	run := `echo "INF Registered tunnel connection connIndex=0" >&2; exec sleep 30`
	if !connects {
		run = `echo "ERR no luck" >&2; exit 1`
	}
	update := `echo "cloudflared is up to date" >&2; exit 0`
	if next != "" {
		update = fmt.Sprintf(`cat %q > "$0.new"; chmod 755 "$0.new"; mv "$0.new" "$0"; exit 11`, next)
	}
	return fmt.Sprintf("#!/bin/sh\ncase \"$*\" in\n--version) echo \"cloudflared version %s (built 2026-12-01-1000 UTC)\";;\nupdate) %s;;\n*) %s;;\nesac\n", version, update, run)
}

func script(t *testing.T, version string, connects bool, next string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "cloudflared")
	if err := os.WriteFile(p, []byte(connectorScript(version, connects, next)), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func start(t *testing.T, bundled, dir string) *Manager {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell")
	}
	m := &Manager{Binary: bundled, Dir: dir, Updates: func() bool { return true }, state: StateOff, try: 2 * time.Second}
	t.Cleanup(m.Stop)
	if err := m.Apply(true, "eyJgood"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, m, StateConnected)
	return m
}

func TestUpdate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "connector")
	bundled := script(t, "2026.11.2", true, script(t, "2026.12.2", true, ""))
	m := start(t, bundled, dir)
	if v := m.Status().Version; v != "2026.11.2" {
		t.Fatalf("the bundled one first: %q", v)
	}
	if err := m.Update(context.Background()); err != nil {
		t.Fatal(err)
	}
	if st := waitFor(t, m, StateConnected); st.Version != "2026.12.2" || st.Note != "Updated from 2026.11.2 to 2026.12.2." {
		t.Fatalf("the new one runs: %+v", st)
	}
	if err := m.Update(context.Background()); err != nil || m.Status().Note != "" || m.Status().Checked == "" {
		t.Fatalf("nothing newer: %v %+v", err, m.Status())
	}
	m.Stop()
	if start(t, bundled, dir).Status().Version != "2026.12.2" {
		t.Fatal("still the new one after a restart")
	}
	if start(t, script(t, "2027.1.0", true, ""), dir).Status().Version != "2027.1.0" {
		t.Fatal("a newer NovelCheck brings a newer one: that is used")
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Fatalf("nothing else is left behind: %v", left)
	}
	off := &Manager{Binary: bundled, Dir: dir, Updates: func() bool { return false }}
	if off.Version() != "2026.11.2" || off.Update(context.Background()) != nil {
		t.Fatalf("switched off, the bundled one is used: %s", off.Version())
	}
}

func TestUpdateThatDoesNotConnect(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "connector")
	m := start(t, script(t, "2026.11.2", true, script(t, "2026.12.2", false, "")), dir)
	since := m.Status().Since
	err := m.Update(context.Background())
	if err == nil || !strings.Contains(err.Error(), "2026.12.2 did not reach Cloudflare") {
		t.Fatalf("said so: %v", err)
	}
	if st := m.Status(); st.Version != "2026.11.2" || st.State != StateConnected || st.Since != since {
		t.Fatalf("the old one never stopped: %+v", st)
	}
	if err := m.Update(context.Background()); err != nil {
		t.Fatalf("not fetched again for a week: %v", err)
	}
}

// One that worked once and then keeps stopping gives way to the bundled one, until the next start.
func TestFallBack(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "cloudflared"), []byte(connectorScript("2026.12.2", false, "")), 0o755); err != nil {
		t.Fatal(err)
	}
	m := &Manager{Binary: script(t, "2026.11.2", true, ""), Dir: dir, Updates: func() bool { return true }, state: StateOff}
	if m.Version() != "2026.12.2" {
		t.Fatalf("the newer one first: %s", m.Version())
	}
	m.fallBack()
	if st := m.Status(); st.Version != "2026.11.2" || !strings.Contains(st.Note, "2026.12.2 kept stopping") {
		t.Fatalf("back to the bundled one: %+v", st)
	}
}
