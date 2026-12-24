package llm

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"unicode"
)

// HostDown reports whether err means the AI server can't answer at all
// right now: it couldn't be reached (switched off, wrong address) or it
// didn't answer in time. Its other models are skipped then, so a dead or
// stuck server doesn't cost a wait per model before the backup AI.
func HostDown(err error) bool {
	var op *net.OpError
	if errors.As(err, &op) && op.Op == "dial" {
		return true
	}
	var dns *net.DNSError
	return errors.As(err, &dns) || errors.Is(err, context.DeadlineExceeded)
}

// Busy reports whether err is the service saying it is too busy right now (429 or 503, like Gemini's "high demand").
func Busy(err error) bool { return errors.Is(err, errBusy) }

// TooLong reports whether the AI refused the request for not fitting its
// context window ("exceeds the available context size", "maximum context
// length", "input length exceeds the context length").
func TooLong(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "context") && (strings.Contains(msg, "exceed") || strings.Contains(msg, "maximum") ||
		strings.Contains(msg, "too long") || strings.Contains(msg, "n_ctx"))
}

type wholeKey struct{}

// Whole asks for an error (see TooLong) instead of an answer when an AI on the home network read only part of the text, for
// callers that can ask again with less of it. Ollama drops the beginning of a request that is too long for its context, the
// instructions included, and answers the rest as if nothing was wrong. Only its token count shows it.
func Whole(ctx context.Context) context.Context { return context.WithValue(ctx, wholeKey{}, true) }

// readWhole is that error, or nil: the server counted clearly fewer tokens than the text must have.
// shortcut: a small cut is not noticed (Ollama 0.40 keeps half of its context, which is); if a server cuts less, compare
// with the context's own size.
func readWhole(ctx context.Context, baseURL string, u Usage, text string) error {
	if ctx.Value(wholeKey{}) == nil || !IsLocal(baseURL) || u.PromptTokens == 0 || u.PromptTokens*10 >= fewestTokens(text)*9 {
		return nil
	}
	return fmt.Errorf("the text exceeds the AI's context: it read only the last %d tokens", u.PromptTokens)
}

// fewestTokens is the least number of tokens a text can have: one for each word, each number and each sign before a space,
// though most texts have more.
func fewestTokens(text string) int {
	kind := func(r rune) int {
		switch {
		case unicode.IsSpace(r):
			return 0
		case unicode.IsLetter(r) || unicode.IsMark(r):
			return 1
		case unicode.IsDigit(r):
			return 2
		}
		return 3
	}
	n, was := 0, 0
	for _, r := range text + " " {
		k := kind(r)
		if k != was && (k == 1 || k == 2 || k == 0 && was == 3) {
			n++
		}
		was = k
	}
	return n
}

// Reasoning reports whether a model thinks before it answers (DeepSeek-R1,
// QwQ, Qwen3, gpt-oss, o1/o3…): it needs room for its thinking, which is
// stripped from the answer (stripThinking).
func Reasoning(model string) bool {
	m := strings.ToLower(model)
	for _, k := range []string{"deepseek-r1", "-r1", "r1:", "qwq", "qwen3", "gpt-oss", "magistral", "reason", "think", "o1-", "o3", "o4-mini"} {
		if strings.Contains(m, k) {
			return true
		}
	}
	return m == "o1" || strings.HasPrefix(m, "o1:")
}

// MaxTokens is how long an answer may be: a verdict is a few hundred tokens,
// plus a reasoning model's thinking.
func MaxTokens(model string) int {
	if Reasoning(model) {
		return 4000
	}
	return 600
}
