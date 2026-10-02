---
page_title: "hetrixtools_server_agent_processes Data Source - hetrixtools"
subcategory: ""
description: |-
  Running processes reported by a monitor's server agent.
---

# hetrixtools_server_agent_processes (Data Source)

Running processes reported by a monitor's server agent.

## Schema

### Required

- `monitor_id` (String) Identifier for the lookup.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
