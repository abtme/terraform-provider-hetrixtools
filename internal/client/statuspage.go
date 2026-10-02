package client

import (
	"context"
	"encoding/json"
	"sort"
)

type StatusPage struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Monitors []string `json:"monitors"`
}

func (c *Client) ListStatusPages(ctx context.Context) ([]StatusPage, error) {
	raws, err := c.ListRaw(ctx, "/status-pages", "status_pages", nil)
	if err != nil {
		return nil, err
	}
	out := make([]StatusPage, 0, len(raws))
	for _, r := range raws {
		var p StatusPage
		if err := json.Unmarshal(r, &p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (c *Client) GetStatusPage(ctx context.Context, id string) (*StatusPage, error) {
	ps, err := c.ListStatusPages(ctx)
	if err != nil {
		return nil, err
	}
	for i := range ps {
		if ps[i].ID == id {
			sort.Strings(ps[i].Monitors)
			return &ps[i], nil
		}
	}
	return nil, ErrNotFound
}

func (c *Client) AddStatusPageMonitors(ctx context.Context, pageID string, monitorIDs []string) error {
	if len(monitorIDs) == 0 {
		return nil
	}
	return c.do(ctx, request{method: "POST", path: "/status-pages/" + pageID + "/monitors", body: monitorIDs})
}

func (c *Client) RemoveStatusPageMonitors(ctx context.Context, pageID string, monitorIDs []string) error {
	if len(monitorIDs) == 0 {
		return nil
	}
	return c.do(ctx, request{method: "DELETE", path: "/status-pages/" + pageID + "/monitors", body: monitorIDs})
}

// SetBulkReportAnnouncement sets (overwrites) the announcement on a status page /
// bulk report via the legacy API. Color is none|success|info|warning|danger.
func (c *Client) SetBulkReportAnnouncement(ctx context.Context, reportID, title, body, color string, affected []string) error {
	if affected == nil {
		affected = []string{}
	}
	return c.do(ctx, request{method: "POST", path: "/announcement/" + reportID + "/set/", legacy: true,
		body: map[string]any{"Title": title, "Body": body, "Color": color, "Affected": affected}})
}
