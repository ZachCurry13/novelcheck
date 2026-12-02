package aitools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/ollama"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// overnight is when automatic updates may run, on the server's clock (1:00 up to 5:00).
func overnight(t time.Time) bool { return t.Hour() >= 1 && t.Hour() < 5 }

// previousName is where the old version waits while an update is tried.
func previousName(model string) string {
	if !strings.Contains(model, ":") {
		return model + ":novelcheck-previous"
	}
	return model + "-novelcheck-previous"
}

// applyUpdates pulls the pending model updates when the owner switched that on and it is the small hours. Each
// model's old version is kept under another name; if the new one then can't answer a simple question, the old
// one is put back. Only usable answers are checked; speed is not compared.
func (s *Service) applyUpdates(ctx context.Context, now time.Time) {
	if !s.Store.SettingBool(store.KeyAutoUpdate) || !overnight(now) {
		return
	}
	s.mu.Lock()
	ups := append([]ollama.Update(nil), s.updates...)
	s.mu.Unlock()
	for _, u := range ups {
		if ctx.Err() != nil {
			return
		}
		s.updateOne(ctx, u)
	}
}

func (s *Service) updateOne(ctx context.Context, u ollama.Update) {
	ai, ok := s.machineAt(u.Server)
	if !ok {
		return
	}
	prev := previousName(u.Model)
	say := func(level, msg string) { s.Store.Notify(level, "model-update", msg, "#/admin?tab=ai") }
	if err := ollama.Copy(ctx, u.Server, u.Model, prev); err != nil {
		say("warn", fmt.Sprintf("Did not update %s: could not keep a copy of the old version first (%v).", u.Model, err))
		return
	}
	defer func() { _ = ollama.Delete(context.Background(), u.Server, prev) }()
	err := ollama.Pull(u.Server, u.Model)
	if err == nil {
		err = s.answers(ctx, ai, u.Model)
	}
	if err != nil {
		if rerr := ollama.Copy(context.Background(), u.Server, prev, u.Model); rerr != nil {
			say("error", fmt.Sprintf("The new %s failed (%v) and the old version could not be put back (%v). Pull it again under Admin → AI & Scans.", u.Model, err, rerr))
			return
		}
		say("warn", fmt.Sprintf("The new %s did not work (%v), so the old version is back. It will be tried again after its next update.", u.Model, err))
		s.Updated(u.Server, u.Model)
		return
	}
	say("info", fmt.Sprintf("Updated %s overnight. It answered a test question.", u.Model))
	s.Updated(u.Server, u.Model)
}

// answers asks the model one easy question; a model that errors or says nothing fails.
func (s *Service) answers(ctx context.Context, ai store.AIConfig, model string) error {
	cctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	out, _, err := llm.New(ai.Provider, ai.BaseURL, ai.APIKey, false).Complete(cctx, model, "You answer briefly.", "Reply with the single word OK.")
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) == "" {
		return fmt.Errorf("it gave an empty answer")
	}
	return nil
}

// machineAt is the AI whose Ollama address is server.
func (s *Service) machineAt(server string) (store.AIConfig, bool) {
	for _, ai := range s.machines() {
		if base, err := ollama.Normalize(ai.BaseURL); err == nil && base == server && ai.Provider != "anthropic" {
			return ai, true
		}
	}
	return store.AIConfig{}, false
}
