// Package client is a HetrixTools API client covering the v3 REST API and the
// legacy v1/v2 token-in-path endpoints that v3 does not replace (monitor
// create/edit/delete, blacklist monitor writes, announcements, blacklist checks).
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBaseURL = "https://api.hetrixtools.com"
	maxAttempts    = 6
)

// Client talks to both API generations. Requests are paced and 429s retried so
// callers (Terraform, with its parallelism) never need to think about limits.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
	debug   func(format string, args ...any)

	v2Interval time.Duration
	v3Interval time.Duration

	mu       sync.Mutex
	limiters map[string]*limiter
}

type limiter struct {
	mu      sync.Mutex
	last    time.Time
	blocked time.Time
}

type Option func(*Client)

func WithBaseURL(u string) Option {
	return func(c *Client) {
		if strings.TrimSpace(u) != "" {
			c.baseURL = strings.TrimRight(u, "/")
		}
	}
}

func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.http = h
		}
	}
}

// WithRequestInterval sets minimum spacing between calls (0 disables, for tests).
func WithRequestInterval(d time.Duration) Option {
	return func(c *Client) { c.v2Interval, c.v3Interval = d, d }
}

// WithDebug sends request/response summaries (never the token) to f.
func WithDebug(f func(format string, args ...any)) Option {
	return func(c *Client) { c.debug = f }
}

func New(token string, opts ...Option) *Client {
	c := &Client{
		baseURL: DefaultBaseURL,
		token:   token,
		http:    &http.Client{Timeout: 60 * time.Second},
		// v1/v2: 120 requests/minute shared by every legacy endpoint. v3 is
		// limited per user and per endpoint; 500ms spacing stays well inside both.
		v2Interval: 600 * time.Millisecond,
		v3Interval: 500 * time.Millisecond,
		limiters:   map[string]*limiter{},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Error is returned for any non-success API response.
type Error struct {
	StatusCode int
	Message    string
	Body       string
}

func (e *Error) Error() string {
	switch {
	case e.Message != "":
		return fmt.Sprintf("hetrixtools: %s (HTTP %d)", e.Message, e.StatusCode)
	case e.Body != "":
		return fmt.Sprintf("hetrixtools: HTTP %d: %s", e.StatusCode, truncate(e.Body, 300))
	default:
		return fmt.Sprintf("hetrixtools: HTTP %d", e.StatusCode)
	}
}

func IsNotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.StatusCode == http.StatusNotFound
}

// ErrNotFound is returned by Get* helpers when the object does not exist.
var ErrNotFound = &Error{StatusCode: http.StatusNotFound, Message: "not found"}

func (c *Client) limiterFor(key string) *limiter {
	c.mu.Lock()
	defer c.mu.Unlock()
	l := c.limiters[key]
	if l == nil {
		l = &limiter{}
		c.limiters[key] = l
	}
	return l
}

func (l *limiter) wait(ctx context.Context, interval time.Duration) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	w := interval - time.Since(l.last)
	if b := time.Until(l.blocked); b > w {
		w = b
	}
	if w > 0 {
		if err := sleep(ctx, w); err != nil {
			return err
		}
	}
	l.last = time.Now()
	return nil
}

