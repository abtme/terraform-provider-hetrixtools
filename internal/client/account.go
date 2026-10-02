package client

import (
	"context"
	"encoding/json"
	"net/url"
)

// ContactList is a read-only view; HetrixTools exposes no write API for contact
// lists. Channel credentials live in Raw, which callers must treat as sensitive.
type ContactList struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Default bool            `json:"default"`
	Raw     json.RawMessage `json:"-"`
}

func (c *Client) ListContactLists(ctx context.Context) ([]ContactList, error) {
	var out []ContactList
	err := c.listAll(ctx, "/contact-lists", nil, func(raw []byte) (int, error) {
		var r struct {
			Lists []json.RawMessage `json:"contact_lists"`
			Meta  struct {
				Pagination struct {
					Last int `json:"last"`
				} `json:"pagination"`
			} `json:"meta"`
		}
		if err := json.Unmarshal(raw, &r); err != nil {
			return 0, err
		}
		for _, l := range r.Lists {
			var cl ContactList
			if err := json.Unmarshal(l, &cl); err != nil {
				return 0, err
			}
			cl.Raw = l
			out = append(out, cl)
		}
		return r.Meta.Pagination.Last, nil
	})
	return out, err
}

// ListRaw returns every item of a paginated v3 list as raw JSON objects.
func (c *Client) ListRaw(ctx context.Context, path, key string, q url.Values) ([]json.RawMessage, error) {
	var out []json.RawMessage
	err := c.listAll(ctx, path, q, func(raw []byte) (int, error) {
		var r map[string]json.RawMessage
		if err := json.Unmarshal(raw, &r); err != nil {
			return 0, err
		}
		var items []json.RawMessage
		if v, ok := r[key]; ok {
			if err := json.Unmarshal(v, &items); err != nil {
				return 0, err
			}
		}
		out = append(out, items...)
		var meta struct {
			Pagination struct {
				Last int `json:"last"`
			} `json:"pagination"`
		}
		_ = json.Unmarshal(r["meta"], &meta)
		return meta.Pagination.Last, nil
	})
	return out, err
}
