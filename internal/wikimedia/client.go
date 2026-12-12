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
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	WDQSEndpoint    = "https://query.wikidata.org/sparql"
	WikidataAPI     = "https://www.wikidata.org/w/api.php"
	CommonsAPI      = "https://commons.wikimedia.org/w/api.php"
	DefaultUA       = "fleet-flow-ingest/0.1 (hobby project; one request at a time)"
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
	u := endpoint + "?" + params.Encode()
	backoff := initialBackoff
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		c.wait(ctx)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", c.UserAgent)
		req.Header.Set("Accept", accept)
		c.Requests++
		resp, err := c.HTTP.Do(req)
		c.last = time.Now()
		if err != nil {
			lastErr = err
			if !sleepCtx(ctx, backoff) {
				return ctx.Err()
			}
			backoff *= 2
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, responseLimitMB<<20))
		resp.Body.Close()
		switch {
		case resp.StatusCode == http.StatusOK && readErr == nil:
			if err := json.Unmarshal(body, out); err != nil {
				return fmt.Errorf("decode %s: %w", endpoint, err)
			}
			return nil
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable:
			wait := retryAfter(resp.Header.Get("Retry-After"), backoff)
			lastErr = fmt.Errorf("%s: HTTP %d, retrying in %s", endpoint, resp.StatusCode, wait)
			if !sleepCtx(ctx, wait) {
				return ctx.Err()
			}
			backoff *= 2
		case resp.StatusCode >= 500:
			lastErr = fmt.Errorf("%s: HTTP %d", endpoint, resp.StatusCode)
			if !sleepCtx(ctx, backoff) {
				return ctx.Err()
			}
			backoff *= 2
		default:
			snippet := string(body)
			if len(snippet) > 300 {
				snippet = snippet[:300]
			}
			return fmt.Errorf("%s: HTTP %d: %s", endpoint, resp.StatusCode, snippet)
		}
	}
	return fmt.Errorf("giving up after %d attempts: %w", maxAttempts, lastErr)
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
