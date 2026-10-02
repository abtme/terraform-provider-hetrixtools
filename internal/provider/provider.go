// Package provider implements the HetrixTools Terraform provider.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/abtme/terraform-provider-hetrixtools/internal/client"
)

var _ provider.Provider = &hetrixProvider{}

type hetrixProvider struct{ version string }

type providerModel struct {
	APIToken types.String `tfsdk:"api_token"`
	BaseURL  types.String `tfsdk:"base_url"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &hetrixProvider{version: version} }
}

func (p *hetrixProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "hetrixtools"
	resp.Version = p.version
}

func (p *hetrixProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage HetrixTools uptime monitors, blacklist monitors, maintenance, status pages and server agents. " +
			"Covers the v3 REST API and the legacy v1/v2 endpoints that v3 does not replace.",
		Attributes: map[string]schema.Attribute{
			"api_token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "HetrixTools API token. Can also be set with the HETRIXTOOLS_API_TOKEN environment variable.",
			},
			"base_url": schema.StringAttribute{
				Optional:    true,
				Description: "API root, default https://api.hetrixtools.com. Can also be set with HETRIXTOOLS_BASE_URL.",
			},
		},
	}
}

func (p *hetrixProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	token := os.Getenv("HETRIXTOOLS_API_TOKEN")
	if !cfg.APIToken.IsNull() && !cfg.APIToken.IsUnknown() {
		token = cfg.APIToken.ValueString()
	}
	if token == "" {
		resp.Diagnostics.AddError("Missing API token",
			"Set api_token in the provider block or the HETRIXTOOLS_API_TOKEN environment variable.")
		return
	}
	opts := []client.Option{client.WithDebug(func(f string, a ...any) { tflog.Debug(ctx, "hetrixtools: "+sprintf(f, a...)) })}
	base := os.Getenv("HETRIXTOOLS_BASE_URL")
	if !cfg.BaseURL.IsNull() && !cfg.BaseURL.IsUnknown() {
		base = cfg.BaseURL.ValueString()
	}
	if base != "" {
		opts = append(opts, client.WithBaseURL(base))
	}
	c := client.New(token, opts...)
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *hetrixProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewUptimeMonitorResource,
		NewBlacklistMonitorResource,
		NewMonitorMaintenanceResource,
		NewScheduledMaintenanceResource,
		NewStatusPageMonitorsResource,
		NewStatusPageAnnouncementResource,
		NewServerAgentResource,
		NewServerAgentWarningPoliciesResource,
		NewMonitorPrivateNotesResource,
	}
}

func (p *hetrixProvider) DataSources(context.Context) []func() datasource.DataSource {
	return dataSourceFactories()
}
