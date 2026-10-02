---
page_title: "hetrixtools_blacklist_monitor Resource - hetrixtools"
subcategory: ""
description: |-
  A HetrixTools blacklist monitor for a single IPv4 address or domain. IP ranges and CIDR blocks are not supported here because the API expands them into many monitors; declare one resource per address.
---

# hetrixtools_blacklist_monitor (Resource)

A HetrixTools blacklist monitor for a single IPv4 address or domain. IP ranges and CIDR blocks are not supported here because the API expands them into many monitors; declare one resource per address.

## Example Usage

```terraform
resource "hetrixtools_blacklist_monitor" "mx" {
  target          = "mail.example.com"
  label           = "mail"
  contact_list_id = data.hetrixtools_contact_lists.default.lists[0].id
}
```

## Schema

### Required

- `target` (String) IPv4 address or domain. Changing it replaces the monitor.

### Optional

- `contact_list_id` (String) Contact list ID. HetrixTools can change but not clear it.
- `label` (String) Label shown for the monitor.

### Read-Only

- `id` (String) Blacklist monitor ID.
- `report_id` (String) Blacklist report ID.
- `status` (String) active, disabled or processing.
- `type` (String) ipv4 or domain.

## Import

Import is supported using the following syntax:

```shell
terraform import hetrixtools_blacklist_monitor.example <target>
```
