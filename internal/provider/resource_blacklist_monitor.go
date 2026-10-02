package provider

import (
	"context"
	"regexp"
	"strings"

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

var (
	_ resource.Resource                = &blacklistMonitorResource{}
	_ resource.ResourceWithConfigure   = &blacklistMonitorResource{}
	_ resource.ResourceWithImportState = &blacklistMonitorResource{}
)

func NewBlacklistMonitorResource() resource.Resource { return &blacklistMonitorResource{} }

type blacklistMonitorResource struct{ c *client.Client }

type blacklistMonitorModel struct {
	ID            types.String `tfsdk:"id"`
	Target        types.String `tfsdk:"target"`
	Label         types.String `tfsdk:"label"`
	ContactListID types.String `tfsdk:"contact_list_id"`
	Type          types.String `tfsdk:"type"`
	ReportID      types.String `tfsdk:"report_id"`
	Status        types.String `tfsdk:"status"`
}

func (r *blacklistMonitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_blacklist_monitor"
}

func (r *blacklistMonitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A HetrixTools blacklist monitor for a single IPv4 address or domain. IP ranges and CIDR blocks are " +
			"not supported here because the API expands them into many monitors; declare one resource per address.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Blacklist monitor ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"target": schema.StringAttribute{Required: true, Description: "IPv4 address or domain. Changing it replaces the monitor.",
				Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[^\s/]+$`),
					"must be a single IP address or domain (no ranges or CIDR blocks)")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"label": schema.StringAttribute{Optional: true, Description: "Label shown for the monitor."},
			"contact_list_id": schema.StringAttribute{Optional: true, Computed: true,
				Description:   "Contact list ID. HetrixTools can change but not clear it.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"type":      schema.StringAttribute{Computed: true, Description: "ipv4 or domain.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"report_id": schema.StringAttribute{Computed: true, Description: "Blacklist report ID.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"status":    schema.StringAttribute{Computed: true, Description: "active, disabled or processing."},
		},
	}
}

func (r *blacklistMonitorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (m *blacklistMonitorModel) apply(a *client.BlacklistMonitor) {
	m.ID = types.StringValue(a.ID)
	m.Target = types.StringValue(a.Target)
	m.Type = types.StringValue(a.Type)
	m.ReportID = types.StringValue(a.ReportID)
	m.Status = types.StringValue(a.Status)
	if a.Name == "" {
		m.Label = types.StringNull()
	} else {
		m.Label = types.StringValue(a.Name)
	}
	m.ContactListID = types.StringValue("")
	if len(a.ContactLists) > 0 {
		m.ContactListID = types.StringValue(a.ContactLists[0])
	}
}

func (r *blacklistMonitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan blacklistMonitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	target := plan.Target.ValueString()
	if err := r.c.AddBlacklistMonitor(ctx, target, plan.Label.ValueString(), plan.ContactListID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Adding blacklist monitor failed", err.Error())
		return
	}
	a, err := r.c.WaitForBlacklistMonitor(ctx, target, nil)
	if err != nil {
		resp.Diagnostics.AddError("Waiting for new blacklist monitor", err.Error())
		return
	}
	plan.apply(a)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *blacklistMonitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var st blacklistMonitorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	a, err := r.c.GetBlacklistMonitor(ctx, st.Target.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Reading blacklist monitor failed", err.Error())
		return
	}
	st.apply(a)
	resp.Diagnostics.Append(resp.State.Set(ctx, &st)...)
}

func (r *blacklistMonitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan blacklistMonitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	target := plan.Target.ValueString()
	if err := r.c.EditBlacklistMonitor(ctx, target, plan.Label.ValueString(), plan.ContactListID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Editing blacklist monitor failed", err.Error())
		return
	}
	want := plan.Label.ValueString()
	a, err := r.c.WaitForBlacklistMonitor(ctx, target, func(m *client.BlacklistMonitor) bool {
		return m.Name == want && (!known(plan.ContactListID) || plan.ContactListID.ValueString() == "" ||
			(len(m.ContactLists) > 0 && m.ContactLists[0] == plan.ContactListID.ValueString()))
	})
	if err != nil {
		resp.Diagnostics.AddError("Waiting for blacklist monitor update", err.Error())
		return
	}
	plan.apply(a)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *blacklistMonitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var st blacklistMonitorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.c.DeleteBlacklistMonitor(ctx, st.Target.ValueString()); err != nil && !strings.Contains(err.Error(), "does not exist") {
		resp.Diagnostics.AddError("Deleting blacklist monitor failed", err.Error())
	}
}

// ImportState takes the monitor's target (blacklist monitors are keyed by it).
func (r *blacklistMonitorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("target"), req.ID)...)
}
