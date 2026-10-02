---
page_title: "hetrixtools_monitor_private_notes Resource - hetrixtools"
subcategory: ""
description: |-
  Private notes on an uptime monitor (never shown on reports). Destroying clears them.
---

# hetrixtools_monitor_private_notes (Resource)

Private notes on an uptime monitor (never shown on reports). Destroying clears them.

## Example Usage

```terraform
resource "hetrixtools_monitor_private_notes" "db" {
  monitor_id = hetrixtools_uptime_monitor.db.id
  notes      = "Owner: platform team"
}
```

## Schema

### Required

- `monitor_id` (String) Uptime monitor ID.
- `notes` (String) Notes text, at most 1024 UTF-8 bytes.

### Read-Only

- `id` (String)

## Import

Import is supported using the following syntax:

```shell
terraform import hetrixtools_monitor_private_notes.example <monitor_id>
```
