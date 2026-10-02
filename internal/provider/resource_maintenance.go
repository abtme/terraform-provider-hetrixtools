package provider

import (
	"context"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/abtme/terraform-provider-hetrixtools/internal/client"
)

// ---- hetrixtools_monitor_maintenance: immediate maintenance mode ----

var (
	_ resource.Resource                = &monitorMaintenanceResource{}
	_ resource.ResourceWithConfigure   = &monitorMaintenanceResource{}
	_ resource.ResourceWithImportState = &monitorMaintenanceResource{}
)

func NewMonitorMaintenanceResource() resource.Resource { return &monitorMaintenanceResource{} }

type monitorMaintenanceResource struct{ c *client.Client }

type monitorMaintenanceModel struct {
	ID                types.String `tfsdk:"id"`
	MonitorID         types.String `tfsdk:"monitor_id"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	WithNotifications types.Bool   `tfsdk:"with_notifications"`
}

func (r *monitorMaintenanceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor_maintenance"
}

func (r *monitorMaintenanceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Puts an uptime monitor into (or out of) maintenance mode right now. Destroying the resource takes the monitor out of maintenance.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"monitor_id": schema.StringAttribute{Required: true, Description: "Uptime monitor ID.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"enabled":    schema.BoolAttribute{Required: true, Description: "Whether maintenance mode is on."},
			"with_notifications": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "Keep sending notifications during maintenance."},
		},
	}
}

func (r *monitorMaintenanceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *monitorMaintenanceResource) set(ctx context.Context, m *monitorMaintenanceModel, d *diag.Diagnostics) error {
	id, enabled, notify := m.MonitorID.ValueString(), m.Enabled.ValueBool(), m.WithNotifications.ValueBool()
	st, err := r.c.SetMaintenanceMode(ctx, id, enabled, notify)
	if err != nil {
		return err
	}
	// The v3 monitor list (which Read uses) lags this write; wait for it so the next
	// refresh does not report the change as drift.
	_, werr := r.c.WaitForUptimeMonitor(ctx, id, func(a *client.UptimeMonitor) bool {
		on := a.MonitorStatus == "maint" || a.MonitorStatus == "maint_dnd"
		switch {
		case !enabled:
			return !on
		case notify:
			return a.MonitorStatus == "maint"
		default:
			return a.MonitorStatus == "maint_dnd"
		}
	})
	if werr != nil && !stale(d, "maintenance mode", werr) {
		return werr
	}
	m.ID = m.MonitorID
	m.Enabled = types.BoolValue(st.Enabled)
	m.WithNotifications = types.BoolValue(st.WithNotifications)
	return nil
}

func (r *monitorMaintenanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan monitorMaintenanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	want := plan
	if err := r.set(ctx, &plan, &resp.Diagnostics); err != nil {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError("Setting maintenance mode failed", err.Error())
		}
		return
	}
	// With enabled=false the API reports with_notifications=false whatever was asked.
	if !want.Enabled.ValueBool() {
		plan.WithNotifications = want.WithNotifications
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *monitorMaintenanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.Create(ctx, resource.CreateRequest{Plan: req.Plan, Config: req.Config, ProviderMeta: req.ProviderMeta},
		(*resource.CreateResponse)(resp))
}

func (r *monitorMaintenanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var st monitorMaintenanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	a, err := r.c.GetUptimeMonitor(ctx, st.MonitorID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Reading monitor failed", err.Error())
		return
	}
	switch a.MonitorStatus {
	case "maint":
		st.Enabled, st.WithNotifications = types.BoolValue(true), types.BoolValue(true)
	case "maint_dnd":
		st.Enabled, st.WithNotifications = types.BoolValue(true), types.BoolValue(false)
	default:
		st.Enabled = types.BoolValue(false) // with_notifications is meaningless when off; keep configured value
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &st)...)
}

func (r *monitorMaintenanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var st monitorMaintenanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.c.SetMaintenanceMode(ctx, st.MonitorID.ValueString(), false, false); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Ending maintenance mode failed", err.Error())
	}
}

func (r *monitorMaintenanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("monitor_id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

// ---- hetrixtools_scheduled_maintenance ----

var (
	_ resource.Resource                = &scheduledMaintenanceResource{}
	_ resource.ResourceWithConfigure   = &scheduledMaintenanceResource{}
	_ resource.ResourceWithImportState = &scheduledMaintenanceResource{}
)

func NewScheduledMaintenanceResource() resource.Resource { return &scheduledMaintenanceResource{} }

type scheduledMaintenanceResource struct{ c *client.Client }

type scheduledMaintenanceModel struct {
	ID                types.String `tfsdk:"id"`
	MonitorID         types.String `tfsdk:"monitor_id"`
	Start             types.String `tfsdk:"start"`
	End               types.String `tfsdk:"end"`
	Timezone          types.String `tfsdk:"timezone"`
	WithNotifications types.Bool   `tfsdk:"with_notifications"`
	RecurringTime     types.Int64  `tfsdk:"recurring_time"`
	RecurringTimeType types.String `tfsdk:"recurring_time_type"`
}

var minuteTime = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}$`)

