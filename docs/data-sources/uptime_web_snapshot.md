---
page_title: "hetrixtools_uptime_web_snapshot Data Source - hetrixtools"
subcategory: ""
description: |-
  Latest web snapshot captured for a website monitor.
---

# hetrixtools_uptime_web_snapshot (Data Source)

Latest web snapshot captured for a website monitor.

## Schema

### Required

- `monitor_id` (String) Identifier for the lookup.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
