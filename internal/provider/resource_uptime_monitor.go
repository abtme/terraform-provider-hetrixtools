package provider

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/abtme/terraform-provider-hetrixtools/internal/client"
)

var (
	_ resource.Resource                   = &uptimeMonitorResource{}
	_ resource.ResourceWithConfigure      = &uptimeMonitorResource{}
	_ resource.ResourceWithImportState    = &uptimeMonitorResource{}
	_ resource.ResourceWithValidateConfig = &uptimeMonitorResource{}
	_ resource.ResourceWithModifyPlan     = &uptimeMonitorResource{}
)

func NewUptimeMonitorResource() resource.Resource { return &uptimeMonitorResource{} }

type uptimeMonitorResource struct{ c *client.Client }

type uptimeMonitorModel struct {
	ID                   types.String `tfsdk:"id"`
	Type                 types.String `tfsdk:"type"`
	Name                 types.String `tfsdk:"name"`
	Target               types.String `tfsdk:"target"`
	Port                 types.Int64  `tfsdk:"port"`
	Category             types.String `tfsdk:"category"`
	Timeout              types.Int64  `tfsdk:"timeout"`
	CheckFrequency       types.Int64  `tfsdk:"check_frequency"`
	FailsBeforeAlert     types.Int64  `tfsdk:"fails_before_alert"`
	FailedLocations      types.Int64  `tfsdk:"failed_locations"`
	Locations            types.Set    `tfsdk:"locations"`
	ContactListID        types.String `tfsdk:"contact_list_id"`
	AlertAfter           types.Int64  `tfsdk:"alert_after"`
	RepeatTimes          types.Int64  `tfsdk:"repeat_times"`
	RepeatEvery          types.Int64  `tfsdk:"repeat_every"`
	PublicReport         types.Bool   `tfsdk:"public_report"`
	ShowTarget           types.Bool   `tfsdk:"show_target"`
	VerifySSLCertificate types.Bool   `tfsdk:"verify_ssl_certificate"`
	VerifySSLHost        types.Bool   `tfsdk:"verify_ssl_host"`
	HTTPMethod           types.String `tfsdk:"http_method"`
	Keyword              types.String `tfsdk:"keyword"`
	AcceptedHTTPCodes    types.Set    `tfsdk:"accepted_http_codes"`
	MaxRedirects         types.Int64  `tfsdk:"max_redirects"`
	SSLExpiryReminder    types.Int64  `tfsdk:"ssl_expiry_reminder_days"`
	DomainExpiryReminder types.Int64  `tfsdk:"domain_expiry_reminder_days"`
	NameserverChangeWarn types.Bool   `tfsdk:"nameserver_change_alert"`
	CheckAuth            types.Bool   `tfsdk:"smtp_check_auth"`
	SMTPUser             types.String `tfsdk:"smtp_user"`
	SMTPPassword         types.String `tfsdk:"smtp_password"`
	Grace                types.Int64  `tfsdk:"grace"`
	ServerAgentID        types.String `tfsdk:"server_agent_id"`
	ServerInfoPublic     types.Bool   `tfsdk:"server_info_public"`
	ServerCPUPublic      types.Bool   `tfsdk:"server_cpu_public"`
	ServerRAMPublic      types.Bool   `tfsdk:"server_ram_public"`
	ServerDiskPublic     types.Bool   `tfsdk:"server_disk_public"`
	ServerNetworkPublic  types.Bool   `tfsdk:"server_network_public"`
}

var alertMinutes = []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 15, 20, 30, 40, 50, 60}
var heartbeatSeconds = []int64{60, 120, 180, 240, 300, 600, 900, 1800, 3600}

func (r *uptimeMonitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_uptime_monitor"
}

