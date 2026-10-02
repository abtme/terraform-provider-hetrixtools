---
page_title: "hetrixtools_scheduled_maintenance Resource - hetrixtools"
subcategory: ""
description: |-
  A scheduled maintenance window for an uptime monitor. HetrixTools cannot edit windows, so any change replaces it.
---

# hetrixtools_scheduled_maintenance (Resource)

A scheduled maintenance window for an uptime monitor. HetrixTools cannot edit windows, so any change replaces it.

## Example Usage

```terraform
resource "hetrixtools_scheduled_maintenance" "db" {
  monitor_id = hetrixtools_uptime_monitor.db.id
  start      = "2027-02-01 10:00"
  end        = "2027-02-01 11:00"
  timezone   = "Europe/London"
}
```

## Schema

### Required

- `end` (String) End, YYYY-MM-DD HH:MM in the given timezone.
- `monitor_id` (String)
- `start` (String) Start, YYYY-MM-DD HH:MM in the given timezone.
- `timezone` (String) IANA timezone, e.g. UTC or Europe/London.

### Optional

- `recurring_time` (Number) Repeat interval value; set together with recurring_time_type.
- `recurring_time_type` (String) hour, day, week, month or year.
- `with_notifications` (Boolean) Send notifications during the window.

### Read-Only

- `id` (String)

## Import

Import is supported using the following syntax:

```shell
terraform import hetrixtools_scheduled_maintenance.example <monitor_id>/<scheduled_maintenance_id>
```
