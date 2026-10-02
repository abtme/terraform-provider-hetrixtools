---
page_title: "hetrixtools_uptime_monitor Resource - hetrixtools"
subcategory: ""
description: |-
  A HetrixTools uptime monitor: website, ping, service (TCP port), SMTP, or server-agent heartbeat. Changes are applied through the legacy v2 API and read back through v3, which lags writes by several seconds; the provider waits for it.
---

# hetrixtools_uptime_monitor (Resource)

A HetrixTools uptime monitor: website, ping, service (TCP port), SMTP, or server-agent heartbeat. Changes are applied through the legacy v2 API and read back through v3, which lags writes by several seconds; the provider waits for it.

## Example Usage

```terraform
data "hetrixtools_contact_lists" "default" {
  name = "Default Contact"
}

# TCP port check (a "service" monitor).
resource "hetrixtools_uptime_monitor" "db" {
  type            = "service"
  name            = "db"
  target          = "db.example.com"
  port            = 5432
  locations       = ["amsterdam", "london", "frankfurt"]
  contact_list_id = data.hetrixtools_contact_lists.default.lists[0].id
}

resource "hetrixtools_uptime_monitor" "site" {
  type                = "website"
  name                = "site"
  target              = "https://example.com"
  locations           = ["amsterdam", "london", "frankfurt"]
  keyword             = "Example Domain"
  accepted_http_codes = [200, 301]
}

# Server-agent heartbeat; pass server_agent_id to the agent installer.
resource "hetrixtools_uptime_monitor" "host" {
  type    = "heartbeat"
  name    = "host"
  timeout = 300
  grace   = 60
}
```

## Schema

### Required

- `name` (String) Monitor name (letters, digits, spaces, dots, dashes).
- `type` (String) Monitor type: website, ping, service, smtp or heartbeat. Changing it replaces the monitor.

### Optional

- `accepted_http_codes` (Set of Number) HTTP status codes counted as healthy (website).
- `alert_after` (Number) Alert only after this many minutes (1-10, 15, 20, 30, 40, 50, 60; multiple of check_frequency). 0 disables.
- `category` (String) Free-form category.
- `check_frequency` (Number) Minutes between checks: 1, 3, 5 or 10. Default 1. Ignored by heartbeat.
- `contact_list_id` (String) Contact list ID (see the hetrixtools_contact_lists data source). Contact lists cannot be managed through the API.
- `domain_expiry_reminder_days` (Number) Days before domain expiry to warn: 0 (off), 1, 2, 3, 5, 10, 15 or 30.
- `failed_locations` (Number) Locations that must fail before alerting (2-12). Leave unset to let HetrixTools choose automatically.
- `fails_before_alert` (Number) Failed tries before alerting, 1-3. Default 3. Ignored by heartbeat.
- `grace` (Number) Seconds after the heartbeat interval before the monitor is marked down (heartbeat). Default 60.
- `http_method` (String) HTTP method: GET or HEAD (website).
- `keyword` (String) Keyword that must appear in the response (website, max 128 chars).
- `locations` (Set of String) Monitoring locations; at least 3 (enforced by HetrixTools). One or more of: [amsterdam dallas frankfurt london mumbai new_york san_francisco sao_paulo singapore sydney tokyo warsaw]. Not used by heartbeat.
- `max_redirects` (Number) Maximum redirects to follow, 0-10 (website).
- `nameserver_change_alert` (Boolean) Alert when the target's nameservers change.
- `port` (Number) TCP port (service and smtp monitors).
- `public_report` (Boolean) Make the uptime report public.
- `repeat_every` (Number) Repeat the alert every this many minutes (same values as alert_after).
- `repeat_times` (Number) Repeat the alert this many times (0-30).
- `server_cpu_public` (Boolean) Show CPU usage on the public report (heartbeat). Not readable from the API.
- `server_disk_public` (Boolean) Show disk usage on the public report (heartbeat). Not readable from the API.
- `server_info_public` (Boolean) Show Server Info on the public report (heartbeat). Not readable from the API.
- `server_network_public` (Boolean) Show network usage on the public report (heartbeat). Not readable from the API.
- `server_ram_public` (Boolean) Show RAM usage on the public report (heartbeat). Not readable from the API.
- `show_target` (Boolean) Show the monitored target in the uptime report.
- `smtp_check_auth` (Boolean) Also test SMTP authentication (smtp). Not readable from the API, so drift is not detected.
- `smtp_password` (String) SMTP password when smtp_check_auth is set. Not readable from the API. (sensitive)
- `smtp_user` (String) SMTP username when smtp_check_auth is set. Not readable from the API.
- `ssl_expiry_reminder_days` (Number) Days before SSL expiry to warn: 0 (off), 1, 2, 3, 5, 10, 15 or 30 (website).
- `target` (String) URL (website) or hostname/IP (ping, service, smtp). Not used by heartbeat monitors.
- `timeout` (Number) Check timeout in seconds (3, 5, 10; 15 for website). For heartbeat: expected heartbeat interval in seconds (60-3600). Defaults to 10, or 300 for heartbeat.
- `verify_ssl_certificate` (Boolean) Verify the SSL certificate (website).
- `verify_ssl_host` (Boolean) Verify the SSL hostname (website).

### Read-Only

- `id` (String) Monitor ID.
- `server_agent_id` (String) Server agent id (SID) for heartbeat monitors; give it to the agent installer. Do not publish it. (sensitive)

## Import

Import is supported using the following syntax:

```shell
terraform import hetrixtools_uptime_monitor.example <monitor_id>
```
