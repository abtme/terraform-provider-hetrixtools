---
page_title: "hetrixtools_blacklist_check_ipv4 Data Source - hetrixtools"
subcategory: ""
description: |-
  On-demand blacklist check of an IPv4 address (consumes API check credits, can take minutes).
---

# hetrixtools_blacklist_check_ipv4 (Data Source)

On-demand blacklist check of an IPv4 address (consumes API check credits, can take minutes).

## Schema

### Required

- `value` (String) Identifier for the lookup.

### Read-Only

- `json` (String) API response as JSON; decode with jsondecode().
