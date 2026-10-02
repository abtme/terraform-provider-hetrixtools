package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/abtme/terraform-provider-hetrixtools/internal/client"
)

type baseDS struct{ c *client.Client }

func (b *baseDS) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	b.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func nested(attrs map[string]schema.Attribute, desc string) schema.ListNestedAttribute {
	return schema.ListNestedAttribute{Computed: true, Description: desc, NestedObject: schema.NestedAttributeObject{Attributes: attrs}}
}

func str(desc string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, Description: desc}
}

func filter(desc string) schema.StringAttribute {
	return schema.StringAttribute{Optional: true, Description: desc}
}

func objList(ctx context.Context, attrTypes map[string]attr.Type, rows []map[string]attr.Value, diags interface{ Append(...any) }) types.List {
	objs := make([]attr.Value, 0, len(rows))
	for _, r := range rows {
		objs = append(objs, types.ObjectValueMust(attrTypes, r))
	}
	return types.ListValueMust(types.ObjectType{AttrTypes: attrTypes}, objs)
}

func strList(in []string) types.List {
	vals := make([]attr.Value, 0, len(in))
	for _, s := range in {
		vals = append(vals, types.StringValue(s))
	}
	return types.ListValueMust(types.StringType, vals)
}

// ---- contact lists (ids and names only: the lists hold channel credentials) ----

func NewContactListsDataSource() datasource.DataSource { return &contactListsDS{} }

type contactListsDS struct{ baseDS }

func (d *contactListsDS) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_contact_lists"
}

var contactListType = map[string]attr.Type{"id": types.StringType, "name": types.StringType, "default": types.BoolType}

func (d *contactListsDS) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Contact lists in the account. Only id, name and default flag are exposed: the lists hold webhook and token credentials that should not land in Terraform state. Contact lists cannot be managed through the HetrixTools API.",
		Attributes: map[string]schema.Attribute{
			"name": filter("Return only lists with exactly this name."),
			"lists": nested(map[string]schema.Attribute{
				"id": str("Contact list ID."), "name": str("Name."), "default": schema.BoolAttribute{Computed: true, Description: "Whether this is the default list."},
			}, "Matching contact lists."),
		},
	}
}

func (d *contactListsDS) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	ls, err := d.c.ListContactLists(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Listing contact lists failed", err.Error())
		return
	}
	var rows []map[string]attr.Value
	for _, l := range ls {
		if known(name) && l.Name != name.ValueString() {
			continue
		}
		rows = append(rows, map[string]attr.Value{"id": types.StringValue(l.ID), "name": types.StringValue(l.Name), "default": types.BoolValue(l.Default)})
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("lists"), objList(ctx, contactListType, rows, nil))...)
}

// ---- uptime monitors ----

func NewUptimeMonitorsDataSource() datasource.DataSource { return &uptimeMonitorsDS{} }

type uptimeMonitorsDS struct{ baseDS }

func (d *uptimeMonitorsDS) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_uptime_monitors"
}

var uptimeRowType = map[string]attr.Type{
	"id": types.StringType, "name": types.StringType, "type": types.StringType, "target": types.StringType, "port": types.Int64Type,
	"category": types.StringType, "monitor_status": types.StringType, "uptime_status": types.StringType, "contact_list_ids": types.ListType{ElemType: types.StringType},
}

func (d *uptimeMonitorsDS) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Uptime monitors in the account, optionally filtered. For full telemetry use the uptime_report data source.",
		Attributes: map[string]schema.Attribute{
			"id":             filter("Return only the monitor with this ID."),
			"name":           filter("Name filter."),
			"target":         filter("Target filter."),
			"category":       filter("Category filter."),
			"type":           filter("website, ping, service, smtp or heartbeat."),
			"uptime_status":  filter("up or down."),
			"monitor_status": filter("active, paused, disabled, maint or maint_dnd."),
			"monitors": nested(map[string]schema.Attribute{
				"id": str("Monitor ID."), "name": str("Name."), "type": str("Type."), "target": str("Target (empty for heartbeat)."),
				"port": schema.Int64Attribute{Computed: true, Description: "Port, when applicable."}, "category": str("Category."),
				"monitor_status": str("active, paused, disabled, maint or maint_dnd."), "uptime_status": str("up or down."),
				"contact_list_ids": schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Contact list IDs."},
			}, "Matching monitors."),
		},
	}
}

func (d *uptimeMonitorsDS) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	vals := map[string]types.String{}
	for _, k := range []string{"id", "name", "target", "category", "type", "uptime_status", "monitor_status"} {
		var v types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(k), &v)...)
		vals[k] = v
	}
	f := client.ListFilter{ID: vals["id"].ValueString(), Name: vals["name"].ValueString(), Target: vals["target"].ValueString(),
		Category: vals["category"].ValueString(), Type: vals["type"].ValueString(), UptimeStatus: vals["uptime_status"].ValueString(),
		MonitorStatus: vals["monitor_status"].ValueString()}
	ms, err := d.c.ListUptimeMonitors(ctx, f)
	if err != nil {
		resp.Diagnostics.AddError("Listing uptime monitors failed", err.Error())
		return
	}
	var rows []map[string]attr.Value
	for _, m := range ms {
		target := ""
		if m.Target != nil {
			target = *m.Target
		}
		rows = append(rows, map[string]attr.Value{
			"id": types.StringValue(m.ID), "name": types.StringValue(m.Name), "type": types.StringValue(m.Type), "target": types.StringValue(target),
			"port": intOrNull(m.Port), "category": types.StringValue(m.Category), "monitor_status": types.StringValue(m.MonitorStatus),
			"uptime_status": types.StringValue(m.UptimeStatus), "contact_list_ids": strList(m.ContactLists),
		})
	}
	for k, v := range vals {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(k), v)...)
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("monitors"), objList(ctx, uptimeRowType, rows, nil))...)
}

