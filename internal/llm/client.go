// Package llm is a minimal OpenAI-compatible chat-completions client. It works
// with OpenAI, Gemini's OpenAI-compatible endpoint, Anthropic's compatibility
// layer, and local Ollama / vLLM servers.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	BaseURL  string // e.g. https://api.openai.com/v1 or http://ollama:11434/v1
	APIKey   string
	JSONMode bool // send response_format=json_object (disable for servers that reject it)
	HTTP     *http.Client
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

func (u Usage) Total() int { return u.PromptTokens + u.CompletionTokens }

// UnmarshalJSON reads an answer's token counts. Gemini's OpenAI-style answers
// leave its thinking out of completion_tokens but count it in total_tokens,
// and Google bills thinking as output: the difference is counted as output,
// so the money spent isn't shown too low. (OpenAI's own total adds up.)
func (u *Usage) UnmarshalJSON(b []byte) error {
	var raw struct {
		Prompt     int `json:"prompt_tokens"`
		Completion int `json:"completion_tokens"`
		Total      int `json:"total_tokens"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	u.PromptTokens, u.CompletionTokens = raw.Prompt, raw.Completion
	if extra := raw.Total - raw.Prompt - raw.Completion; extra > 0 {
		u.CompletionTokens += extra
	}
	return nil
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model           string  `json:"model"`
	Messages        []any   `json:"messages"` // message, or partsMessage for images
	Temperature     float64 `json:"temperature"`
	MaxTokens       int     `json:"max_tokens,omitempty"`
	ResponseFormat  any     `json:"response_format,omitempty"`
	ReasoningEffort string  `json:"reasoning_effort,omitempty"` // Gemini (see sendOnce) and local thinking models (see sendUnthinking)
}

// isGemini: Google's OpenAI-compatible endpoint. Its models think before
// answering (Gemini 3 always does), and the thinking counts against the
// answer's length, so requests get a low thinking setting and more room.
func isGemini(baseURL string) bool {
	return strings.Contains(baseURL, "generativelanguage.googleapis.com")
}

// geminiMinTokens leaves room for Gemini's thinking plus the answer.
const geminiMinTokens = 8192

type chatResponse struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
	Usage Usage `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Complete sends a system+user prompt and returns the assistant text and usage.
func (c *Client) Complete(ctx context.Context, model, system, user string) (string, Usage, error) {
	if strings.TrimSpace(c.BaseURL) == "" || strings.TrimSpace(model) == "" {
		return "", Usage{}, errors.New("LLM base URL and model must be configured")
	}
	ask := c.send
	if IsQuick(ctx) {
		ask = c.sendUnthinking
	}
	out, u, err := ask(ctx, chatRequest{
		Model:       model,
		Messages:    []any{message{"system", system}, message{"user", user}},
		Temperature: 0,
		MaxTokens:   MaxTokens(model),
	})
	if err == nil {
		err = readWhole(ctx, c.BaseURL, u, system+" "+user)
	}
	return out, u, err
}

// sendUnthinking is send for what needs no thinking or has a person waiting: a local thinking model answers in about a second
// instead of up to a minute (and sometimes never). If the server refuses the setting, it is asked again without it.
func (c *Client) sendUnthinking(ctx context.Context, req chatRequest) (string, Usage, error) {
	if Reasoning(req.Model) && IsLocal(c.BaseURL) {
		req.ReasoningEffort = "none"
		if out, usage, err := c.send(ctx, req); err == nil && strings.TrimSpace(out) != "" {
			return out, usage, nil
		}
		req.ReasoningEffort = ""
	}
	return c.send(ctx, req)
}

// errBusy marks an answer of "busy, try again" (429 or 503: Gemini's "high
// demand", for one). send waits and tries again before giving up.
var errBusy = errors.New("the AI service is busy")

// busyWaits are the pauses before each retry (so up to 4 tries).
var busyWaits = []time.Duration{3 * time.Second, 8 * time.Second, 20 * time.Second}

// send posts a chat request, trying again a few times while the service says
// it's busy, and returns the assistant text and usage.
func (c *Client) send(ctx context.Context, body chatRequest) (string, Usage, error) {
	if err := rested(c.BaseURL, body.Model); err != nil { // its daily quota is used up: not asked until it resets
		return "", Usage{}, err
	}
	for try := 0; ; try++ {
		out, u, err := c.sendOnce(ctx, body)
		if quotaRest(err) > 0 { // "retry in 4 hours": no point trying again now
			return out, u, noteQuota(c.BaseURL, body.Model, err)
		}
		if err == nil || !errors.Is(err, errBusy) || try >= len(busyWaits) || IsQuick(ctx) {
			return out, u, err
		}
		select {
		case <-ctx.Done():
			return out, u, err
		case <-time.After(busyWaits[try]):
		}
	}
}

// busy wraps err so send retries it when the status says "busy".
func busy(status int, err error) error {
	if status == http.StatusServiceUnavailable || status == http.StatusTooManyRequests {
		return fmt.Errorf("%w: %w", errBusy, err)
	}
	return err
}

func (c *Client) sendOnce(ctx context.Context, body chatRequest) (string, Usage, error) {
	if c.JSONMode {
		body.ResponseFormat = map[string]string{"type": "json_object"}
	}
	if f := schemaFormat(ctx); f != nil && !isGemini(c.BaseURL) {
		body.ResponseFormat = f
	}
	if isGemini(c.BaseURL) {
		if strings.HasPrefix(strings.ToLower(body.Model), "gemini") {
			body.ReasoningEffort = "low" // accepted by every Gemini 2.5 and 3 model; Google's Gemma models refuse it (400)
		}
		body.MaxTokens = max(body.MaxTokens, geminiMinTokens)
	}
	buf, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(c.BaseURL, "/")+"/chat/completions", bytes.NewReader(buf))
	if err != nil {
		return "", Usage{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{} // callers set the deadline on ctx (see Timeout)
	}
	resp, err := hc.Do(req)
	if err != nil {
		return "", Usage{}, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", Usage{}, err
	}
	var cr chatResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		// Gemini sends its errors as a list: [{"error": {"message": …}}].
		var list []chatResponse
		if json.Unmarshal(raw, &list) == nil && len(list) > 0 && list[0].Error != nil {
			return "", Usage{}, busy(resp.StatusCode, fmt.Errorf("LLM error (%s): %s", resp.Status, list[0].Error.Message))
		}
		return "", Usage{}, busy(resp.StatusCode, fmt.Errorf("LLM %s: %s", resp.Status, truncate(string(raw), 200)))
	}
	if cr.Error != nil {
		return "", cr.Usage, busy(resp.StatusCode, fmt.Errorf("LLM error: %s", cr.Error.Message))
	}
	if resp.StatusCode != http.StatusOK {
		return "", cr.Usage, busy(resp.StatusCode, fmt.Errorf("LLM %s", resp.Status))
	}
	if len(cr.Choices) == 0 {
		return "", cr.Usage, errors.New("LLM returned no choices")
	}
	out, err := stripThinking(cr.Choices[0].Message.Content)
	return out, cr.Usage, err
}

// ErrOnlyThinking means a reasoning model ran out of room before answering.
var ErrOnlyThinking = errors.New("the AI model used its whole answer thinking (a reasoning model such as DeepSeek-R1); choose a model without a thinking step")

// stripThinking drops the <think>…</think> notes reasoning models (DeepSeek-R1,
// QwQ) write before their answer: they can contain "{", which would confuse
// the JSON readers. Some templates open the notes in the prompt, so the
// answer is whatever follows the last closing tag.
func stripThinking(s string) (string, error) {
	if i := strings.LastIndex(s, "</think>"); i >= 0 {
		return strings.TrimSpace(s[i+len("</think>"):]), nil
	}
	if strings.Contains(s, "<think>") {
		return "", ErrOnlyThinking
	}
	return s, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
