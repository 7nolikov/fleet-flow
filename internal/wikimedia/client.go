// Package wikimedia is a small, polite client for the Wikidata Query Service,
// the Wikidata Action API and the Commons Action API.
//
// Etiquette (ADR-010): one request at a time, a fixed pause between requests,
// Retry-After honoured on 429/503, bounded exponential backoff otherwise.
package wikimedia

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	WDQSEndpoint = "https://query.wikidata.org/sparql"
	WikidataAPI  = "https://www.wikidata.org/w/api.php"
	CommonsAPI   = "https://commons.wikimedia.org/w/api.php"
	// DefaultUA follows Wikimedia's User-Agent policy: client/version (contact) library.
	// The contact is the public repository; issues reach the owner (ADR-010).
	DefaultUA       = "fleet-flow/1.0 (https://github.com/7nolikov/fleet-flow; contact: GitHub issues) Go-http-client"
	defaultPause    = 250 * time.Millisecond
	maxAttempts     = 6
	maxRetryAfter   = 5 * time.Minute
	initialBackoff  = 2 * time.Second
	responseLimitMB = 64
)

// Client performs sequential GET requests with retries.
type Client struct {
	HTTP      *http.Client
	UserAgent string
	Pause     time.Duration
	Requests  int // total HTTP requests sent, including retries

	last time.Time
}

func New(userAgent string) *Client {
	if userAgent == "" {
		userAgent = DefaultUA
	}
	return &Client{
		HTTP:      &http.Client{Timeout: 120 * time.Second},
		UserAgent: userAgent,
		Pause:     defaultPause,
	}
}

// GetJSON fetches endpoint?params and decodes the JSON body into out.
func (c *Client) GetJSON(ctx context.Context, endpoint string, params url.Values, accept string, out any) error {
	r, err := c.Fetch(ctx, http.MethodGet, endpoint+"?"+params.Encode(), accept)
	if err != nil {
		return err
	}
	if r.Status != http.StatusOK {
		snippet := string(r.Body)
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return fmt.Errorf("%s: HTTP %d: %s", endpoint, r.Status, snippet)
	}
	if err := json.Unmarshal(r.Body, out); err != nil {
		return fmt.Errorf("decode %s: %w", endpoint, err)
	}
	return nil
}

// Response is a completed HTTP exchange. Body is empty for HEAD.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// Fetch sends one request (GET or HEAD) with the client's pacing and retries.
// 429/503 honour Retry-After; other 5xx and transport errors back off
// exponentially. Any other status is returned to the caller, not retried.
func (c *Client) Fetch(ctx context.Context, method, u, accept string) (*Response, error) {
	backoff := initialBackoff
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		c.wait(ctx)
		req, err := http.NewRequestWithContext(ctx, method, u, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.UserAgent)
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		c.Requests++
		resp, err := c.HTTP.Do(req)
		c.last = time.Now()
		if err != nil {
			lastErr = err
			if !sleepCtx(ctx, backoff) {
				return nil, ctx.Err()
			}
			backoff *= 2
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, responseLimitMB<<20))
		resp.Body.Close()
		switch {
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable:
			wait := retryAfter(resp.Header.Get("Retry-After"), backoff)
			lastErr = fmt.Errorf("%s: HTTP %d", u, resp.StatusCode)
			log.Printf("HTTP %d (Retry-After %q): waiting %s before retrying %s %s",
				resp.StatusCode, resp.Header.Get("Retry-After"), wait, method, u)
			if !sleepCtx(ctx, wait) {
				return nil, ctx.Err()
			}
			backoff *= 2
		case resp.StatusCode >= 500 || readErr != nil:
			lastErr = fmt.Errorf("%s: HTTP %d (read error: %v)", u, resp.StatusCode, readErr)
			if !sleepCtx(ctx, backoff) {
				return nil, ctx.Err()
			}
			backoff *= 2
		default:
			return &Response{Status: resp.StatusCode, Header: resp.Header, Body: body}, nil
		}
	}
	return nil, fmt.Errorf("giving up after %d attempts: %w", maxAttempts, lastErr)
}

func (c *Client) wait(ctx context.Context) {
	if c.last.IsZero() {
		return
	}
	if d := c.Pause - time.Since(c.last); d > 0 {
		sleepCtx(ctx, d)
	}
}

func retryAfter(header string, fallback time.Duration) time.Duration {
	if secs, err := strconv.Atoi(header); err == nil && secs >= 0 {
		d := time.Duration(secs) * time.Second
		if d > maxRetryAfter {
			d = maxRetryAfter
		}
		if d < time.Second {
			d = time.Second
		}
		return d
	}
	return fallback
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
