---
page_title: "hetrixtools_server_agent_warning_policies Resource - hetrixtools"
subcategory: ""
description: |-
  Server agent warning policies (CPU, RAM, disk, network, RAID, drive health, ...) for a monitor. The policy document is passed as JSON in the shape of the v3 API's warning-policies endpoint, so every policy the API supports is available. Only the policies named in policies_json are managed and compared. Destroying the resource removes it from state and leaves the policies as they are.
---

# hetrixtools_server_agent_warning_policies (Resource)

Server agent warning policies (CPU, RAM, disk, network, RAID, drive health, ...) for a monitor. The policy document is passed as JSON in the shape of the v3 API's warning-policies endpoint, so every policy the API supports is available. Only the policies named in policies_json are managed and compared. Destroying the resource removes it from state and leaves the policies as they are.

## Example Usage

```terraform
resource "hetrixtools_server_agent_warning_policies" "host" {
  monitor_id = hetrixtools_server_agent.host.monitor_id
  policies_json = jsonencode({
    cpu_usage_warn = { enabled = true, threshold = 90, time_frame = 5, warn_frequency = 60 }
    ram_usage_warn = { enabled = true, threshold = 95, time_frame = 10, warn_frequency = 60 }
  })
}
```

## Schema

### Required

- `monitor_id` (String) Uptime monitor ID.
- `policies_json` (String) JSON object, e.g. jsonencode({cpu_usage_warn = {enabled = true, threshold = 90, time_frame = 5, warn_frequency = 60}}). See the HetrixTools v3 API 'Warning Policies' reference for every key.

### Read-Only

- `id` (String)

## Import

Import is supported using the following syntax:

```shell
terraform import hetrixtools_server_agent_warning_policies.example <monitor_id>
```
