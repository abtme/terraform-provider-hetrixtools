package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
)

// Monitor types as exposed by the v3 API.
const (
	TypeWebsite   = "website"
	TypePing      = "ping"
	TypeService   = "service"
	TypeSMTP      = "smtp"
	TypeHeartbeat = "heartbeat"
)

// Locations maps the provider's canonical names to the legacy API's short codes.
var locationCodes = map[string]string{
	"new_york": "nyc", "san_francisco": "sfo", "dallas": "dal", "amsterdam": "ams",
	"london": "lon", "frankfurt": "fra", "singapore": "sgp", "sydney": "syd",
	"sao_paulo": "sao", "tokyo": "tok", "mumbai": "mba", "warsaw": "waw",
}

// LocationNames returns the canonical location names, sorted.
func LocationNames() []string {
	out := make([]string, 0, len(locationCodes))
	for k := range locationCodes {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// UptimeMonitor is the v3 read model. Telemetry fields are included so data
// sources can expose them; resources only map the writable subset.
type UptimeMonitor struct {
	ID                    string                     `json:"id"`
	Name                  string                     `json:"name"`
	Type                  string                     `json:"type"`
	Target                *string                    `json:"target"`
	Port                  *int64                     `json:"port"`
	Keyword               *string                    `json:"keyword"`
	Category              string                     `json:"category"`
	Timeout               int64                      `json:"timeout"`
	Grace                 int64                      `json:"grace"`
	HeartbeatType         *string                    `json:"heartbeat_type"`
	CronExpression        *string                    `json:"cron_expression"`
	CronTimezone          *string                    `json:"cron_timezone"`
	CheckFrequency        *int64                     `json:"check_frequency"`
	ContactLists          []string                   `json:"contact_lists"`
	Locations             map[string]json.RawMessage `json:"locations"`
	UptimeStatus          string                     `json:"uptime_status"`
	MonitorStatus         string                     `json:"monitor_status"`
	SSLExpirationWarn     bool                       `json:"ssl_expiration_warn"`
	SSLExpirationDays     int64                      `json:"ssl_expiration_warn_days"`
	DomainExpirationWarn  bool                       `json:"domain_expiration_warn"`
	DomainExpirationDays  int64                      `json:"domain_expiration_warn_days"`
	NameserversChangeWarn bool                       `json:"nameservers_change_warn"`
	PublicReport          bool                       `json:"public_report"`
	PublicTarget          bool                       `json:"public_target"`
	MaxRedirects          *int64                     `json:"max_redirects"`
	HTTPMethod            *string                    `json:"http_method"`
	AcceptedHTTPCodes     []any                      `json:"accepted_http_codes"`
	VerifySSLCertificate  bool                       `json:"verify_ssl_certificate"`
	VerifySSLHostname     bool                       `json:"verify_ssl_hostname"`
	NumberOfTries         *int64                     `json:"number_of_tries"`
	TriggeringLocations   *int64                     `json:"triggering_locations"`
	AlertAfterMinutes     int64                      `json:"alert_after_minutes"`
	RepeatAlertTimes      int64                      `json:"repeat_alert_times"`
	RepeatAlertFrequency  int64                      `json:"repeat_alert_frequency"`
	HasAgent              bool                       `json:"has_agent"`
	CreatedAt             int64                      `json:"created_at"`
	Raw                   json.RawMessage            `json:"-"`
}

// EnabledLocations returns the canonical names of locations the monitor checks from.
func (m *UptimeMonitor) EnabledLocations() []string {
	out := make([]string, 0, len(m.Locations))
	for k := range m.Locations {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// AcceptedCodes normalises the accepted HTTP codes, which may arrive as numbers or strings.
func (m *UptimeMonitor) AcceptedCodes() []int64 {
	var out []int64
	for _, v := range m.AcceptedHTTPCodes {
		switch t := v.(type) {
		case float64:
			out = append(out, int64(t))
		case string:
			if n, err := strconv.ParseInt(t, 10, 64); err == nil {
				out = append(out, n)
			}
		}
	}
	return out
}

// ListFilter narrows ListUptimeMonitors.
type ListFilter struct {
	ID, Name, Target, Category, Type, UptimeStatus, MonitorStatus string
}

type uptimeListResponse struct {
	Monitors []json.RawMessage `json:"monitors"`
	Meta     struct {
		Pagination struct {
			Last int `json:"last"`
		} `json:"pagination"`
	} `json:"meta"`
}

// ListUptimeMonitors returns every monitor matching the filter, across pages.
func (c *Client) ListUptimeMonitors(ctx context.Context, f ListFilter) ([]UptimeMonitor, error) {
	var all []UptimeMonitor
	for page := 1; ; page++ {
		q := url.Values{"per_page": {"200"}, "page": {strconv.Itoa(page)}}
		for k, v := range map[string]string{"id": f.ID, "name": f.Name, "target": f.Target, "category": f.Category,
			"type": f.Type, "uptime_status": f.UptimeStatus, "monitor_status": f.MonitorStatus} {
			if v != "" {
				q.Set(k, v)
			}
		}
		var resp uptimeListResponse
		if err := c.do(ctx, request{method: "GET", path: "/uptime-monitors", query: q, out: &resp}); err != nil {
			return nil, err
		}
		for _, raw := range resp.Monitors {
			var m UptimeMonitor
			if err := json.Unmarshal(raw, &m); err != nil {
				return nil, fmt.Errorf("hetrixtools: decode uptime monitor: %w", err)
			}
			m.Raw = raw
			all = append(all, m)
		}
		if page >= resp.Meta.Pagination.Last {
			return all, nil
		}
	}
}

// GetUptimeMonitor returns ErrNotFound when no monitor has the id. v3 has no
// per-id GET, so this is a filtered list.
func (c *Client) GetUptimeMonitor(ctx context.Context, id string) (*UptimeMonitor, error) {
	ms, err := c.ListUptimeMonitors(ctx, ListFilter{ID: id})
	if err != nil {
		if IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	for i := range ms {
		if ms[i].ID == id {
			return &ms[i], nil
		}
	}
	return nil, ErrNotFound
}

// UptimeMonitorInput is the legacy v2 add/edit payload. The same endpoint
// creates (no MID) and edits (MID set). Pointer fields are omitted when nil.
type UptimeMonitorInput struct {
	MID  string // set to edit
	Type string // website|ping|service|smtp|heartbeat

	Name     string
	Target   string
	Port     *int64
	Category string

	Timeout        int64
	Frequency      *int64
	FailsBefore    *int64
	FailedLocation *int64
	Grace          *int64 // heartbeat

	ContactList string
	AlertAfter  *int64
	RepeatTimes *int64
	RepeatEvery *int64

	Public     bool
	ShowTarget bool
	VerSSLCert bool
	VerSSLHost bool

	Locations []string

	// website
	Method       string
	Keyword      string
	HTTPCodes    []int64
	MaxRedirects *int64

	SSLExpiryReminder    int64
	DomainExpiryReminder int64
	NSChangeAlert        bool

	// smtp
	CheckAuth bool
	SMTPUser  string
	SMTPPass  string

	// heartbeat (server agent) report visibility
	INFOPub, CPUPub, RAMPub, DISKPub, NETPub bool
}

func (in *UptimeMonitorInput) legacyType() (int, error) {
	switch in.Type {
	case TypeWebsite:
		return 1, nil
	case TypePing, TypeService:
		return 2, nil
	case TypeSMTP:
		return 3, nil
	case TypeHeartbeat:
		return 9, nil
	}
	return 0, fmt.Errorf("hetrixtools: unsupported monitor type %q", in.Type)
}

func (in *UptimeMonitorInput) payload() (map[string]any, error) {
	t, err := in.legacyType()
	if err != nil {
		return nil, err
	}
	p := map[string]any{
		"Type":        t,
		"Name":        in.Name,
		"Timeout":     in.Timeout,
		"ContactList": in.ContactList,
		"Category":    in.Category,
		"Public":      in.Public,
		"ShowTarget":  in.ShowTarget,
		// Optional numeric fields are always sent, empty meaning "disabled", so an
		// edit can clear them instead of silently keeping the old value.
		"AlertAfter":  optInt(in.AlertAfter),
		"RepeatTimes": optInt(in.RepeatTimes),
		"RepeatEvery": optInt(in.RepeatEvery),
	}
	if in.MID != "" {
		p["MID"] = in.MID
	}

	if in.Type == TypeHeartbeat {
		if in.Grace != nil {
			p["Grace"] = *in.Grace
		}
		p["INFOPub"], p["CPUPub"], p["RAMPub"], p["DISKPub"], p["NETPub"] = in.INFOPub, in.CPUPub, in.RAMPub, in.DISKPub, in.NETPub
		return p, nil
	}

	p["Target"] = in.Target
	if in.Frequency != nil {
		p["Frequency"] = *in.Frequency
	}
	if in.FailsBefore != nil {
		p["FailsBeforeAlert"] = *in.FailsBefore
	}
	p["FailedLocations"] = optInt(in.FailedLocation)
	p["VerSSLCert"], p["VerSSLHost"] = in.VerSSLCert, in.VerSSLHost

	locs := map[string]bool{}
	for _, code := range locationCodes {
		locs[code] = false
	}
	for _, name := range in.Locations {
		code, ok := locationCodes[name]
		if !ok {
			return nil, fmt.Errorf("hetrixtools: unknown location %q", name)
		}
		locs[code] = true
	}
	p["Locations"] = locs

	switch in.Type {
	case TypeWebsite:
		p["Method"] = in.Method
		p["Keyword"] = in.Keyword
		codes := ""
		for i, c := range in.HTTPCodes {
			if i > 0 {
				codes += ","
			}
			codes += strconv.FormatInt(c, 10)
		}
		p["HTTPCodes"] = codes
		if in.MaxRedirects != nil {
			p["MaxRedirects"] = *in.MaxRedirects
		}
		p["SSLExpiryReminder"] = in.SSLExpiryReminder
	case TypePing, TypeService:
		p["Port"] = ""
		if in.Type == TypeService && in.Port != nil {
			p["Port"] = *in.Port
		}
	case TypeSMTP:
		if in.Port != nil {
			p["Port"] = *in.Port
		}
		p["CheckAuth"], p["SMTPUser"], p["SMTPPass"] = in.CheckAuth, in.SMTPUser, in.SMTPPass
	}
	if in.Type != TypeHeartbeat {
		p["DomainExpiryReminder"] = in.DomainExpiryReminder
		p["NSChangeAlert"] = boolInt(in.NSChangeAlert)
	}
	return p, nil
}

func optInt(v *int64) any {
	if v == nil {
		return ""
	}
	return *v
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

type actionResponse struct {
	Status    string `json:"status"`
	MonitorID string `json:"monitor_id"`
	ServerID  string `json:"server_id"`
	Action    string `json:"action"`
}

// CreateUptimeMonitor adds a monitor and returns its id and, for heartbeat
// monitors, the server agent id. The legacy add endpoint ignores MID, so edits
// must go through UpdateUptimeMonitor or they silently create duplicates.
func (c *Client) CreateUptimeMonitor(ctx context.Context, in UptimeMonitorInput) (id, serverID string, err error) {
	in.MID = ""
	return c.saveUptime(ctx, "/uptime/add/", in)
}

// UpdateUptimeMonitor edits an existing monitor in place (id is preserved).
// The endpoint applies partial payloads, but the provider always sends the
// full desired state so removed settings are cleared rather than kept.
func (c *Client) UpdateUptimeMonitor(ctx context.Context, id string, in UptimeMonitorInput) error {
	in.MID = id
	_, _, err := c.saveUptime(ctx, "/uptime/edit/", in)
	return err
}

func (c *Client) saveUptime(ctx context.Context, path string, in UptimeMonitorInput) (string, string, error) {
	p, err := in.payload()
	if err != nil {
		return "", "", err
	}
	var resp actionResponse
	if err := c.do(ctx, request{method: "POST", path: path, legacy: true, body: p, out: &resp}); err != nil {
		return "", "", err
	}
	if resp.MonitorID == "" {
		return "", "", fmt.Errorf("hetrixtools: %s returned no monitor_id", path)
	}
	return resp.MonitorID, resp.ServerID, nil
}

// WaitForUptimeMonitor polls the v3 API until the monitor is visible and ok
// returns true for it. v3 reads lag legacy writes by several seconds, so every
// write must be followed by this before state is read back.
func (c *Client) WaitForUptimeMonitor(ctx context.Context, id string, ok func(*UptimeMonitor) bool) (*UptimeMonitor, error) {
	return pollUntil(ctx, func() (*UptimeMonitor, bool, error) {
		m, err := c.GetUptimeMonitor(ctx, id)
		if err != nil {
			if IsNotFound(err) {
				return nil, false, nil
			}
			return nil, false, err
		}
		return m, ok == nil || ok(m), nil
	})
}

// DeleteUptimeMonitor removes a monitor. A monitor that is already gone is not an error.
func (c *Client) DeleteUptimeMonitor(ctx context.Context, id string) error {
	err := c.do(ctx, request{method: "POST", path: "/uptime/delete/", legacy: true, body: map[string]string{"MID": id}})
	var e *Error
	if err != nil && asError(err, &e) && e.Message == "monitor id does not exist" {
		return nil
	}
	return err
}
