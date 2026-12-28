package tunnel

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/zachcurry13/novelcheck/internal/version"
)

// The connector keeps itself up to date. It is a program of its own that Cloudflare renews every few weeks, and a container
// can't change its own files, so a newer one is kept in the data folder. It comes from cloudflared's own "update" command, which
// checks what it downloads against Cloudflare's checksum, and it is used only after it has reached Cloudflare from here, tried
// out beside the one in use. The bundled one stays: it takes over again when the newer one keeps stopping, and when a
// new NovelCheck brings one that is newer still.

const (
	updateFirst = 10 * time.Minute // after a start: remote access comes first
	updateEvery = 24 * time.Hour
	updateLimit = 5 * time.Minute
	tryLimit    = 2 * time.Minute
	afterFail   = 7 * 24 * time.Hour // a new version that didn't work here isn't fetched again for this long
	updated     = 11                 // how "cloudflared update" says it has replaced itself
)

var versionWord = regexp.MustCompile(`\b\d+\.\d+\.\d+\b`)

func (m *Manager) file(name string) string { return filepath.Join(m.Dir, name) }

// versionOf asks a connector for its version ("" when it doesn't run here).
func versionOf(bin string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, bin, "--version").Output()
	return versionWord.FindString(string(out))
}

// choose picks the connector to run and notes its version: the one in the data folder when it is newer than the bundled one,
// unless updates are switched off (which makes the switch the way back).
func (m *Manager) choose() {
	use, v := m.Binary, versionOf(m.Binary)
	if m.Dir != "" && m.Updates != nil && m.Updates() {
		if own := versionOf(m.file("cloudflared")); version.Newer(own, v) {
			use, v = m.file("cloudflared"), own
		}
	}
	m.mu.Lock()
	m.using, m.version = use, v
	m.mu.Unlock()
}

// fallBack goes back to the bundled connector, until the next start, when the newer one keeps stopping without having connected.
func (m *Manager) fallBack() {
	v := versionOf(m.Binary)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.using != m.Binary {
		m.note = "Version " + m.version + " kept stopping, so the one that came with NovelCheck is used."
		m.using, m.version = m.Binary, v
	}
}

func (m *Manager) noteUpdate(text string) {
	m.mu.Lock()
	m.checked, m.note = time.Now(), text
	m.mu.Unlock()
}

// UpdateLoop looks for a newer connector once a day.
func (m *Manager) UpdateLoop(ctx context.Context) {
	for wait := updateFirst; ; wait = updateEvery {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if err := m.Update(ctx); err != nil && ctx.Err() == nil {
			m.noteUpdate("Updating it failed: " + err.Error())
			log.Printf("remote access: updating the connector failed: %v", err)
		}
	}
}

// Update fetches the newest connector, tries it out and changes over to it. It does nothing while the tunnel isn't connected:
// then nobody could tell whether the new one works.
func (m *Manager) Update(ctx context.Context) error {
	m.mu.Lock()
	using, old, token, asked, ready := m.using, m.version, m.token, m.asked, m.state == StateConnected
	m.mu.Unlock()
	if m.Dir == "" || m.Updates == nil || !m.Updates() || !ready {
		return nil
	}
	if st, err := os.Stat(m.file("cloudflared.failed")); err == nil && time.Since(st.ModTime()) < afterFail {
		return nil
	}
	next := m.file("cloudflared.next")
	defer os.Remove(next)
	defer os.Remove(next + ".new") // half a download
	defer os.Remove(next + ".old")
	if err := copyProgram(using, next); err != nil {
		return err
	}
	limited, cancel := context.WithTimeout(ctx, updateLimit)
	defer cancel()
	out, err := exec.CommandContext(limited, next, "update").CombinedOutput()
	var exit *exec.ExitError
	if err == nil {
		m.noteUpdate("")
		return nil
	} else if errors.Is(err, os.ErrPermission) {
		return errors.New("the data folder doesn't allow programs to run in it")
	} else if !errors.As(err, &exit) || exit.ExitCode() != updated {
		return fmt.Errorf("%v %s", err, lastLine(out))
	}
	v := versionOf(next)
	if !version.Newer(v, old) || !connects(ctx, next, token, m.try) {
		if ctx.Err() == nil {
			_ = os.WriteFile(m.file("cloudflared.failed"), []byte(v), 0o600)
		}
		return fmt.Errorf("version %s did not reach Cloudflare from here, so %s stays. The next try is in a week", v, old)
	}
	if err := os.Rename(next, m.file("cloudflared")); err != nil {
		return err
	}
	m.turn.Lock()
	defer m.turn.Unlock()
	if m.asked == asked { // nobody switched it off or changed the token meanwhile
		_ = m.apply(true, token)
	}
	m.noteUpdate("Updated from " + old + " to " + v + ".")
	return nil
}

// connects says whether a connector reaches Cloudflare. It may run beside the one in use: a tunnel can have several.
func connects(ctx context.Context, bin, token string, limit time.Duration) bool {
	if limit == 0 {
		limit = tryLimit
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	cmd := command(ctx, bin, token)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) } // it finishes what it is answering already
	cmd.WaitDelay = 40 * time.Second                                         // which it gives 30 seconds
	out, err := cmd.StderrPipe()
	if err != nil || cmd.Start() != nil {
		cancel()
		return false
	}
	ok := false
	for sc := bufio.NewScanner(out); !ok && sc.Scan(); {
		ok = strings.Contains(sc.Text(), registered)
	}
	cancel()
	_, _ = io.Copy(io.Discard, out)
	_ = cmd.Wait()
	return ok
}

func copyProgram(from, to string) error {
	path, err := exec.LookPath(from)
	if err != nil {
		return err
	}
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o750); err != nil {
		return err
	}
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o750)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

func lastLine(out []byte) string {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return lines[len(lines)-1]
}