func optInt(desc string, vals ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{Optional: true, Computed: true, Description: desc, Validators: vals,
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
}

func optBool(desc string) schema.BoolAttribute {
	return schema.BoolAttribute{Optional: true, Computed: true, Description: desc,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
}

func (r *uptimeMonitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A HetrixTools uptime monitor: website, ping, service (TCP port), SMTP, or server-agent heartbeat. " +
			"Changes are applied through the legacy v2 API and read back through v3, which lags writes by several seconds; " +
			"the provider waits for it.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Monitor ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"type": schema.StringAttribute{Required: true,
				Description:   "Monitor type: website, ping, service, smtp or heartbeat. Changing it replaces the monitor.",
				Validators:    []validator.String{stringvalidator.OneOf(client.TypeWebsite, client.TypePing, client.TypeService, client.TypeSMTP, client.TypeHeartbeat)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"name": schema.StringAttribute{Required: true, Description: "Monitor name (letters, digits, spaces, dots, dashes).",
				Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[A-Za-z0-9 .\-]+$`), "may contain only a-z, A-Z, 0-9, spaces, dots and dashes")}},
			"target": schema.StringAttribute{Optional: true,
				Description: "URL (website) or hostname/IP (ping, service, smtp). Not used by heartbeat monitors."},
			"port": schema.Int64Attribute{Optional: true, Description: "TCP port (service and smtp monitors).",
				Validators: []validator.Int64{int64validator.Between(1, 65535)}},
			"category": schema.StringAttribute{Optional: true, Computed: true, Description: "Free-form category.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"timeout": optInt("Check timeout in seconds (3, 5, 10; 15 for website). For heartbeat: expected heartbeat interval in seconds " +
				"(60-3600). Defaults to 10, or 300 for heartbeat."),
			"check_frequency":    optInt("Minutes between checks: 1, 3, 5 or 10. Default 1. Ignored by heartbeat.", int64validator.OneOf(1, 3, 5, 10)),
			"fails_before_alert": optInt("Failed tries before alerting, 1-3. Default 3. Ignored by heartbeat.", int64validator.Between(1, 3)),
			"failed_locations": schema.Int64Attribute{Optional: true,
				Description: "Locations that must fail before alerting (2-12). Leave unset to let HetrixTools choose automatically.",
				Validators:  []validator.Int64{int64validator.Between(2, 12)}},
			"locations": schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType,
				Description: "Monitoring locations; at least 3 (enforced by HetrixTools). One or more of: " + fmt.Sprint(client.LocationNames()) + ". Not used by heartbeat.",
				Validators:  nil},
			"contact_list_id": schema.StringAttribute{Optional: true, Computed: true,
				Description:   "Contact list ID (see the hetrixtools_contact_lists data source). Contact lists cannot be managed through the API.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"alert_after":            optInt("Alert only after this many minutes (1-10, 15, 20, 30, 40, 50, 60; multiple of check_frequency). 0 disables.", int64validator.Any(int64validator.OneOf(0), int64validator.OneOf(alertMinutes...))),
			"repeat_times":           optInt("Repeat the alert this many times (0-30).", int64validator.Between(0, 30)),
			"repeat_every":           optInt("Repeat the alert every this many minutes (same values as alert_after)."),
			"public_report":          optBool("Make the uptime report public."),
			"show_target":            optBool("Show the monitored target in the uptime report."),
			"verify_ssl_certificate": optBool("Verify the SSL certificate (website)."),
			"verify_ssl_host":        optBool("Verify the SSL hostname (website)."),
			"http_method": schema.StringAttribute{Optional: true, Computed: true, Description: "HTTP method: GET or HEAD (website).",
				Validators:    []validator.String{stringvalidator.OneOf("GET", "HEAD")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"keyword": schema.StringAttribute{Optional: true, Description: "Keyword that must appear in the response (website, max 128 chars).",
				Validators: []validator.String{stringvalidator.LengthAtMost(128)}},
			"accepted_http_codes": schema.SetAttribute{Optional: true, Computed: true, ElementType: types.Int64Type,
				Description: "HTTP status codes counted as healthy (website)."},
			"max_redirects": optInt("Maximum redirects to follow, 0-10 (website).", int64validator.Between(0, 10)),
			"ssl_expiry_reminder_days": optInt("Days before SSL expiry to warn: 0 (off), 1, 2, 3, 5, 10, 15 or 30 (website).",
				int64validator.OneOf(0, 1, 2, 3, 5, 10, 15, 30)),
			"domain_expiry_reminder_days": optInt("Days before domain expiry to warn: 0 (off), 1, 2, 3, 5, 10, 15 or 30.",
				int64validator.OneOf(0, 1, 2, 3, 5, 10, 15, 30)),
			"nameserver_change_alert": optBool("Alert when the target's nameservers change."),
			"smtp_check_auth":         schema.BoolAttribute{Optional: true, Description: "Also test SMTP authentication (smtp). Not readable from the API, so drift is not detected."},
			"smtp_user":               schema.StringAttribute{Optional: true, Description: "SMTP username when smtp_check_auth is set. Not readable from the API."},
			"smtp_password":           schema.StringAttribute{Optional: true, Sensitive: true, Description: "SMTP password when smtp_check_auth is set. Not readable from the API."},
			"grace":                   optInt("Seconds after the heartbeat interval before the monitor is marked down (heartbeat). Default 60.", int64validator.OneOf(heartbeatSeconds...)),
			"server_agent_id": schema.StringAttribute{Computed: true, Sensitive: true,
				Description:   "Server agent id (SID) for heartbeat monitors; give it to the agent installer. Do not publish it.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"server_info_public":    schema.BoolAttribute{Optional: true, Description: "Show Server Info on the public report (heartbeat). Not readable from the API."},
			"server_cpu_public":     schema.BoolAttribute{Optional: true, Description: "Show CPU usage on the public report (heartbeat). Not readable from the API."},
			"server_ram_public":     schema.BoolAttribute{Optional: true, Description: "Show RAM usage on the public report (heartbeat). Not readable from the API."},
			"server_disk_public":    schema.BoolAttribute{Optional: true, Description: "Show disk usage on the public report (heartbeat). Not readable from the API."},
			"server_network_public": schema.BoolAttribute{Optional: true, Description: "Show network usage on the public report (heartbeat). Not readable from the API."},
		},
	}
}

func (r *uptimeMonitorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.c = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *uptimeMonitorResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m uptimeMonitorModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() || !known(m.Type) {
		return
	}
	t := m.Type.ValueString()
	need := func(a path.Path, v interface {
		IsNull() bool
		IsUnknown() bool
	}, what string) {
		if v.IsNull() {
			resp.Diagnostics.AddAttributeError(a, "Missing required attribute", fmt.Sprintf("%s is required for %s monitors.", what, t))
		}
	}
	forbid := func(a path.Path, v interface{ IsNull() bool }, what string) {
		if !v.IsNull() {
			resp.Diagnostics.AddAttributeError(a, "Attribute not valid for this monitor type", fmt.Sprintf("%s does not apply to %s monitors.", what, t))
		}
	}
	switch t {
	case client.TypeHeartbeat:
		forbid(path.Root("target"), m.Target, "target")
		forbid(path.Root("port"), m.Port, "port")
		forbid(path.Root("locations"), m.Locations, "locations")
	default:
		need(path.Root("target"), m.Target, "target")
		need(path.Root("locations"), m.Locations, "locations")
		forbid(path.Root("grace"), m.Grace, "grace")
	}
	switch t {
	case client.TypeService, client.TypeSMTP:
		need(path.Root("port"), m.Port, "port")
	case client.TypePing, client.TypeWebsite:
		forbid(path.Root("port"), m.Port, "port")
	}
	if t != client.TypeWebsite {
		for a, v := range map[string]interface{ IsNull() bool }{"http_method": m.HTTPMethod, "keyword": m.Keyword, "accepted_http_codes": m.AcceptedHTTPCodes,
			"max_redirects": m.MaxRedirects, "ssl_expiry_reminder_days": m.SSLExpiryReminder, "verify_ssl_certificate": m.VerifySSLCertificate, "verify_ssl_host": m.VerifySSLHost} {
			forbid(path.Root(a), v, a)
		}
	}
	if t != client.TypeSMTP {
		for a, v := range map[string]interface{ IsNull() bool }{"smtp_check_auth": m.CheckAuth, "smtp_user": m.SMTPUser, "smtp_password": m.SMTPPassword} {
			forbid(path.Root(a), v, a)
		}
	}
	if t != client.TypeHeartbeat {
		for a, v := range map[string]interface{ IsNull() bool }{"server_info_public": m.ServerInfoPublic, "server_cpu_public": m.ServerCPUPublic,
			"server_ram_public": m.ServerRAMPublic, "server_disk_public": m.ServerDiskPublic, "server_network_public": m.ServerNetworkPublic} {
			forbid(path.Root(a), v, a)
		}
	}
	if known(m.Locations) {
		locs := setStrings(ctx, m.Locations, &resp.Diagnostics)
		valid := map[string]bool{}
		for _, n := range client.LocationNames() {
			valid[n] = true
		}
		for _, l := range locs {
			if !valid[l] {
				resp.Diagnostics.AddAttributeError(path.Root("locations"), "Unknown location", fmt.Sprintf("%q is not one of %v.", l, client.LocationNames()))
			}
		}
		if len(locs) < 3 {
			resp.Diagnostics.AddAttributeError(path.Root("locations"), "Too few locations", "HetrixTools requires at least 3 monitoring locations.")
		}
	}
	if known(m.Timeout) {
		to := m.Timeout.ValueInt64()
		okVal := false
		switch t {
		case client.TypeHeartbeat:
			okVal = contains(heartbeatSeconds, to)
		case client.TypeWebsite:
			okVal = contains([]int64{3, 5, 10, 15}, to)
		default:
			okVal = contains([]int64{3, 5, 10}, to)
		}
		if !okVal {
			resp.Diagnostics.AddAttributeError(path.Root("timeout"), "Invalid timeout", fmt.Sprintf("timeout %d is not accepted for %s monitors.", to, t))
		}
	}
}

// ModifyPlan resolves computed attributes that cannot apply to the monitor's type to
// null. UseStateForUnknown ignores null state, so without this they would show up as
// "known after apply" on every plan.
func (r *uptimeMonitorResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var plan uptimeMonitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() || !known(plan.Type) {
		return
	}
	t := plan.Type.ValueString()
	heartbeat, website := t == client.TypeHeartbeat, t == client.TypeWebsite
	nullInt := func(v *types.Int64) {
		if v.IsUnknown() {
			*v = types.Int64Null()
		}
	}
	nullBool := func(v *types.Bool) {
		if v.IsUnknown() {
			*v = types.BoolNull()
		}
	}
	nullStr := func(v *types.String) {
		if v.IsUnknown() {
			*v = types.StringNull()
		}
	}
	if !heartbeat {
		nullInt(&plan.Grace)
		nullStr(&plan.ServerAgentID)
	} else {
		nullInt(&plan.CheckFrequency)
		nullInt(&plan.FailsBeforeAlert)
		nullInt(&plan.DomainExpiryReminder)
		nullBool(&plan.NameserverChangeWarn)
		if plan.Locations.IsUnknown() {
			plan.Locations = types.SetNull(types.StringType)
		}
	}
	if !website {
		nullStr(&plan.HTTPMethod)
		nullInt(&plan.MaxRedirects)
		nullInt(&plan.SSLExpiryReminder)
		nullBool(&plan.VerifySSLCertificate)
		nullBool(&plan.VerifySSLHost)
		if plan.AcceptedHTTPCodes.IsUnknown() {
			plan.AcceptedHTTPCodes = types.SetNull(types.Int64Type)
		}
	}
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func contains(s []int64, v int64) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// input converts a plan into the legacy API payload, applying documented defaults
// for settings the user left unset.
func (m *uptimeMonitorModel) input(ctx context.Context, diags interface{ Append(...any) }) (client.UptimeMonitorInput, error) {
	in := client.UptimeMonitorInput{Type: m.Type.ValueString(), Name: m.Name.ValueString(), Target: m.Target.ValueString(), ShowTarget: true}
	in.Port = ptrInt(m.Port)
	in.Category = m.Category.ValueString()
	in.ContactList = m.ContactListID.ValueString()
	in.AlertAfter, in.RepeatTimes, in.RepeatEvery = zeroToNil(ptrInt(m.AlertAfter)), zeroToNil(ptrInt(m.RepeatTimes)), zeroToNil(ptrInt(m.RepeatEvery))
	if known(m.PublicReport) {
		in.Public = m.PublicReport.ValueBool()
	}
	if known(m.ShowTarget) {
		in.ShowTarget = m.ShowTarget.ValueBool()
	}

	heartbeat := in.Type == client.TypeHeartbeat
	in.Timeout = 10
	if heartbeat {
		in.Timeout = 300
	}
	if known(m.Timeout) {
		in.Timeout = m.Timeout.ValueInt64()
	}
	if heartbeat {
		g := int64(60)
		if known(m.Grace) {
			g = m.Grace.ValueInt64()
		}
		in.Grace = &g
		in.INFOPub, in.CPUPub, in.RAMPub = m.ServerInfoPublic.ValueBool(), m.ServerCPUPublic.ValueBool(), m.ServerRAMPublic.ValueBool()
		in.DISKPub, in.NETPub = m.ServerDiskPublic.ValueBool(), m.ServerNetworkPublic.ValueBool()
		return in, nil
	}

	f, tries := int64(1), int64(3)
	if known(m.CheckFrequency) {
		f = m.CheckFrequency.ValueInt64()
	}
	if known(m.FailsBeforeAlert) {
		tries = m.FailsBeforeAlert.ValueInt64()
	}
	in.Frequency, in.FailsBefore = &f, &tries
	in.FailedLocation = ptrInt(m.FailedLocations)
	in.VerSSLCert, in.VerSSLHost = m.VerifySSLCertificate.ValueBool(), m.VerifySSLHost.ValueBool()
	in.DomainExpiryReminder = m.DomainExpiryReminder.ValueInt64()
	in.NSChangeAlert = m.NameserverChangeWarn.ValueBool()

	var d []string
	if known(m.Locations) {
		d = make([]string, 0)
		for _, e := range m.Locations.Elements() {
			d = append(d, e.(types.String).ValueString())
		}
	}
	sort.Strings(d)
	in.Locations = d

	switch in.Type {
	case client.TypeWebsite:
		in.Method = "GET"
		if known(m.HTTPMethod) {
			in.Method = m.HTTPMethod.ValueString()
		}
		in.Keyword = m.Keyword.ValueString()
		if known(m.AcceptedHTTPCodes) {
			for _, e := range m.AcceptedHTTPCodes.Elements() {
				in.HTTPCodes = append(in.HTTPCodes, e.(types.Int64).ValueInt64())
			}
		}
		if len(in.HTTPCodes) == 0 {
			in.HTTPCodes = []int64{200}
		}
		mr := int64(5)
		if known(m.MaxRedirects) {
			mr = m.MaxRedirects.ValueInt64()
		}
		in.MaxRedirects = &mr
		in.SSLExpiryReminder = m.SSLExpiryReminder.ValueInt64()
	case client.TypeSMTP:
		in.CheckAuth, in.SMTPUser, in.SMTPPass = m.CheckAuth.ValueBool(), m.SMTPUser.ValueString(), m.SMTPPassword.ValueString()
	}
	return in, nil
}

func zeroToNil(p *int64) *int64 {
	if p == nil || *p == 0 {
		return nil
	}
	return p
}

// apply copies API state into the model. Settings the API cannot return are left
// as configured; "optional-only" settings stay null when the user did not set them.
func (m *uptimeMonitorModel) apply(ctx context.Context, a *client.UptimeMonitor, d *diagSink) {
	m.ID = types.StringValue(a.ID)
	m.Type = types.StringValue(a.Type)
	m.Name = types.StringValue(a.Name)
	if a.Target != nil && a.Type != client.TypeHeartbeat {
		m.Target = types.StringValue(*a.Target)
	}
	m.Port = intOrNull(a.Port)
	m.Category = types.StringValue(a.Category)
	m.Timeout = types.Int64Value(a.Timeout)
	m.PublicReport = types.BoolValue(a.PublicReport)
	m.ShowTarget = types.BoolValue(a.PublicTarget)
	m.AlertAfter = types.Int64Value(a.AlertAfterMinutes)
	m.RepeatTimes = types.Int64Value(a.RepeatAlertTimes)
	m.RepeatEvery = types.Int64Value(a.RepeatAlertFrequency)
	if len(a.ContactLists) > 0 {
		m.ContactListID = types.StringValue(a.ContactLists[0])
	} else {
		m.ContactListID = types.StringValue("")
	}

	if a.Type == client.TypeHeartbeat {
		g := a.Grace
		m.Grace = types.Int64Value(g)
		m.CheckFrequency, m.FailsBeforeAlert = types.Int64Null(), types.Int64Null()
		m.Locations = types.SetNull(types.StringType)
		m.VerifySSLCertificate, m.VerifySSLHost = types.BoolNull(), types.BoolNull()
		m.HTTPMethod, m.MaxRedirects = types.StringNull(), types.Int64Null()
		m.AcceptedHTTPCodes = types.SetNull(types.Int64Type)
		m.SSLExpiryReminder, m.DomainExpiryReminder, m.NameserverChangeWarn = types.Int64Null(), types.Int64Null(), types.BoolNull()
		return
	}
	m.Grace = types.Int64Null()
	m.CheckFrequency = intOrNull(a.CheckFrequency)
	m.FailsBeforeAlert = intOrNull(a.NumberOfTries)
	if !m.FailedLocations.IsNull() {
		m.FailedLocations = intOrNull(a.TriggeringLocations)
	}
	m.Locations = d.set(ctx, a.EnabledLocations())
	m.VerifySSLCertificate = types.BoolValue(a.VerifySSLCertificate)
	m.VerifySSLHost = types.BoolValue(a.VerifySSLHostname)
	m.DomainExpiryReminder = types.Int64Value(0)
	if a.DomainExpirationWarn {
		m.DomainExpiryReminder = types.Int64Value(a.DomainExpirationDays)
	}
	m.NameserverChangeWarn = types.BoolValue(a.NameserversChangeWarn)

	if a.Type == client.TypeWebsite {
		m.HTTPMethod = strOrNull(a.HTTPMethod)
		if !m.Keyword.IsNull() || (a.Keyword != nil && *a.Keyword != "") {
			m.Keyword = strOrNull(a.Keyword)
		}
		m.MaxRedirects = intOrNull(a.MaxRedirects)
		codes := a.AcceptedCodes()
		m.AcceptedHTTPCodes = d.int64Set(ctx, codes)
		m.SSLExpiryReminder = types.Int64Value(0)
		if a.SSLExpirationWarn {
			m.SSLExpiryReminder = types.Int64Value(a.SSLExpirationDays)
		}
	} else {
		m.HTTPMethod, m.MaxRedirects = types.StringNull(), types.Int64Null()
		m.AcceptedHTTPCodes = types.SetNull(types.Int64Type)
		m.SSLExpiryReminder = types.Int64Null()
		m.VerifySSLCertificate, m.VerifySSLHost = types.BoolNull(), types.BoolNull()
		m.Keyword = types.StringNull()
	}
}

// writeOnly lists attributes the API cannot return, so they are never compared with a read-back.
var writeOnly = map[string]bool{"ID": true, "ServerAgentID": true, "SMTPUser": true, "SMTPPassword": true, "CheckAuth": true,
	"ServerInfoPublic": true, "ServerCPUPublic": true, "ServerRAMPublic": true, "ServerDiskPublic": true, "ServerNetworkPublic": true,
	"FailedLocations": true}

// matches reports whether the v3 read side has caught up with a write: every attribute
// the plan sets to a concrete value must read back identically. v3 lags writes by
// several seconds, so an early read returns the old values.
func (m *uptimeMonitorModel) matches(a *client.UptimeMonitor) bool {
	got := *m
	got.apply(context.Background(), a, &diagSink{&diag.Diagnostics{}})
	pv, gv := reflect.ValueOf(*m), reflect.ValueOf(got)
	for i := 0; i < pv.NumField(); i++ {
		name := pv.Type().Field(i).Name
		if writeOnly[name] {
			continue
		}
		want, ok := pv.Field(i).Interface().(attr.Value)
		if !ok || want.IsNull() || want.IsUnknown() {
			continue
		}
		if !want.Equal(gv.Field(i).Interface().(attr.Value)) {
			return false
		}
	}
	return true
}

func (r *uptimeMonitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan uptimeMonitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	in, err := plan.input(ctx, nil)
	if err != nil {
		resp.Diagnostics.AddError("Invalid monitor", err.Error())
		return
	}
	id, serverID, err := r.c.CreateUptimeMonitor(ctx, in)
	if err != nil {
		resp.Diagnostics.AddError("Creating uptime monitor failed", err.Error())
		return
	}
	// Persist the id immediately so a polling failure does not orphan the monitor.
	plan.ID = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)

	a, err := r.c.WaitForUptimeMonitor(ctx, id, nil)
	if a == nil || !stale(&resp.Diagnostics, "new uptime monitor", err) {
		return
	}
	plan.apply(ctx, a, &diagSink{&resp.Diagnostics})
	plan.ServerAgentID = types.StringNull()
	if plan.Type.ValueString() == client.TypeHeartbeat {
		plan.ServerAgentID = types.StringValue(serverID)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *uptimeMonitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var st uptimeMonitorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	a, err := r.c.GetUptimeMonitor(ctx, st.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Reading uptime monitor failed", err.Error())
		return
	}
	st.apply(ctx, a, &diagSink{&resp.Diagnostics})
	if a.Type == client.TypeHeartbeat && st.ServerAgentID.IsNull() {
		sid, err := r.c.GetServerAgentID(ctx, a.ID)
		if err != nil {
			resp.Diagnostics.AddError("Reading server agent id failed", err.Error())
			return
		}
		if sid != "" {
			st.ServerAgentID = types.StringValue(sid)
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &st)...)
}

func (r *uptimeMonitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, st uptimeMonitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	in, err := plan.input(ctx, nil)
	if err != nil {
		resp.Diagnostics.AddError("Invalid monitor", err.Error())
		return
	}
	id := st.ID.ValueString()
	if err := r.c.UpdateUptimeMonitor(ctx, id, in); err != nil {
		resp.Diagnostics.AddError("Updating uptime monitor failed", err.Error())
		return
	}
	a, err := r.c.WaitForUptimeMonitor(ctx, id, plan.matches)
	if a == nil || !stale(&resp.Diagnostics, "uptime monitor update", err) {
		return
	}
	plan.ID = st.ID
	plan.ServerAgentID = st.ServerAgentID
	plan.apply(ctx, a, &diagSink{&resp.Diagnostics})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *uptimeMonitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var st uptimeMonitorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.c.DeleteUptimeMonitor(ctx, st.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Deleting uptime monitor failed", err.Error())
	}
}

func (r *uptimeMonitorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
