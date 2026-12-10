package transferbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

// Client talks to the qBittorrent WebUI v2 API. Call Login before other methods.
type Client struct {
	baseURL  string
	username string
	password string
	http     *http.Client
}

// TransferStatus is one torrent as reported by /api/v2/torrents/info.
type TransferStatus struct {
	Hash        string  `json:"hash"`
	Name        string  `json:"name"`
	Progress    float64 `json:"progress"` // 0.0 to 1.0
	State       string  `json:"state"`
	ContentPath string  `json:"content_path"`
}

// NewClient returns a Client for the WebUI at baseURL (for example
// "http://host:8080"). Its cookie jar keeps the SID session cookie.
func NewClient(baseURL, username, password string) *Client {
	jar, _ := cookiejar.New(nil) // cannot fail with nil options
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		http:     &http.Client{Jar: jar, Timeout: 30 * time.Second},
	}
}

// Login authenticates and stores the SID cookie for later calls.
func (c *Client) Login(ctx context.Context) error {
	form := url.Values{"username": {c.username}, "password": {c.password}}
	body, err := c.send(ctx, http.MethodPost, "/api/v2/auth/login",
		"application/x-www-form-urlencoded", strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("login: %w", err)
	}
	if strings.TrimSpace(string(body)) != "Ok." {
		return fmt.Errorf("login: rejected: %q", body)
	}
	return nil
}

// SubmitURI adds a magnet URI or HTTP(S) torrent link. Empty category or
// savePath leave qBittorrent's defaults in place.
func (c *Client) SubmitURI(ctx context.Context, uri, category, savePath string) error {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fields := [][2]string{{"urls", uri}, {"category", category}, {"savepath", savePath}}
	for _, f := range fields {
		if f[1] == "" {
			continue
		}
		if err := w.WriteField(f[0], f[1]); err != nil {
			return fmt.Errorf("submit: %w", err)
		}
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("submit: %w", err)
	}
	body, err := c.send(ctx, http.MethodPost, "/api/v2/torrents/add", w.FormDataContentType(), &buf)
	if err != nil {
		return fmt.Errorf("submit: %w", err)
	}
	if strings.TrimSpace(string(body)) == "Fails." {
		return fmt.Errorf("submit: qBittorrent rejected the link")
	}
	return nil
}

// GetStatus lists torrents in category. qBittorrent treats an empty
// category as "uncategorized torrents only".
func (c *Client) GetStatus(ctx context.Context, category string) ([]TransferStatus, error) {
	q := url.Values{"category": {category}}
	body, err := c.send(ctx, http.MethodGet, "/api/v2/torrents/info?"+q.Encode(), "", nil)
	if err != nil {
		return nil, fmt.Errorf("status: %w", err)
	}
	var out []TransferStatus
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("status: decode: %w", err)
	}
	return out, nil
}

// send performs one request and returns the size-limited body of a 200 reply.
func (c *Client) send(ctx context.Context, method, path, contentType string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		// 403 here usually means not logged in or the session expired.
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}
	return data, nil
}
