package llm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// AskError is every model failing. Reached says at least one AI answered (badly) or refused the text, instead of being
// switched off, out of reach or busy: then asking again with the same text will not help. Unusable says that an answer came
// but was no use, or that the text was too long for the AI: then less text may do.
type AskError struct {
	msg      string
	Reached  bool
	Unusable bool
}

func (e *AskError) Error() string { return e.msg }

// Ask sends one question to each AI in ais (the main one, then the backup),
// each model in order, until parse accepts an answer. It returns the model
// that answered. Token use is recorded against bookID (0 for none).
func Ask(ctx context.Context, st *store.Store, ais []store.AIConfig, bookID int64, system, user string, parse func(string) error) (string, error) {
	var errs []string
	reached, unusable := false, false
	for _, ai := range ais {
		client := New(ai.Provider, ai.BaseURL, ai.APIKey, ai.JSONMode)
		for _, model := range ai.Models {
			cctx, cancel := context.WithTimeout(ctx, Timeout(ai.BaseURL, st.SettingInt(store.KeyLLMTimeoutSeconds)))
			start := time.Now()
			out, usage, err := client.Complete(cctx, model, system, user)
			cancel()
			if usage.Total() > 0 {
				_ = st.RecordUsageCost(bookID, model, usage.PromptTokens, usage.CompletionTokens, ai, time.Since(start))
			}
			if err == nil || !(HostDown(err) || Busy(err)) {
				reached = true
			}
			unusable = unusable || err == nil || TooLong(err)
			why := "error"
			if err == nil {
				if err = parse(out); err == nil {
					noteRun(ctx, st, model, time.Since(start), nil, "")
					return model, nil
				}
				why = "unusable answer"
			}
			noteRun(ctx, st, model, time.Since(start), err, why)
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			errs = append(errs, fmt.Sprintf("%s AI (%s): %v", ai.Name, model, err))
		}
	}
	if len(errs) == 0 {
		return "", errors.New("no AI is set up")
	}
	return "", &AskError{msg: strings.Join(errs, "; "), Reached: reached, Unusable: unusable}
}

// noteRun records how a model did, so Admin can say which one keeps failing. A server that is down, busy or
// given too much text says nothing about the model, so those tries are not counted.
func noteRun(ctx context.Context, st *store.Store, model string, took time.Duration, err error, why string) {
	if err != nil && (ctx.Err() != nil || HostDown(err) || Busy(err) || TooLong(err)) {
		return
	}
	_ = st.RecordRun(model, err == nil, took, why)
}
