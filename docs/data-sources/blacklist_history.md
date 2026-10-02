---
page_title: "hetrixtools_blacklist_history Data Source - hetrixtools"
subcategory: ""
description: |-
  Blacklist/delist events.
---

# hetrixtools_blacklist_history (Data Source)

Blacklist/delist events.

## Schema

### Optional

- `after` (String) Passed to the API as the `after` query parameter.
- `before` (String) Passed to the API as the `before` query parameter.
- `change` (String) Passed to the API as the `change` query parameter.
- `cidr` (String) Passed to the API as the `cidr` query parameter.
- `exact_name` (String) Passed to the API as the `exact_name` query parameter.
- `exact_target` (String) Passed to the API as the `exact_target` query parameter.
- `include_api_checks` (String) Passed to the API as the `include_api_checks` query parameter.
- `name` (String) Passed to the API as the `name` query parameter.
- `page` (String) Passed to the API as the `page` query parameter.
- `per_page` (String) Passed to the API as the `per_page` query parameter.
- `rbl` (String) Passed to the API as the `rbl` query parameter.
- `target` (String) Passed to the API as the `target` query parameter.
- `type` (String) Passed to the API as the `type` query parameter.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
