package aitools

import (
	"context"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/ollama"
	"github.com/zachcurry13/novelcheck/internal/safe"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// keepFor turns the setting into Ollama's keep_alive: "" leaves Ollama's own 5 minutes alone.
func keepFor(setting string) string {
	switch strings.ToLower(strings.TrimSpace(setting)) {
	case "1h":
		return "1h"
	case "always":
		return "-1"
	}
	return ""
}

// touched says whether a real request just used a model. Ollama resets a model's unload time to now+5 minutes
// on every use, so an unload time within 6 minutes that is not the one seen last time means a fresh use, while
// the same time counting down means nobody asked and the model should be left to unload.
func touched(prev string, seen bool, expires string, now time.Time) bool {
	at, err := time.Parse(time.RFC3339Nano, expires)
	if err != nil || at.Sub(now) > 6*time.Minute {
		return false
	}
	return !seen || prev != expires
}

// keepWarm runs once a minute: for each model that was just used it stretches the unload time to the chosen
// keep-warm setting. It never loads a model by itself, so a model nobody uses still unloads.
func (s *Service) keepWarm(ctx context.Context) {
	last := map[string]string{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Minute):
		}
		keep := keepFor(s.Store.Setting(store.KeyKeepWarm))
		if keep == "" {
			continue
		}
		_ = safe.Run("keep models warm", func() error {
			for _, base := range s.localServers() {
				loaded, err := ollama.PS(ctx, base)
				if err != nil {
					continue
				}
				for _, l := range loaded {
					id := base + "|" + l.Name
					prev, seen := last[id]
					last[id] = l.ExpiresAt
					if touched(prev, seen, l.ExpiresAt, time.Now()) {
						_ = ollama.KeepLoaded(ctx, base, l.Name, keep)
					}
				}
			}
			return nil
		})
	}
}

// localServers are the Ollama addresses of the machines in use, each once.
func (s *Service) localServers() []string {
	var out []string
	seen := map[string]bool{}
	for _, ai := range s.machines() {
		if ai.Provider == "anthropic" || !llm.IsLocal(ai.BaseURL) {
			continue
		}
		if base, err := ollama.Normalize(ai.BaseURL); err == nil && !seen[base] {
			seen[base] = true
			out = append(out, base)
		}
	}
	return out
}
