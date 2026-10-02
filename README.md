# terraform-provider-hetrixtools

Terraform / OpenTofu provider for [HetrixTools](https://hetrixtools.com): uptime monitors (website, ping,
service/TCP port, SMTP, server-agent heartbeat), blacklist monitors, maintenance, status-page membership and
server agents. It talks to both API generations, because the v3 REST API is mostly read-only and the writes
for monitors still live in the legacy v2 token-in-path API.

> Not affiliated with or endorsed by HetrixTools.

```hcl
terraform {
  required_providers {
    hetrixtools = { source = "registry.terraform.io/abtme/hetrixtools" }
  }
}

provider "hetrixtools" {} # token from HETRIXTOOLS_API_TOKEN

data "hetrixtools_contact_lists" "default" { name = "Default Contact" }

resource "hetrixtools_uptime_monitor" "db" {
  type            = "service"          # website | ping | service | smtp | heartbeat
  name            = "db"
  target          = "db.example.com"
  port            = 5432
  locations       = ["amsterdam", "london", "frankfurt"] # HetrixTools requires at least 3
  contact_list_id = data.hetrixtools_contact_lists.default.lists[0].id
}
```

Use the fully qualified source above with OpenTofu: its own registry mirrors the Terraform Registry with a delay.

## Coverage

| Resource | API | Verified live |
|---|---|---|
| `hetrixtools_uptime_monitor` (all 5 types) | v2 write, v3 read | yes: create, update, drift, import, destroy |
| `hetrixtools_blacklist_monitor` | v2 write, v3 read | yes |
| `hetrixtools_monitor_maintenance` | v3 | yes |
| `hetrixtools_scheduled_maintenance` | v3 | yes (incl. non-UTC timezone) |
| `hetrixtools_server_agent` | v3 | yes |
| `hetrixtools_server_agent_warning_policies` | v3 | yes |
| `hetrixtools_monitor_private_notes` | v3 | yes |
| `hetrixtools_status_page_monitors` | v3 | **no**: needs a status page, which the API cannot create |
| `hetrixtools_status_page_announcement` | v2 | **no**: same |

Data sources: typed `contact_lists`, `uptime_monitors`, `blacklist_monitors`, `status_pages`,
`scheduled_maintenances`; JSON-passthrough (`json` attribute, use `jsondecode`) for `account_limits`, `api_scope`,
`activity_log`, `blacklists`, `blacklist_report`, `blacklist_history`, `uptime_report`, `uptime_downtimes`,
`uptime_location_fail_log`, `uptime_network_diagnostics`, `uptime_web_snapshot`, `server_agent_metrics`,
`server_agent_processes`, `server_agent_warning_policies`, `blacklist_check_ipv4`, `blacklist_check_domain`.
The JSON data sources are written from the API reference and only `account_limits`, `api_scope` and
`uptime_report` have been run against a live account.

Not manageable through any HetrixTools API, so not in this provider: contact lists, status pages themselves,
sub-accounts, billing. Heartbeat *cron-job* monitors are not creatable through the legacy API either.

## Behaviour worth knowing

- **Reads lag writes.** The v3 list endpoints return old data for roughly 5 to 15 seconds after a write (up to
  about 75 seconds for maintenance status). The provider polls until the change is visible, so applies of
  monitors take 20 to 60 seconds. If it times out it records the latest read and warns instead of failing.
- **At least 3 monitoring locations**, enforced by HetrixTools.
- **Rate limits** are handled in the client (spacing plus 429 retry). The legacy API also has a monthly call
  quota by plan (see the `account_limits` data source), and every legacy write counts.
- Settings the API never returns (`smtp_*`, `server_*_public`) cannot be drift-checked.
- `hetrixtools_server_agent_warning_policies` takes the policy document as JSON, in the shape of the v3
  warning-policies endpoint, and only compares the policies you name.
- Importing: uptime monitors by id; blacklist monitors by target; others by monitor id (see each resource).

## Development

```sh
go test ./...
go build -o terraform-provider-hetrixtools .
```

Use a `dev_overrides` block in a CLI config file (`TF_CLI_CONFIG_FILE`) pointing at the repo directory to run it
locally. See `NOTES.md` for the API quirks found while building this.

## Licence

MIT.
