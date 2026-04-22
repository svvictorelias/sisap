// Package ct contains a minimal RFC 6962 CT log client. It only implements
// the subset of endpoints the PoC needs: GetSTH and GetEntries.
package ct

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to an RFC 6962 CT log. Zero value is invalid; use NewClient.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient returns a CT client rooted at baseURL (must include the log path,
// for example https://ct.cloudflare.com/logs/nimbus2026/). Each request
// inherits the caller context so deadlines and cancellation propagate.
func NewClient(baseURL string, timeout time.Duration) *Client {
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: timeout},
	}
}

// STH is the decoded `get-sth` response (RFC 6962 §4.3).
type STH struct {
	TreeSize          int64  `json:"tree_size"`
	Timestamp         uint64 `json:"timestamp"`
	SHA256RootHash    string `json:"sha256_root_hash"`
	TreeHeadSignature string `json:"tree_head_signature"`
}

// GetEntriesResponse is the decoded `get-entries` response (RFC 6962 §4.6).
type GetEntriesResponse struct {
	Entries []RawLogEntry `json:"entries"`
}

// RawLogEntry is a single entry from `get-entries` containing base64 blobs.
type RawLogEntry struct {
	LeafInput string `json:"leaf_input"`
	ExtraData string `json:"extra_data"`
}

// GetSTH fetches the latest Signed Tree Head.
func (c *Client) GetSTH(ctx context.Context) (*STH, error) {
	var sth STH
	if err := c.getJSON(ctx, "ct/v1/get-sth", nil, &sth); err != nil {
		return nil, fmt.Errorf("ct: get-sth: %w", err)
	}
	return &sth, nil
}

// GetEntries fetches the log entries in the inclusive range [start, end].
// The server may return fewer entries than requested.
func (c *Client) GetEntries(ctx context.Context, start, end int64) (*GetEntriesResponse, error) {
	if start < 0 || end < start {
		return nil, fmt.Errorf("ct: invalid range [%d, %d]", start, end)
	}
	q := url.Values{}
	q.Set("start", fmt.Sprintf("%d", start))
	q.Set("end", fmt.Sprintf("%d", end))

	var resp GetEntriesResponse
	if err := c.getJSON(ctx, "ct/v1/get-entries", q, &resp); err != nil {
		return nil, fmt.Errorf("ct: get-entries: %w", err)
	}
	return &resp, nil
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "bpm-monitor/0.1 (+https://github.com/sisap/bpm)")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return nil
}
