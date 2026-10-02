---
page_title: "hetrixtools_uptime_location_fail_log Data Source - hetrixtools"
subcategory: ""
description: |-
  Per-location failure log for a monitor.
---

# hetrixtools_uptime_location_fail_log (Data Source)

Per-location failure log for a monitor.

## Schema

### Required

- `monitor_id` (String) Identifier for the lookup.

### Optional

- `page` (String) Passed to the API as the `page` query parameter.
- `per_page` (String) Passed to the API as the `per_page` query parameter.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
