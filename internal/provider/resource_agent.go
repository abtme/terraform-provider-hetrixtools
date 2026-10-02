package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/abtme/terraform-provider-hetrixtools/internal/client"
)

func replaceString() []planmodifier.String {
	return []planmodifier.String{stringplanmodifier.RequiresReplace()}
}

// importMonitorID sets monitor_id (and id, when the resource has one) from the import ID.
func importMonitorID(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, withID bool) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("monitor_id"), req.ID)...)
	if withID {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	}
}

// ---- hetrixtools_server_agent: attach a server agent to an uptime monitor ----

var (
	_ resource.Resource                = &serverAgentResource{}
	_ resource.ResourceWithConfigure   = &serverAgentResource{}
	_ resource.ResourceWithImportState = &serverAgentResource{}
)

func NewServerAgentResource() resource.Resource { return &serverAgentResource{} }

type serverAgentResource struct{ c *client.Client }

type serverAgentModel struct {
	ID        types.String `tfsdk:"id"`
	MonitorID types.String `tfsdk:"monitor_id"`
	AgentID   types.String `tfsdk:"agent_id"`
}

func (r *serverAgentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_server_agent"
}

func (r *serverAgentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Attaches a server monitoring agent id to an existing website/ping/service/smtp uptime monitor. " +
			"(Heartbeat monitors already carry one: see hetrixtools_uptime_monitor.server_agent_id.) Destroying detaches it.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"monitor_id": schema.StringAttribute{Required: true, Description: "Uptime monitor ID.", PlanModifiers: replaceString()},
			"agent_id": schema.StringAttribute{Computed: true, Sensitive: true, Description: "Server agent id (SID) for the agent installer. Do not publish it.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func (r *serverAgentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *serverAgentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan serverAgentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := plan.MonitorID.ValueString()
	agent, err := r.c.GetServerAgentID(ctx, id)
	if err == nil && agent == "" {
		agent, err = r.c.AttachServerAgent(ctx, id)
	}
	if err != nil {
		resp.Diagnostics.AddError("Attaching server agent failed", err.Error())
		return
	}
	plan.ID, plan.AgentID = types.StringValue(id), types.StringValue(agent)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *serverAgentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var st serverAgentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	agent, err := r.c.GetServerAgentID(ctx, st.MonitorID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Reading server agent failed", err.Error())
		return
	}
	if agent == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	st.AgentID = types.StringValue(agent)
	resp.Diagnostics.Append(resp.State.Set(ctx, &st)...)
}

func (r *serverAgentResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Server agent cannot be updated", "monitor_id forces replacement; this should be unreachable.")
}

func (r *serverAgentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var st serverAgentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.c.DetachServerAgent(ctx, st.MonitorID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Detaching server agent failed", err.Error())
	}
}

func (r *serverAgentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importMonitorID(ctx, req, resp, true)
}

// ---- hetrixtools_server_agent_warning_policies ----

var (
	_ resource.Resource                = &warningPoliciesResource{}
	_ resource.ResourceWithConfigure   = &warningPoliciesResource{}
	_ resource.ResourceWithImportState = &warningPoliciesResource{}
)

func NewServerAgentWarningPoliciesResource() resource.Resource { return &warningPoliciesResource{} }

type warningPoliciesResource struct{ c *client.Client }

type warningPoliciesModel struct {
	ID           types.String `tfsdk:"id"`
	MonitorID    types.String `tfsdk:"monitor_id"`
	PoliciesJSON types.String `tfsdk:"policies_json"`
}

func (r *warningPoliciesResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_server_agent_warning_policies"
}

func (r *warningPoliciesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Server agent warning policies (CPU, RAM, disk, network, RAID, drive health, ...) for a monitor. " +
			"The policy document is passed as JSON in the shape of the v3 API's warning-policies endpoint, so every policy " +
			"the API supports is available. Only the policies named in policies_json are managed and compared. " +
			"Destroying the resource removes it from state and leaves the policies as they are.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"monitor_id": schema.StringAttribute{Required: true, Description: "Uptime monitor ID.", PlanModifiers: replaceString()},
			"policies_json": schema.StringAttribute{Required: true,
				Description: "JSON object, e.g. jsonencode({cpu_usage_warn = {enabled = true, threshold = 90, time_frame = 5, warn_frequency = 60}}). " +
					"See the HetrixTools v3 API 'Warning Policies' reference for every key.",
				Validators: nil},
		},
	}
}

func (r *warningPoliciesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *warningPoliciesResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m warningPoliciesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if !known(m.PoliciesJSON) {
		return
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(m.PoliciesJSON.ValueString()), &obj); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("policies_json"), "Invalid JSON", "policies_json must be a JSON object: "+err.Error())
	}
}