// ---- blacklist monitors ----

func NewBlacklistMonitorsDataSource() datasource.DataSource { return &blacklistMonitorsDS{} }

type blacklistMonitorsDS struct{ baseDS }

func (d *blacklistMonitorsDS) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_blacklist_monitors"
}

var blacklistRowType = map[string]attr.Type{
	"id": types.StringType, "name": types.StringType, "type": types.StringType, "target": types.StringType,
	"status": types.StringType, "report_id": types.StringType, "listed_count": types.Int64Type, "contact_list_ids": types.ListType{ElemType: types.StringType},
}

func (d *blacklistMonitorsDS) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Blacklist monitors in the account.",
		Attributes: map[string]schema.Attribute{
			"target": filter("Return only the monitor for exactly this target."),
			"monitors": nested(map[string]schema.Attribute{
				"id": str("Monitor ID."), "name": str("Label."), "type": str("ipv4 or domain."), "target": str("Target."), "status": str("active, disabled or processing."),
				"report_id":        str("Report ID."),
				"listed_count":     schema.Int64Attribute{Computed: true, Description: "Number of RBLs currently listing the target."},
				"contact_list_ids": schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Contact list IDs."},
			}, "Matching monitors."),
		},
	}
}

func (d *blacklistMonitorsDS) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var target types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("target"), &target)...)
	ms, err := d.c.ListBlacklistMonitors(ctx, target.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Listing blacklist monitors failed", err.Error())
		return
	}
	var rows []map[string]attr.Value
	for _, m := range ms {
		var listed []json.RawMessage
		_ = json.Unmarshal(m.Listed, &listed)
		rows = append(rows, map[string]attr.Value{
			"id": types.StringValue(m.ID), "name": types.StringValue(m.Name), "type": types.StringValue(m.Type), "target": types.StringValue(m.Target),
			"status": types.StringValue(m.Status), "report_id": types.StringValue(m.ReportID), "listed_count": types.Int64Value(int64(len(listed))),
			"contact_list_ids": strList(m.ContactLists),
		})
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("target"), target)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("monitors"), objList(ctx, blacklistRowType, rows, nil))...)
}

// ---- status pages ----

func NewStatusPagesDataSource() datasource.DataSource { return &statusPagesDS{} }

type statusPagesDS struct{ baseDS }

func (d *statusPagesDS) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_status_pages"
}

var statusPageRowType = map[string]attr.Type{"id": types.StringType, "name": types.StringType, "type": types.StringType, "monitor_ids": types.ListType{ElemType: types.StringType}}

func (d *statusPagesDS) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Status pages in the account (they cannot be created through the API).",
		Attributes: map[string]schema.Attribute{
			"name": filter("Return only pages with exactly this name."),
			"pages": nested(map[string]schema.Attribute{
				"id": str("Status page ID."), "name": str("Name."), "type": str("uptime or blacklist."),
				"monitor_ids": schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Monitors on the page."},
			}, "Matching status pages."),
		},
	}
}

func (d *statusPagesDS) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	ps, err := d.c.ListStatusPages(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Listing status pages failed", err.Error())
		return
	}
	var rows []map[string]attr.Value
	for _, p := range ps {
		if known(name) && p.Name != name.ValueString() {
			continue
		}
		rows = append(rows, map[string]attr.Value{"id": types.StringValue(p.ID), "name": types.StringValue(p.Name), "type": types.StringValue(p.Type), "monitor_ids": strList(p.Monitors)})
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("pages"), objList(ctx, statusPageRowType, rows, nil))...)
}

// ---- scheduled maintenances ----

func NewScheduledMaintenancesDataSource() datasource.DataSource { return &scheduledMaintenancesDS{} }

type scheduledMaintenancesDS struct{ baseDS }

func (d *scheduledMaintenancesDS) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scheduled_maintenances"
}

var maintRowType = map[string]attr.Type{
	"id": types.StringType, "monitor_id": types.StringType, "start": types.StringType, "end": types.StringType, "timezone": types.StringType,
	"with_notifications": types.BoolType, "recurring": types.BoolType,
}

func (d *scheduledMaintenancesDS) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Scheduled maintenance windows.",
		Attributes: map[string]schema.Attribute{
			"monitor_id": filter("Return only windows for this monitor."),
			"windows": nested(map[string]schema.Attribute{
				"id": str("Window ID."), "monitor_id": str("Monitor ID."), "start": str("Start."), "end": str("End."), "timezone": str("Timezone."),
				"with_notifications": schema.BoolAttribute{Computed: true, Description: "Notifications enabled."},
				"recurring":          schema.BoolAttribute{Computed: true, Description: "Recurring window."},
			}, "Matching windows."),
		},
	}
}

func (d *scheduledMaintenancesDS) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var mid types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("monitor_id"), &mid)...)
	ms, err := d.c.ListScheduledMaintenances(ctx, mid.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Listing scheduled maintenance failed", err.Error())
		return
	}
	var rows []map[string]attr.Value
	for _, m := range ms {
		rows = append(rows, map[string]attr.Value{
			"id": types.StringValue(m.ID), "monitor_id": types.StringValue(m.MonitorID), "start": types.StringValue(minute(m.Start)), "end": types.StringValue(minute(m.End)),
			"timezone": types.StringValue(m.Timezone), "with_notifications": types.BoolValue(m.WithNotifications), "recurring": types.BoolValue(m.Recurring),
		})
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("monitor_id"), mid)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("windows"), objList(ctx, maintRowType, rows, nil))...)
}
