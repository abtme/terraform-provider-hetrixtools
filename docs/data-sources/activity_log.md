---
page_title: "hetrixtools_activity_log Data Source - hetrixtools"
subcategory: ""
description: |-
  Account activity log.
---

# hetrixtools_activity_log (Data Source)

Account activity log.

## Schema

### Optional

- `exclude_browsing` (String) Passed to the API as the `exclude_browsing` query parameter.
- `page` (String) Passed to the API as the `page` query parameter.
- `per_page` (String) Passed to the API as the `per_page` query parameter.
- `search` (String) Passed to the API as the `search` query parameter.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
