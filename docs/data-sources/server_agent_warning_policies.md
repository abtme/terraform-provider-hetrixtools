---
page_title: "hetrixtools_server_agent_warning_policies Data Source - hetrixtools"
subcategory: ""
description: |-
  Current warning policies of a monitor's server agent.
---

# hetrixtools_server_agent_warning_policies (Data Source)

Current warning policies of a monitor's server agent.

## Schema

### Required

- `monitor_id` (String) Identifier for the lookup.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
