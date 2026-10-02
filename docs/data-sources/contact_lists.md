---
page_title: "hetrixtools_contact_lists Data Source - hetrixtools"
subcategory: ""
description: |-
  Contact lists in the account. Only id, name and default flag are exposed: the lists hold webhook and token credentials that should not land in Terraform state. Contact lists cannot be managed through the HetrixTools API.
---

# hetrixtools_contact_lists (Data Source)

Contact lists in the account. Only id, name and default flag are exposed: the lists hold webhook and token credentials that should not land in Terraform state. Contact lists cannot be managed through the HetrixTools API.

## Example Usage

```terraform
data "hetrixtools_contact_lists" "default" {
  name = "Default Contact"
}
```

## Schema

### Optional

- `name` (String) Return only lists with exactly this name.

### Read-Only

- `lists` (List of Object) Matching contact lists.

<a id="nestedatt--lists"></a>
### Nested Schema for `lists`

Read-Only:

- `default` (Boolean) Whether this is the default list.
- `id` (String) Contact list ID.
- `name` (String) Name.
