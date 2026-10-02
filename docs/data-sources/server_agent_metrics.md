---
page_title: "hetrixtools_server_agent_metrics Data Source - hetrixtools"
subcategory: ""
description: |-
  Metrics reported by a monitor's server agent.
---

# hetrixtools_server_agent_metrics (Data Source)

Metrics reported by a monitor's server agent.

## Schema

### Required

- `monitor_id` (String) Identifier for the lookup.

### Optional

- `after` (String) Passed to the API as the `after` query parameter.
- `before` (String) Passed to the API as the `before` query parameter.
- `interval` (String) Passed to the API as the `interval` query parameter.
- `period` (String) Passed to the API as the `period` query parameter.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
