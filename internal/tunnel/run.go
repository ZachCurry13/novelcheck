package tunnel

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

const registered = "Registered tunnel connection" // what the connector logs when it has reached Cloudflare

// supervise runs cloudflared and restarts it with backoff if it exits.
func (m *Manager) supervise(ctx context.Context, token string, done chan struct{}) {
	defer close(done)
	backoff, never := 5*time.Second, 0 // never: how often in a row it stopped without having connected
	for ctx.Err() == nil {
		started := time.Now()
		connected, err := m.runOnce(ctx, token)
		if ctx.Err() != nil {
			return
		}
		if never++; connected {
			never = 0
		} else if never == 3 {
			m.fallBack()
		}
		msg := "connector stopped"
		if err != nil {
			msg = err.Error()
		}
		m.set(StateRetrying, msg)
		if time.Since(started) > 2*time.Minute {
			backoff = 5 * time.Second // it was healthy for a while; retry quickly
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 5*time.Minute)
	}
}

// command is a connector ready to run. The token goes in the environment, not argv, so it never shows up in process
// listings or logs.
func command(ctx context.Context, bin, token string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, "tunnel", "--no-autoupdate", "run")
	cmd.Env = append(os.Environ(), "TUNNEL_TOKEN="+token)
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

func (m *Manager) runOnce(ctx context.Context, token string) (connected bool, err error) {
	m.mu.Lock()
	bin := m.using
	m.mu.Unlock()
	cmd := command(ctx, bin, token)
	out, err := cmd.StderrPipe()
	if err != nil {
		return false, err
	}
	cmd.Stdout = cmd.Stderr
	if err := cmd.Start(); err != nil {
		return false, err
	}
	connected = m.watch(out)
	return connected, cmd.Wait()
}

// watch reads cloudflared's log, keeps a tail for the admin panel, and
// detects when a connection to Cloudflare is established.
func (m *Manager) watch(r io.Reader) (connected bool) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		m.addLog(line)
		switch {
		case strings.Contains(line, registered):
			connected = true
			m.set(StateConnected, "")
		case strings.Contains(line, "Unauthorized") || strings.Contains(line, "invalid token") ||
			strings.Contains(line, "Provided Tunnel token is not valid"):
			m.set(StateRetrying, "Cloudflare rejected the tunnel token; copy it again from the dashboard")
		}
	}
	return connected
}
