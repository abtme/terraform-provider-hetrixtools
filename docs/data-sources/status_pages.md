---
page_title: "hetrixtools_status_pages Data Source - hetrixtools"
subcategory: ""
description: |-
  Status pages in the account (they cannot be created through the API).
---

# hetrixtools_status_pages (Data Source)

Status pages in the account (they cannot be created through the API).

## Schema

### Optional

- `name` (String) Return only pages with exactly this name.

### Read-Only

- `pages` (List of Object) Matching status pages.

<a id="nestedatt--pages"></a>
### Nested Schema for `pages`

Read-Only:

- `id` (String) Status page ID.
- `monitor_ids` (List of String) Monitors on the page.
- `name` (String) Name.
- `type` (String) uptime or blacklist.
