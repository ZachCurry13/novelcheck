// Package tunnel runs Cloudflare's connector (cloudflared) inside the
// NovelCheck container so the app can be reached from outside the home
// network without opening router ports. The admin pastes a tunnel token from
// the Cloudflare dashboard; this package keeps the connector running.
package tunnel

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// States reported to the admin panel.
const (
	StateOff        = "off"
	StateStarting   = "starting"
	StateConnected  = "connected"
	StateRetrying   = "retrying"
	StateNotInstall = "not_installed"
)

type Status struct {
	Installed bool     `json:"installed"`
	State     string   `json:"state"`
	LastError string   `json:"last_error,omitempty"`
	Since     string   `json:"since,omitempty"`
	Log       []string `json:"log"`
	Version   string   `json:"version,omitempty"`
	Checked   string   `json:"checked,omitempty"` // when a newer connector was last looked for (update.go)
	Note      string   `json:"note,omitempty"`    // what came of it, unless there was nothing newer
}

// Manager supervises one cloudflared process.
type Manager struct {
	Binary string // path or name of the bundled cloudflared (default "cloudflared")
	Dir    string // where a newer one is kept (update.go); "" = only the bundled one is ever used
	// Updates says whether a newer one is wanted (nil = no). Without it the bundled one is used.
	Updates func() bool
	// OnChange, if set, is called when the state changes (for notifications).
	OnChange func(state, lastErr string)

	turn  sync.Mutex // one start or stop at a time
	asked int        // how often a person or a start of NovelCheck changed what should run
	try   time.Duration

	mu      sync.Mutex
	cancel  context.CancelFunc
	done    chan struct{}
	state   string
	lastErr string
	since   time.Time
	log     []string
	token   string
	using   string // the connector that runs, and its version
	version string
	checked time.Time
	note    string
}

func New() *Manager { return &Manager{Binary: "cloudflared", state: StateOff} }

// Installed reports whether the cloudflared binary is available.
func (m *Manager) Installed() bool {
	_, err := exec.LookPath(m.Binary)
	return err == nil
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := Status{Installed: m.Installed(), State: m.state, LastError: m.lastErr, Log: append([]string{}, m.log...), Version: m.version, Note: m.note}
	if !st.Installed {
		st.State = StateNotInstall
	}
	if !m.since.IsZero() {
		st.Since = m.since.UTC().Format(time.RFC3339)
	}
	if !m.checked.IsZero() {
		st.Checked = m.checked.UTC().Format(time.RFC3339)
	}
	return st
}

// Version is the connector's version ("" when there is none), also while the tunnel is off.
func (m *Manager) Version() string {
	m.mu.Lock()
	unknown := m.using == ""
	m.mu.Unlock()
	if unknown {
		m.choose()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.version
}

func (m *Manager) set(state, errMsg string) {
	m.mu.Lock()
	changed := m.state != state
	m.state, m.since = state, time.Now()
	if errMsg != "" {
		m.lastErr = errMsg
	}
	lastErr, cb := m.lastErr, m.OnChange
	m.mu.Unlock()
	if changed && cb != nil {
		cb(state, lastErr)
	}
}

func (m *Manager) addLog(line string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.log = append(m.log, line)
	if len(m.log) > 40 {
		m.log = m.log[len(m.log)-40:]
	}
}

// Apply starts, restarts, or stops the connector to match the settings.
func (m *Manager) Apply(enabled bool, token string) error {
	m.turn.Lock()
	defer m.turn.Unlock()
	m.mu.Lock()
	m.asked++
	m.mu.Unlock()
	return m.apply(enabled, token)
}

func (m *Manager) apply(enabled bool, token string) error {
	m.stop()
	m.choose()
	if !enabled {
		return nil
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return errors.New("paste the tunnel token from Cloudflare first")
	}
	if !m.Installed() {
		return errors.New("cloudflared is not installed in this container")
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	m.mu.Lock()
	m.cancel, m.done, m.lastErr, m.log, m.token = cancel, done, "", nil, token
	m.mu.Unlock()
	m.set(StateStarting, "")
	go m.supervise(ctx, token, done)
	return nil
}

// Stop shuts the connector down and waits for it to exit.
func (m *Manager) Stop() {
	m.turn.Lock()
	defer m.turn.Unlock()
	m.mu.Lock()
	m.asked++
	m.mu.Unlock()
	m.stop()
}

func (m *Manager) stop() {
	m.mu.Lock()
	cancel, done := m.cancel, m.done
	m.cancel, m.done = nil, nil
	m.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
	m.set(StateOff, "")
}
