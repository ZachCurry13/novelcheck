// Package readwise sends a person's highlights to Readwise (readwise.io), which keeps them with the rest of their
// reading notes. It only ever sends the text, note, book title and author the person already made, with the
// person's own access token.
package readwise

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// BaseURL is Readwise's address (changed by tests).
var BaseURL = "https://readwise.io/api/v2"

// Item is one highlight in the form Readwise takes.
type Item struct {
	Text        string `json:"text"`
	Title       string `json:"title"`
	Author      string `json:"author,omitempty"`
	SourceType  string `json:"source_type"`
	Note        string `json:"note,omitempty"`
	Location    int    `json:"location,omitempty"`
	HighlightAt string `json:"highlighted_at,omitempty"`
}

const batch = 100

var client = &http.Client{Timeout: 20 * time.Second}

func call(ctx context.Context, token, method, path string, body []byte) (int, error) {
	req, err := http.NewRequestWithContext(ctx, method, BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Token "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
	return res.StatusCode, nil
}

// Check says whether the token is accepted.
func Check(ctx context.Context, token string) error {
	code, err := call(ctx, token, "GET", "/auth/", nil)
	if err != nil {
		return fmt.Errorf("could not reach Readwise: %w", err)
	}
	if code != http.StatusNoContent && code != http.StatusOK {
		return errors.New("Readwise did not accept that token")
	}
	return nil
}

// Send posts the highlights in batches of 100. It stops at the first failure and says how many went through.
func Send(ctx context.Context, token string, items []Item) (int, error) {
	sent := 0
	for len(items) > 0 {
		n := min(batch, len(items))
		b, _ := json.Marshal(map[string]any{"highlights": items[:n]})
		code, err := call(ctx, token, "POST", "/highlights/", b)
		if err != nil {
			return sent, fmt.Errorf("could not reach Readwise: %w", err)
		}
		if code == http.StatusTooManyRequests {
			return sent, errors.New("Readwise asked to slow down; the rest goes next time")
		}
		if code/100 != 2 {
			return sent, fmt.Errorf("Readwise answered %d", code)
		}
		sent += n
		items = items[n:]
	}
	return sent, nil
}
