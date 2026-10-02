---
page_title: "hetrixtools_blacklist_monitors Data Source - hetrixtools"
subcategory: ""
description: |-
  Blacklist monitors in the account.
---

# hetrixtools_blacklist_monitors (Data Source)

Blacklist monitors in the account.

## Schema

### Optional

- `target` (String) Return only the monitor for exactly this target.

### Read-Only

- `monitors` (List of Object) Matching monitors.

<a id="nestedatt--monitors"></a>
### Nested Schema for `monitors`

Read-Only:

- `contact_list_ids` (List of String) Contact list IDs.
- `id` (String) Monitor ID.
- `listed_count` (Number) Number of RBLs currently listing the target.
- `name` (String) Label.
- `report_id` (String) Report ID.
- `status` (String) active, disabled or processing.
- `target` (String) Target.
- `type` (String) ipv4 or domain.
