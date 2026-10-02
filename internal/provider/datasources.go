package provider

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/abtme/terraform-provider-hetrixtools/internal/client"
)

func dataSourceFactories() []func() datasource.DataSource {
	out := []func() datasource.DataSource{
		NewContactListsDataSource,
		NewUptimeMonitorsDataSource,
		NewBlacklistMonitorsDataSource,
		NewStatusPagesDataSource,
		NewScheduledMaintenancesDataSource,
	}
	for _, s := range jsonSources {
		s := s
		out = append(out, func() datasource.DataSource { return &jsonDataSource{spec: s} })
	}
	return out
}

// jsonSpec describes a read-only endpoint exposed as a `json` attribute holding the
// API response, to be decoded with jsondecode(). Used for report-style payloads whose
// shape is large and changes with the API; typed data sources exist for list endpoints.
type jsonSpec struct {
	name   string
	desc   string
	path   string   // may contain {monitor_id}
	params []string // optional query parameters passed through as strings
	legacy bool     // v1/v2 token-in-path endpoint
	v1     bool
	ids    []string // required path/id inputs
	long   bool
}

// Sensitive: none of these return channel credentials; sensitive is set anyway on the
// ones carrying agent ids or customer IPs.
var jsonSources = []jsonSpec{
	{name: "account_limits", desc: "Plan limits and current usage (monitors, API calls, credits).", path: "/account/limits"},
	{name: "api_scope", desc: "The scope of the API key in use.", path: "/account/api/scope"},
	{name: "activity_log", desc: "Account activity log.", path: "/account/activity-log", params: []string{"exclude_browsing", "search", "per_page", "page"}},
	{name: "blacklists", desc: "The RBLs HetrixTools checks.", path: "/blacklists"},
	{name: "blacklist_report", desc: "Blacklist report for a monitor (by monitor ID or report ID).", path: "/blacklist-monitors/{identifier}/report", ids: []string{"identifier"}},
	{name: "blacklist_history", desc: "Blacklist/delist events.", path: "/blacklist-monitors/history",
		params: []string{"after", "before", "type", "target", "exact_target", "cidr", "name", "exact_name", "rbl", "change", "include_api_checks", "per_page", "page"}},
	{name: "uptime_report", desc: "Uptime report for a monitor.", path: "/uptime-monitors/{monitor_id}/report", ids: []string{"monitor_id"}, params: []string{"after", "before", "period"}},
	{name: "uptime_downtimes", desc: "Downtime events for a monitor.", path: "/uptime-monitors/{monitor_id}/downtimes", ids: []string{"monitor_id"}, params: []string{"after", "before", "per_page", "page"}},
	{name: "uptime_location_fail_log", desc: "Per-location failure log for a monitor.", path: "/uptime-monitors/{monitor_id}/location-fail-log", ids: []string{"monitor_id"}, params: []string{"per_page", "page"}},
	{name: "uptime_network_diagnostics", desc: "Network diagnostics (traceroute/ping) captured for a monitor.", path: "/uptime-monitors/{monitor_id}/network-diagnostics", ids: []string{"monitor_id"}},
	{name: "uptime_web_snapshot", desc: "Latest web snapshot captured for a website monitor.", path: "/uptime-monitors/{monitor_id}/web-snapshot", ids: []string{"monitor_id"}},
	{name: "server_agent_metrics", desc: "Metrics reported by a monitor's server agent.", path: "/uptime-monitors/{monitor_id}/server-agent/metrics", ids: []string{"monitor_id"}, params: []string{"after", "before", "period", "interval"}},
	{name: "server_agent_processes", desc: "Running processes reported by a monitor's server agent.", path: "/uptime-monitors/{monitor_id}/server-agent/processes", ids: []string{"monitor_id"}},
	{name: "server_agent_warning_policies", desc: "Current warning policies of a monitor's server agent.", path: "/uptime-monitors/{monitor_id}/server-agent/warning-policies", ids: []string{"monitor_id"}},
	{name: "blacklist_check_ipv4", desc: "On-demand blacklist check of an IPv4 address (consumes API check credits, can take minutes).", path: "ipv4/{value}", legacy: true, ids: []string{"value"}, long: true},
	{name: "blacklist_check_domain", desc: "On-demand blacklist check of a domain (consumes API check credits, can take minutes).", path: "domain/{value}", legacy: true, ids: []string{"value"}, long: true},
}

type jsonDataSource struct {
	spec jsonSpec
	c    *client.Client
}

func (d *jsonDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.spec.name
}

func (d *jsonDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := map[string]schema.Attribute{
		"json": schema.StringAttribute{Computed: true, Description: "API response as JSON; decode with jsondecode()."},
	}
	for _, id := range d.spec.ids {
		attrs[id] = schema.StringAttribute{Required: true, Description: "Identifier for the lookup."}
	}
	for _, p := range d.spec.params {
		attrs[p] = schema.StringAttribute{Optional: true, Description: "Passed to the API as the `" + p + "` query parameter."}
	}
	resp.Schema = schema.Schema{Description: d.spec.desc, Attributes: attrs}
}

func (d *jsonDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (d *jsonDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	get := func(name string) (string, bool) {
		var v types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(name), &v)...)
		return v.ValueString(), known(v)
	}
	p := d.spec.path
	for _, id := range d.spec.ids {
		v, _ := get(id)
		p = strings.ReplaceAll(p, "{"+id+"}", url.PathEscape(v))
	}
	q := url.Values{}
	for _, name := range d.spec.params {
		if v, ok := get(name); ok && v != "" {
			q.Set(name, v)
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}
	var body string
	var err error
	switch {
	case d.spec.legacy:
		kind, value, _ := strings.Cut(p, "/")
		body, err = d.c.BlacklistCheck(ctx, kind, value)
	default:
		body, err = d.c.GetJSON(ctx, p, q)
	}
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s failed", d.spec.name), err.Error())
		return
	}
	// Dynamic schema: echo the inputs back and set the response, attribute by attribute.
	for _, name := range append(append([]string{}, d.spec.ids...), d.spec.params...) {
		var v types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(name), &v)...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(name), v)...)
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("json"), body)...)
}
