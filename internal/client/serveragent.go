package client

import (
	"context"
	"encoding/json"
)

// GetServerAgentID returns the attached agent id, or "" when none is attached.
func (c *Client) GetServerAgentID(ctx context.Context, monitorID string) (string, error) {
	var out struct {
		AgentID *string `json:"agent_id"`
	}
	if err := c.do(ctx, request{method: "GET", path: "/uptime-monitors/" + monitorID + "/server-agent", out: &out}); err != nil {
		return "", err
	}
	if out.AgentID == nil {
		return "", nil
	}
	return *out.AgentID, nil
}

func (c *Client) AttachServerAgent(ctx context.Context, monitorID string) (string, error) {
	var out struct {
		AgentID string `json:"agent_id"`
	}
	err := c.do(ctx, request{method: "POST", path: "/uptime-monitors/" + monitorID + "/server-agent", out: &out})
	return out.AgentID, err
}

func (c *Client) DetachServerAgent(ctx context.Context, monitorID string) error {
	err := c.do(ctx, request{method: "DELETE", path: "/uptime-monitors/" + monitorID + "/server-agent"})
	if IsNotFound(err) {
		return nil
	}
	return err
}

func (c *Client) GetWarningPolicies(ctx context.Context, monitorID string) (json.RawMessage, error) {
	raw, err := c.doRaw(ctx, request{method: "GET", path: "/uptime-monitors/" + monitorID + "/server-agent/warning-policies"})
	return raw, err
}

func (c *Client) SetWarningPolicies(ctx context.Context, monitorID string, policies json.RawMessage) error {
	return c.do(ctx, request{method: "PUT", path: "/uptime-monitors/" + monitorID + "/server-agent/warning-policies", body: policies})
}

func (c *Client) GetPrivateNotes(ctx context.Context, monitorID string) (string, error) {
	var out struct {
		Notes string `json:"private_notes"`
	}
	err := c.do(ctx, request{method: "GET", path: "/uptime-monitors/" + monitorID + "/private-notes", out: &out})
	return out.Notes, err
}

// SetPrivateNotes replaces the notes; an empty string clears them. Limit: 1024 UTF-8 bytes.
func (c *Client) SetPrivateNotes(ctx context.Context, monitorID, notes string) error {
	return c.do(ctx, request{method: "PUT", path: "/uptime-monitors/" + monitorID + "/private-notes",
		body: map[string]string{"private_notes": notes}})
}
