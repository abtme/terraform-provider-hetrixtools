---
page_title: "hetrixtools_monitor_maintenance Resource - hetrixtools"
subcategory: ""
description: |-
  Puts an uptime monitor into (or out of) maintenance mode right now. Destroying the resource takes the monitor out of maintenance.
---

# hetrixtools_monitor_maintenance (Resource)

Puts an uptime monitor into (or out of) maintenance mode right now. Destroying the resource takes the monitor out of maintenance.

## Example Usage

```terraform
resource "hetrixtools_monitor_maintenance" "db" {
  monitor_id         = hetrixtools_uptime_monitor.db.id
  enabled            = true
  with_notifications = false
}
```

## Schema

### Required

- `enabled` (Boolean) Whether maintenance mode is on.
- `monitor_id` (String) Uptime monitor ID.

### Optional

- `with_notifications` (Boolean) Keep sending notifications during maintenance.

### Read-Only

- `id` (String)

## Import

Import is supported using the following syntax:

```shell
terraform import hetrixtools_monitor_maintenance.example <monitor_id>
```
