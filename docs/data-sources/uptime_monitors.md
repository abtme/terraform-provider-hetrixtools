---
page_title: "hetrixtools_uptime_monitors Data Source - hetrixtools"
subcategory: ""
description: |-
  Uptime monitors in the account, optionally filtered. For full telemetry use the uptime_report data source.
---

# hetrixtools_uptime_monitors (Data Source)

Uptime monitors in the account, optionally filtered. For full telemetry use the uptime_report data source.

## Schema

### Optional

- `category` (String) Category filter.
- `id` (String) Return only the monitor with this ID.
- `monitor_status` (String) active, paused, disabled, maint or maint_dnd.
- `name` (String) Name filter.
- `target` (String) Target filter.
- `type` (String) website, ping, service, smtp or heartbeat.
- `uptime_status` (String) up or down.

### Read-Only

- `monitors` (List of Object) Matching monitors.

<a id="nestedatt--monitors"></a>
### Nested Schema for `monitors`

Read-Only:

- `category` (String) Category.
- `contact_list_ids` (List of String) Contact list IDs.
- `id` (String) Monitor ID.
- `monitor_status` (String) active, paused, disabled, maint or maint_dnd.
- `name` (String) Name.
- `port` (Number) Port, when applicable.
- `target` (String) Target (empty for heartbeat).
- `type` (String) Type.
- `uptime_status` (String) up or down.
