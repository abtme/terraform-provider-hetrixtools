package provider

import (
	"context"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/abtme/terraform-provider-hetrixtools/internal/client"
)

// Status pages themselves cannot be created through the API; these resources manage
// what an existing page contains. Neither has been exercised against a live account
// (it had no status page), so they follow the API reference only.

// ---- hetrixtools_status_page_monitors ----

var (
	_ resource.Resource                = &statusPageMonitorsResource{}
	_ resource.ResourceWithConfigure   = &statusPageMonitorsResource{}
	_ resource.ResourceWithImportState = &statusPageMonitorsResource{}
)

func NewStatusPageMonitorsResource() resource.Resource { return &statusPageMonitorsResource{} }

type statusPageMonitorsResource struct{ c *client.Client }

type statusPageMonitorsModel struct {
	ID           types.String `tfsdk:"id"`
	StatusPageID types.String `tfsdk:"status_page_id"`
	MonitorIDs   types.Set    `tfsdk:"monitor_ids"`
}

func (r *statusPageMonitorsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_status_page_monitors"
}

func (r *statusPageMonitorsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Monitors shown on an existing HetrixTools status page. Additive: only the listed monitors are managed, " +
			"other monitors already on the page are left alone. Destroying removes the listed monitors from the page. " +
			"Not yet verified against a live status page.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"status_page_id": schema.StringAttribute{Required: true, Description: "Status page ID.", PlanModifiers: replaceString()},
			"monitor_ids":    schema.SetAttribute{Required: true, ElementType: types.StringType, Description: "Uptime or blacklist monitor IDs (matching the page's type)."},
		},
	}
}

func (r *statusPageMonitorsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func diffIDs(have, want []string) (add, remove []string) {
	h, w := map[string]bool{}, map[string]bool{}
	for _, x := range have {
		h[x] = true
	}
	for _, x := range want {
		w[x] = true
		if !h[x] {
			add = append(add, x)
		}
	}
	for _, x := range have {
		if !w[x] {
			remove = append(remove, x)
		}
	}
	sort.Strings(add)
	sort.Strings(remove)
	return
}

func (r *statusPageMonitorsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan statusPageMonitorsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	want := setStrings(ctx, plan.MonitorIDs, &resp.Diagnostics)
	page, err := r.c.GetStatusPage(ctx, plan.StatusPageID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Reading status page failed", err.Error())
		return
	}
	add, _ := diffIDs(page.Monitors, want)
	if err := r.c.AddStatusPageMonitors(ctx, page.ID, add); err != nil {
		resp.Diagnostics.AddError("Adding monitors to status page failed", err.Error())
		return
	}
	plan.ID = plan.StatusPageID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *statusPageMonitorsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, st statusPageMonitorsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	add, remove := diffIDs(setStrings(ctx, st.MonitorIDs, &resp.Diagnostics), setStrings(ctx, plan.MonitorIDs, &resp.Diagnostics))
	page := plan.StatusPageID.ValueString()
	if err := r.c.AddStatusPageMonitors(ctx, page, add); err != nil {
		resp.Diagnostics.AddError("Adding monitors to status page failed", err.Error())
		return
	}
	if err := r.c.RemoveStatusPageMonitors(ctx, page, remove); err != nil {
		resp.Diagnostics.AddError("Removing monitors from status page failed", err.Error())
		return
	}
	plan.ID = plan.StatusPageID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *statusPageMonitorsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var st statusPageMonitorsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	page, err := r.c.GetStatusPage(ctx, st.StatusPageID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Reading status page failed", err.Error())
		return
	}
	on := map[string]bool{}
	for _, id := range page.Monitors {
		on[id] = true
	}
	var present []string
	for _, id := range setStrings(ctx, st.MonitorIDs, &resp.Diagnostics) {
		if on[id] {
			present = append(present, id)
		}
	}
	st.MonitorIDs = stringSet(ctx, present, &resp.Diagnostics)
	st.ID = st.StatusPageID
	resp.Diagnostics.Append(resp.State.Set(ctx, &st)...)
}

func (r *statusPageMonitorsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var st statusPageMonitorsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.c.RemoveStatusPageMonitors(ctx, st.StatusPageID.ValueString(), setStrings(ctx, st.MonitorIDs, &resp.Diagnostics)); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Removing monitors from status page failed", err.Error())
	}
}

func (r *statusPageMonitorsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("status_page_id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("monitor_ids"), types.SetValueMust(types.StringType, nil))...)
}

// ---- hetrixtools_status_page_announcement ----

var (
	_ resource.Resource              = &announcementResource{}
	_ resource.ResourceWithConfigure = &announcementResource{}
)

func NewStatusPageAnnouncementResource() resource.Resource { return &announcementResource{} }

type announcementResource struct{ c *client.Client }

type announcementModel struct {
	ID           types.String `tfsdk:"id"`
	StatusPageID types.String `tfsdk:"status_page_id"`
	Title        types.String `tfsdk:"title"`
	Body         types.String `tfsdk:"body"`
	Color        types.String `tfsdk:"color"`
	AffectedIDs  types.Set    `tfsdk:"affected_monitor_ids"`
}

func (r *announcementResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_status_page_announcement"
}

func (r *announcementResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The announcement banner on a status page / bulk report, set through the legacy API. It overwrites any " +
			"existing announcement. The API cannot delete an announcement, so destroying sets the colour to none and keeps the title. " +
			"The announcement is write-only through this API: drift is not detected. Not yet verified against a live status page.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"status_page_id": schema.StringAttribute{Required: true, Description: "Status page (bulk report) ID.", PlanModifiers: replaceString()},
			"title":          schema.StringAttribute{Required: true, Description: "Announcement title (cannot be empty)."},
			"body":           schema.StringAttribute{Optional: true, Description: "Message; use \\n for new lines."},
			"color": schema.StringAttribute{Required: true, Description: "none, success, info, warning or danger.",
				Validators: []validator.String{stringvalidator.OneOf("none", "success", "info", "warning", "danger")}},
			"affected_monitor_ids": schema.SetAttribute{Optional: true, ElementType: types.StringType, Description: "Monitors affected by the announcement."},
		},
	}
}

func (r *announcementResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *announcementResource) put(ctx context.Context, m *announcementModel, diags *diagSink) error {
	if err := r.c.SetBulkReportAnnouncement(ctx, m.StatusPageID.ValueString(), m.Title.ValueString(), m.Body.ValueString(),
		m.Color.ValueString(), setStrings(ctx, m.AffectedIDs, diags.d)); err != nil {
		return err
	}
	m.ID = m.StatusPageID
	return nil
}

func (r *announcementResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan announcementModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.put(ctx, &plan, &diagSink{&resp.Diagnostics}); err != nil {
		resp.Diagnostics.AddError("Setting announcement failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *announcementResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan announcementModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.put(ctx, &plan, &diagSink{&resp.Diagnostics}); err != nil {
		resp.Diagnostics.AddError("Setting announcement failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *announcementResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// The legacy API is write-only and the v3 field names/colours are not guaranteed to line up; keep state as written.
	var st announcementModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.c.GetStatusPage(ctx, st.StatusPageID.ValueString()); err != nil && client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &st)...)
}

func (r *announcementResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var st announcementModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.c.SetBulkReportAnnouncement(ctx, st.StatusPageID.ValueString(), st.Title.ValueString(), st.Body.ValueString(), "none", nil); err != nil {
		resp.Diagnostics.AddError("Clearing announcement failed", err.Error())
	}
}