func (l *limiter) block(until time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if until.After(l.blocked) {
		l.blocked = until
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// request is one logical API call.
type request struct {
	method string
	path   string // v3: "/uptime-monitors"; v2: "/uptime/add/" (token inserted)
	query  url.Values
	body   any
	form   url.Values // legacy endpoints documented as form posts
	legacy bool       // v1/v2 token-in-path API
	v1     bool       // legacy endpoint lives under /v1 instead of /v2
	out    any
}

func (c *Client) do(ctx context.Context, r request) error {
	raw, err := c.doRaw(ctx, r)
	if err != nil {
		return err
	}
	if r.out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, r.out); err != nil {
		return fmt.Errorf("hetrixtools: decode %s %s response: %w (body: %s)", r.method, r.path, err, truncate(string(raw), 200))
	}
	return nil
}

func (c *Client) doRaw(ctx context.Context, r request) ([]byte, error) {
	var payload []byte
	contentType := "application/json"
	if r.form != nil {
		payload = []byte(r.form.Encode())
		contentType = "application/x-www-form-urlencoded"
	} else if r.body != nil {
		var err error
		if payload, err = json.Marshal(r.body); err != nil {
			return nil, fmt.Errorf("hetrixtools: encode request: %w", err)
		}
	}

	// Legacy calls share one bucket; each v3 endpoint also has its own, plus a
	// per-user bucket, mirroring how the API enforces its limits.
	var buckets []struct {
		l *limiter
		d time.Duration
	}
	var u string
	if r.legacy {
		ver := "/v2"
		if r.v1 {
			ver = "/v1"
		}
		u = c.baseURL + ver + "/" + url.PathEscape(c.token) + "/" + strings.TrimLeft(r.path, "/")
		buckets = append(buckets, struct {
			l *limiter
			d time.Duration
		}{c.limiterFor("legacy"), c.v2Interval})
	} else {
		u = c.baseURL + "/v3/" + strings.TrimLeft(r.path, "/")
		buckets = append(buckets,
			struct {
				l *limiter
				d time.Duration
			}{c.limiterFor("v3-user"), c.v3Interval},
			struct {
				l *limiter
				d time.Duration
			}{c.limiterFor("v3 " + r.method + " " + endpointKey(r.path)), c.v3Interval})
	}
	if len(r.query) > 0 {
		u += "?" + r.query.Encode()
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		for _, b := range buckets {
			if err := b.l.wait(ctx, b.d); err != nil {
				return nil, err
			}
		}
		req, err := http.NewRequestWithContext(ctx, r.method, u, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		if payload != nil {
			req.Header.Set("Content-Type", contentType)
		}
		if !r.legacy {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			// Network errors are retried for reads only: a write may have landed.
			if r.method != http.MethodGet || attempt == maxAttempts-1 {
				return nil, redactToken(err, c.token)
			}
			lastErr = redactToken(err, c.token)
			if err := sleep(ctx, backoff(attempt)); err != nil {
				return nil, err
			}
			continue
		}
		body, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if rerr != nil {
			return nil, rerr
		}
		if c.debug != nil {
			c.debug("hetrixtools %s %s -> %d (%d bytes)", r.method, redactPath(r, c.token), resp.StatusCode, len(body))
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			wait := retryAfter(resp, attempt)
			for _, b := range buckets {
				b.l.block(time.Now().Add(wait))
			}
			lastErr = &Error{StatusCode: resp.StatusCode, Message: "rate limited", Body: string(body)}
			continue
		}
		if resp.StatusCode >= 500 && r.method == http.MethodGet && attempt < maxAttempts-1 {
			lastErr = &Error{StatusCode: resp.StatusCode, Body: string(body)}
			if err := sleep(ctx, backoff(attempt)); err != nil {
				return nil, err
			}
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, apiError(resp.StatusCode, body)
		}
		// Legacy endpoints report failures as 200 {"status":"ERROR",...}.
		if r.legacy {
			if err := legacyError(resp.StatusCode, body); err != nil {
				return nil, err
			}
		}
		return body, nil
	}
	return nil, lastErr
}

func apiError(code int, body []byte) *Error {
	e := &Error{StatusCode: code, Body: string(body)}
	var env struct {
		Message      string `json:"message"`
		ErrorMessage string `json:"error_message"`
		Error        string `json:"error"`
	}
	if json.Unmarshal(body, &env) == nil {
		switch {
		case env.ErrorMessage != "":
			e.Message = env.ErrorMessage
		case env.Message != "":
			e.Message = env.Message
		case env.Error != "":
			e.Message = env.Error
		}
	}
	return e
}

func legacyError(code int, body []byte) error {
	var env struct {
		Status       string `json:"status"`
		ErrorMessage string `json:"error_message"`
	}
	if json.Unmarshal(body, &env) != nil {
		return nil
	}
	if strings.EqualFold(env.Status, "ERROR") || env.ErrorMessage != "" {
		msg := env.ErrorMessage
		if msg == "" {
			msg = "request failed"
		}
		return &Error{StatusCode: code, Message: msg, Body: string(body)}
	}
	return nil
}

func retryAfter(resp *http.Response, attempt int) time.Duration {
	if v := strings.TrimSpace(resp.Header.Get("Retry-After")); v != "" {
		if s, err := strconv.Atoi(v); err == nil && s >= 0 {
			return time.Duration(s) * time.Second
		}
	}
	for _, scope := range []string{"user", "endpoint"} {
		if v := resp.Header.Get("ratelimit-reset-" + scope); v != "" {
			if ts, err := strconv.ParseInt(v, 10, 64); err == nil {
				if d := time.Until(time.Unix(ts, 0)); d > 0 && d < 2*time.Minute {
					return d
				}
			}
		}
	}
	return backoff(attempt)
}

func backoff(attempt int) time.Duration {
	d := time.Duration(1<<attempt) * time.Second
	if d > 30*time.Second {
		d = 30 * time.Second
	}
	return d
}

// endpointKey collapses ids so every monitor shares one per-endpoint bucket.
func endpointKey(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i, p := range parts {
		if len(p) >= 16 && isHexish(p) {
			parts[i] = ":id"
		}
	}
	return "/" + strings.Join(parts, "/")
}

func isHexish(s string) bool {
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F' || r == '-') {
			return false
		}
	}
	return true
}

func redactPath(r request, token string) string {
	if !r.legacy {
		return "/v3/" + strings.TrimLeft(r.path, "/")
	}
	return "/v2/<token>/" + strings.TrimLeft(r.path, "/")
}

// redactToken stops the legacy token-in-path from leaking through *url.Error.
func redactToken(err error, token string) error {
	if token == "" || err == nil {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), token, "<token>"))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func asError(err error, target **Error) bool { return errors.As(err, target) }
