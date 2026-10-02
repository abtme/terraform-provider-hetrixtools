package client

import (
	"context"
	"net/url"
	"strconv"
)

// GetJSON returns the raw body of a v3 GET, for report-style endpoints whose
// payloads are exposed to Terraform as a JSON string rather than a typed schema.
func (c *Client) GetJSON(ctx context.Context, path string, q url.Values) (string, error) {
	raw, err := c.doRaw(ctx, request{method: "GET", path: path, query: q})
	return string(raw), err
}

// GetLegacyJSON is the same for v1/v2 token-in-path GETs.
func (c *Client) GetLegacyJSON(ctx context.Context, path string, v1 bool) (string, error) {
	raw, err := c.doRaw(ctx, request{method: "GET", path: path, legacy: true, v1: v1})
	return string(raw), err
}

type pageMeta struct {
	Pagination struct {
		Last int `json:"last"`
	} `json:"meta_pagination"`
}

// listAll walks v3 pagination for endpoints shaped {"<key>": [...], "meta": {"pagination": {"last": n}}}.
func (c *Client) listAll(ctx context.Context, path string, q url.Values, each func(raw []byte) (last int, err error)) error {
	for page := 1; ; page++ {
		qq := url.Values{}
		for k, v := range q {
			qq[k] = v
		}
		qq.Set("per_page", "200")
		qq.Set("page", strconv.Itoa(page))
		raw, err := c.doRaw(ctx, request{method: "GET", path: path, query: qq})
		if err != nil {
			return err
		}
		last, err := each(raw)
		if err != nil {
			return err
		}
		if page >= last {
			return nil
		}
	}
}
