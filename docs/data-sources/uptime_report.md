---
page_title: "hetrixtools_uptime_report Data Source - hetrixtools"
subcategory: ""
description: |-
  Uptime report for a monitor.
---

# hetrixtools_uptime_report (Data Source)

Uptime report for a monitor.

## Example Usage

```terraform
data "hetrixtools_uptime_report" "db" {
  monitor_id = hetrixtools_uptime_monitor.db.id
}

output "uptime_summary" {
  value = jsondecode(data.hetrixtools_uptime_report.db.json).summary
}
```

## Schema

### Required

- `monitor_id` (String) Identifier for the lookup.

### Optional

- `after` (String) Passed to the API as the `after` query parameter.
- `before` (String) Passed to the API as the `before` query parameter.
- `period` (String) Passed to the API as the `period` query parameter.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
