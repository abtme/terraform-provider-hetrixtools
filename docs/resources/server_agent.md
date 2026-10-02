---
page_title: "hetrixtools_server_agent Resource - hetrixtools"
subcategory: ""
description: |-
  Attaches a server monitoring agent id to an existing website/ping/service/smtp uptime monitor. (Heartbeat monitors already carry one: see hetrixtools_uptime_monitor.server_agent_id.) Destroying detaches it.
---

# hetrixtools_server_agent (Resource)

Attaches a server monitoring agent id to an existing website/ping/service/smtp uptime monitor. (Heartbeat monitors already carry one: see hetrixtools_uptime_monitor.server_agent_id.) Destroying detaches it.

## Example Usage

```terraform
# Attach a server agent id to a non-heartbeat monitor.
resource "hetrixtools_server_agent" "host" {
  monitor_id = hetrixtools_uptime_monitor.db.id
}
```

## Schema

### Required

- `monitor_id` (String) Uptime monitor ID.

### Read-Only

- `agent_id` (String) Server agent id (SID) for the agent installer. Do not publish it. (sensitive)
- `id` (String)

## Import

Import is supported using the following syntax:

```shell
terraform import hetrixtools_server_agent.example <monitor_id>
```
