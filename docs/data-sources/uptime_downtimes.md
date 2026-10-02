---
page_title: "hetrixtools_uptime_downtimes Data Source - hetrixtools"
subcategory: ""
description: |-
  Downtime events for a monitor.
---

# hetrixtools_uptime_downtimes (Data Source)

Downtime events for a monitor.

## Schema

### Required

- `monitor_id` (String) Identifier for the lookup.

### Optional

- `after` (String) Passed to the API as the `after` query parameter.
- `before` (String) Passed to the API as the `before` query parameter.
- `page` (String) Passed to the API as the `page` query parameter.
- `per_page` (String) Passed to the API as the `per_page` query parameter.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