func (r *scheduledMaintenanceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scheduled_maintenance"
}

func (r *scheduledMaintenanceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	timeValidator := []validator.String{stringvalidator.RegexMatches(minuteTime, "must be formatted YYYY-MM-DD HH:MM")}
	replaceStr := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Description: "A scheduled maintenance window for an uptime monitor. HetrixTools cannot edit windows, so any change replaces it.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"monitor_id": schema.StringAttribute{Required: true, PlanModifiers: replaceStr},
			"start":      schema.StringAttribute{Required: true, Description: "Start, YYYY-MM-DD HH:MM in the given timezone.", Validators: timeValidator, PlanModifiers: replaceStr},
			"end":        schema.StringAttribute{Required: true, Description: "End, YYYY-MM-DD HH:MM in the given timezone.", Validators: timeValidator, PlanModifiers: replaceStr},
			"timezone":   schema.StringAttribute{Required: true, Description: "IANA timezone, e.g. UTC or Europe/London.", PlanModifiers: replaceStr},
			"with_notifications": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description:   "Send notifications during the window.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()}},
			"recurring_time": schema.Int64Attribute{Optional: true, Description: "Repeat interval value; set together with recurring_time_type.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"recurring_time_type": schema.StringAttribute{Optional: true, Description: "hour, day, week, month or year.",
				Validators: []validator.String{stringvalidator.OneOf("hour", "day", "week", "month", "year")}, PlanModifiers: replaceStr},
		},
	}
}

func (r *scheduledMaintenanceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

// minute trims API timestamps ("2027-01-01 10:00:00") to the minute precision users write.
func minute(s string) string {
	if len(s) > 16 {
		return s[:16]
	}
	return s
}

func (m *scheduledMaintenanceModel) apply(a *client.ScheduledMaintenance) {
	m.ID = types.StringValue(a.ID)
	m.MonitorID = types.StringValue(a.MonitorID)
	m.Start = types.StringValue(minute(a.Start))
	m.End = types.StringValue(minute(a.End))
	m.Timezone = types.StringValue(a.Timezone)
	m.WithNotifications = types.BoolValue(a.WithNotifications)
	if a.Recurring {
		m.RecurringTime = types.Int64Value(a.RecurringTime)
		m.RecurringTimeType = types.StringValue(a.RecurringTimeType)
	}
}

func (r *scheduledMaintenanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan scheduledMaintenanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.RecurringTime.IsNull() != plan.RecurringTimeType.IsNull() {
		resp.Diagnostics.AddError("Incomplete recurrence", "recurring_time and recurring_time_type must be set together.")
		return
	}
	a, err := r.c.CreateScheduledMaintenance(ctx, client.ScheduledMaintenanceInput{
		MonitorID: plan.MonitorID.ValueString(), Start: plan.Start.ValueString(), End: plan.End.ValueString(),
		Timezone: plan.Timezone.ValueString(), WithNotifications: plan.WithNotifications.ValueBool(),
		RecurringTime: plan.RecurringTime.ValueInt64(), RecurringTimeType: plan.RecurringTimeType.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Scheduling maintenance failed", err.Error())
		return
	}
	plan.apply(a)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *scheduledMaintenanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var st scheduledMaintenanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	a, err := r.c.GetScheduledMaintenance(ctx, st.MonitorID.ValueString(), st.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx) // finished windows disappear on their own
			return
		}
		resp.Diagnostics.AddError("Reading scheduled maintenance failed", err.Error())
		return
	}
	st.apply(a)
	resp.Diagnostics.Append(resp.State.Set(ctx, &st)...)
}

func (r *scheduledMaintenanceResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Scheduled maintenance cannot be updated", "Every attribute forces replacement; this should be unreachable.")
}

func (r *scheduledMaintenanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var st scheduledMaintenanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.c.DeleteScheduledMaintenance(ctx, st.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Removing scheduled maintenance failed", err.Error())
	}
}

// ImportState expects "<monitor_id>/<window id>".
func (r *scheduledMaintenanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid import ID", "Use <monitor_id>/<scheduled_maintenance_id>.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("monitor_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
