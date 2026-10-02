package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type BlacklistMonitor struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Type         string          `json:"type"`
	Target       string          `json:"target"`
	RDNS         *string         `json:"rdns"`
	ReportID     string          `json:"report_id"`
	Status       string          `json:"status"`
	ContactLists []string        `json:"contact_lists"`
	Listed       json.RawMessage `json:"listed"`
	Raw          json.RawMessage `json:"-"`
}

// ListBlacklistMonitors returns monitors; target filters (case-insensitive exact) when non-empty.
func (c *Client) ListBlacklistMonitors(ctx context.Context, target string) ([]BlacklistMonitor, error) {
	q := url.Values{}
	if target != "" {
		q.Set("target", target)
		q.Set("exact_target", "true")
	}
	raws, err := c.ListRaw(ctx, "/blacklist-monitors", "monitors", q)
	if err != nil {
		return nil, err
	}
	out := make([]BlacklistMonitor, 0, len(raws))
	for _, r := range raws {
		var m BlacklistMonitor
		if err := json.Unmarshal(r, &m); err != nil {
			return nil, err
		}
		m.Raw = r
		out = append(out, m)
	}
	return out, nil
}

// GetBlacklistMonitor finds a monitor by target. Blacklist monitors are keyed by
// target in the legacy API; the v3 id is looked up afterwards.
func (c *Client) GetBlacklistMonitor(ctx context.Context, target string) (*BlacklistMonitor, error) {
	ms, err := c.ListBlacklistMonitors(ctx, target)
	if err != nil {
		return nil, err
	}
	for i := range ms {
		if strings.EqualFold(ms[i].Target, target) {
			return &ms[i], nil
		}
	}
	return nil, ErrNotFound
}

func (c *Client) AddBlacklistMonitor(ctx context.Context, target, label, contact string) error {
	return c.do(ctx, request{method: "POST", path: "/blacklist/add/", legacy: true,
		form: url.Values{"target": {target}, "label": {label}, "contact": {contact}}})
}

// EditBlacklistMonitor changes label and/or contact list. The API keeps the
// current contact list when contact is empty and clears the label when label is empty.
func (c *Client) EditBlacklistMonitor(ctx context.Context, target, label, contact string) error {
	return c.do(ctx, request{method: "POST", path: "/blacklist/edit/", legacy: true,
		form: url.Values{"target": {target}, "label": {label}, "contact": {contact}}})
}

func (c *Client) DeleteBlacklistMonitor(ctx context.Context, target string) error {
	return c.do(ctx, request{method: "POST", path: "/blacklist/delete/", legacy: true,
		form: url.Values{"target": {target}}})
}

func (c *Client) WaitForBlacklistMonitor(ctx context.Context, target string, ok func(*BlacklistMonitor) bool) (*BlacklistMonitor, error) {
	return pollUntil(ctx, func() (*BlacklistMonitor, bool, error) {
		m, err := c.GetBlacklistMonitor(ctx, target)
		if err != nil {
			if IsNotFound(err) {
				return nil, false, nil
			}
			return nil, false, err
		}
		return m, ok == nil || ok(m), nil
	})
}

// BlacklistCheck runs an on-demand check ("ipv4" or "domain"). It can take up
// to ~5 minutes; the API reports "in progress" until finished, so callers poll.
func (c *Client) BlacklistCheck(ctx context.Context, kind, value string) (string, error) {
	if kind != "ipv4" && kind != "domain" {
		return "", fmt.Errorf("hetrixtools: blacklist check kind must be ipv4 or domain, got %q", kind)
	}
	path := "/blacklist-check/" + kind + "/" + url.PathEscape(value) + "/"
	var last string
	_, err := pollFor(ctx, 6*time.Minute, func() (*string, bool, error) {
		raw, err := c.doRaw(ctx, request{method: "GET", path: path, legacy: true})
		if err != nil {
			var e *Error
			if asError(err, &e) && strings.Contains(e.Message, "in progress") {
				return nil, false, nil
			}
			return nil, false, err
		}
		last = string(raw)
		return &last, true, nil
	})
	return last, err
}
