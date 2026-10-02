---
page_title: "hetrixtools_uptime_network_diagnostics Data Source - hetrixtools"
subcategory: ""
description: |-
  Network diagnostics (traceroute/ping) captured for a monitor.
---

# hetrixtools_uptime_network_diagnostics (Data Source)

Network diagnostics (traceroute/ping) captured for a monitor.

## Schema

### Required

- `monitor_id` (String) Identifier for the lookup.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
