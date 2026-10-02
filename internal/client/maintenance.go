package client

import (
	"context"
	"encoding/json"
	"net/url"
)

type MaintenanceState struct {
	MonitorID         string `json:"monitor_id"`
	Enabled           bool   `json:"enabled"`
	WithNotifications bool   `json:"with_notifications"`
	MonitorStatus     string `json:"monitor_status"`
}

// SetMaintenanceMode switches immediate maintenance mode on or off for a monitor.
func (c *Client) SetMaintenanceMode(ctx context.Context, monitorID string, enabled, withNotifications bool) (*MaintenanceState, error) {
	var out MaintenanceState
	err := c.do(ctx, request{method: "PUT", path: "/uptime-monitors/" + monitorID + "/maintenance",
		body: map[string]any{"enabled": enabled, "with_notifications": withNotifications}, out: &out})
	return &out, err
}

type ScheduledMaintenance struct {
	ID                string `json:"id"`
	MonitorID         string `json:"monitor_id"`
	Start             string `json:"start"`
	End               string `json:"end"`
	Timezone          string `json:"timezone"`
	WithNotifications bool   `json:"with_notifications"`
	Recurring         bool   `json:"recurring"`
	RecurringTime     int64  `json:"recurring_time"`
	RecurringTimeType string `json:"recurring_time_type"`
}

type ScheduledMaintenanceInput struct {
	MonitorID         string `json:"monitor_id"`
	Start             string `json:"start"`
	End               string `json:"end"`
	Timezone          string `json:"timezone"`
	WithNotifications bool   `json:"with_notifications"`
	RecurringTime     int64  `json:"recurring_time,omitempty"`
	RecurringTimeType string `json:"recurring_time_type,omitempty"`
}

func (c *Client) ListScheduledMaintenances(ctx context.Context, monitorID string) ([]ScheduledMaintenance, error) {
	q := url.Values{}
	if monitorID != "" {
		q.Set("monitor_id", monitorID)
	}
	raws, err := c.ListRaw(ctx, "/schedule-maintenance", "scheduled_maintenances", q)
	if err != nil {
		return nil, err
	}
	out := make([]ScheduledMaintenance, 0, len(raws))
	for _, r := range raws {
		var m ScheduledMaintenance
		if err := json.Unmarshal(r, &m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// CreateScheduledMaintenance schedules a window. The API does not return the new
// id, so it is found by listing the monitor's windows and matching on content.
// Windows cannot be edited, only removed and re-added.
func (c *Client) CreateScheduledMaintenance(ctx context.Context, in ScheduledMaintenanceInput) (*ScheduledMaintenance, error) {
	before, err := c.ListScheduledMaintenances(ctx, in.MonitorID)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, m := range before {
		seen[m.ID] = true
	}
	if err := c.do(ctx, request{method: "POST", path: "/schedule-maintenance", body: in}); err != nil {
		return nil, err
	}
	return pollUntil(ctx, func() (*ScheduledMaintenance, bool, error) {
		after, err := c.ListScheduledMaintenances(ctx, in.MonitorID)
		if err != nil {
			return nil, false, err
		}
		for i := range after {
			m := after[i]
			if !seen[m.ID] && m.Timezone == in.Timezone {
				return &m, true, nil
			}
		}
		return nil, false, nil
	})
}

func (c *Client) GetScheduledMaintenance(ctx context.Context, monitorID, id string) (*ScheduledMaintenance, error) {
	ms, err := c.ListScheduledMaintenances(ctx, monitorID)
	if err != nil {
		return nil, err
	}
	for i := range ms {
		if ms[i].ID == id {
			return &ms[i], nil
		}
	}
	return nil, ErrNotFound
}

func (c *Client) DeleteScheduledMaintenance(ctx context.Context, id string) error {
	err := c.do(ctx, request{method: "DELETE", path: "/schedule-maintenance/" + id})
	if IsNotFound(err) {
		return nil
	}
	return err
}
