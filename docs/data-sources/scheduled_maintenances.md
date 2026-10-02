---
page_title: "hetrixtools_scheduled_maintenances Data Source - hetrixtools"
subcategory: ""
description: |-
  Scheduled maintenance windows.
---

# hetrixtools_scheduled_maintenances (Data Source)

Scheduled maintenance windows.

## Schema

### Optional

- `monitor_id` (String) Return only windows for this monitor.

### Read-Only

- `windows` (List of Object) Matching windows.

<a id="nestedatt--windows"></a>
### Nested Schema for `windows`

Read-Only:

- `end` (String) End.
- `id` (String) Window ID.
- `monitor_id` (String) Monitor ID.
- `recurring` (Boolean) Recurring window.
- `start` (String) Start.
- `timezone` (String) Timezone.
- `with_notifications` (Boolean) Notifications enabled.
