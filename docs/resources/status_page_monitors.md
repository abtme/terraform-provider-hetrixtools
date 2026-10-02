---
page_title: "hetrixtools_status_page_monitors Resource - hetrixtools"
subcategory: ""
description: |-
  Monitors shown on an existing HetrixTools status page. Additive: only the listed monitors are managed, other monitors already on the page are left alone. Destroying removes the listed monitors from the page. Not yet verified against a live status page.
---

# hetrixtools_status_page_monitors (Resource)

Monitors shown on an existing HetrixTools status page. Additive: only the listed monitors are managed, other monitors already on the page are left alone. Destroying removes the listed monitors from the page. Not yet verified against a live status page.

## Schema

### Required

- `monitor_ids` (Set of String) Uptime or blacklist monitor IDs (matching the page's type).
- `status_page_id` (String) Status page ID.

### Read-Only

- `id` (String)

## Import

Import is supported using the following syntax:

```shell
terraform import hetrixtools_status_page_monitors.example <status_page_id>
```