func (r *warningPoliciesResource) put(ctx context.Context, m *warningPoliciesModel) error {
	if err := r.c.SetWarningPolicies(ctx, m.MonitorID.ValueString(), json.RawMessage(m.PoliciesJSON.ValueString())); err != nil {
		return err
	}
	m.ID = m.MonitorID
	return nil
}

func (r *warningPoliciesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan warningPoliciesModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.put(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Setting warning policies failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *warningPoliciesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan warningPoliciesModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.put(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Setting warning policies failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *warningPoliciesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var st warningPoliciesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	raw, err := r.c.GetWarningPolicies(ctx, st.MonitorID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Reading warning policies failed", err.Error())
		return
	}
	var actual any
	if err := json.Unmarshal(raw, &actual); err != nil {
		resp.Diagnostics.AddError("Decoding warning policies failed", err.Error())
		return
	}
	// Imported (no document yet): adopt everything. Otherwise compare only managed keys.
	if st.PoliciesJSON.IsNull() || st.PoliciesJSON.ValueString() == "" {
		st.PoliciesJSON = types.StringValue(string(raw))
	} else {
		var want any
		if err := json.Unmarshal([]byte(st.PoliciesJSON.ValueString()), &want); err == nil {
			sub := subset(want, actual)
			if !jsonEqual(want, sub) {
				b, _ := json.Marshal(sub)
				st.PoliciesJSON = types.StringValue(string(b))
			}
		}
	}
	st.ID = st.MonitorID
	resp.Diagnostics.Append(resp.State.Set(ctx, &st)...)
}

func (r *warningPoliciesResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}

func (r *warningPoliciesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importMonitorID(ctx, req, resp, true)
}

// subset projects actual onto the shape of want: objects keep only want's keys,
// arrays and scalars are taken whole. This lets config name just the policies it manages.
func subset(want, actual any) any {
	w, wok := want.(map[string]any)
	a, aok := actual.(map[string]any)
	if !wok || !aok {
		return actual
	}
	out := map[string]any{}
	for k, wv := range w {
		if av, ok := a[k]; ok {
			out[k] = subset(wv, av)
		}
	}
	return out
}

func jsonEqual(a, b any) bool {
	return reflect.DeepEqual(normalizeNumbers(a), normalizeNumbers(b))
}

func normalizeNumbers(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			t[k] = normalizeNumbers(x)
		}
		return t
	case []any:
		for i, x := range t {
			t[i] = normalizeNumbers(x)
		}
		return t
	}
	return v
}

// ---- hetrixtools_monitor_private_notes ----

var (
	_ resource.Resource                = &privateNotesResource{}
	_ resource.ResourceWithConfigure   = &privateNotesResource{}
	_ resource.ResourceWithImportState = &privateNotesResource{}
)

func NewMonitorPrivateNotesResource() resource.Resource { return &privateNotesResource{} }

type privateNotesResource struct{ c *client.Client }

type privateNotesModel struct {
	ID        types.String `tfsdk:"id"`
	MonitorID types.String `tfsdk:"monitor_id"`
	Notes     types.String `tfsdk:"notes"`
}

func (r *privateNotesResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor_private_notes"
}

func (r *privateNotesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Private notes on an uptime monitor (never shown on reports). Destroying clears them.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"monitor_id": schema.StringAttribute{Required: true, Description: "Uptime monitor ID.", PlanModifiers: replaceString()},
			"notes":      schema.StringAttribute{Required: true, Description: "Notes text, at most 1024 UTF-8 bytes."},
		},
	}
}

func (r *privateNotesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *privateNotesResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m privateNotesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if known(m.Notes) && len(m.Notes.ValueString()) > 1024 {
		resp.Diagnostics.AddAttributeError(path.Root("notes"), "Notes too long",
			fmt.Sprintf("notes are %d bytes; HetrixTools allows 1024 UTF-8 bytes.", len(m.Notes.ValueString())))
	}
}

func (r *privateNotesResource) put(ctx context.Context, m *privateNotesModel) error {
	if err := r.c.SetPrivateNotes(ctx, m.MonitorID.ValueString(), m.Notes.ValueString()); err != nil {
		return err
	}
	m.ID = m.MonitorID
	return nil
}

func (r *privateNotesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan privateNotesModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.put(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Setting private notes failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *privateNotesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan privateNotesModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.put(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Setting private notes failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *privateNotesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var st privateNotesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	n, err := r.c.GetPrivateNotes(ctx, st.MonitorID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Reading private notes failed", err.Error())
		return
	}
	st.Notes = types.StringValue(n)
	st.ID = st.MonitorID
	resp.Diagnostics.Append(resp.State.Set(ctx, &st)...)
}

func (r *privateNotesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var st privateNotesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.c.SetPrivateNotes(ctx, st.MonitorID.ValueString(), ""); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Clearing private notes failed", err.Error())
	}
}

func (r *privateNotesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importMonitorID(ctx, req, resp, true)
}

var _ = bytes.NewBuffer
var _ = strings.TrimSpace
