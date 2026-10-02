---
page_title: "Provider: HetrixTools"
description: |-
  Manage HetrixTools uptime monitors, blacklist monitors, maintenance, status pages and server agents.
---

# HetrixTools Provider

Manage HetrixTools uptime monitors, blacklist monitors, maintenance, status pages and server agents. Covers the v3 REST API and the legacy v1/v2 endpoints that v3 does not replace.

This is a community provider, not affiliated with or endorsed by HetrixTools.

## Example Usage

```terraform
terraform {
  required_providers {
    hetrixtools = {
      source = "registry.terraform.io/abtme/hetrixtools"
    }
  }
}

# Token from the HETRIXTOOLS_API_TOKEN environment variable.
provider "hetrixtools" {}
```

## Notes

- HetrixTools requires at least 3 monitoring locations per monitor.
- The v3 read API lags writes by several seconds (up to about a minute for maintenance status), so applies wait for it.
- Contact lists and status pages cannot be created through any HetrixTools API; use the data sources to reference them.
- The legacy v1/v2 API used for monitor writes has a monthly call quota by plan; see the `hetrixtools_account_limits` data source.

## Schema

### Optional

- `api_token` (String) HetrixTools API token. Can also be set with the HETRIXTOOLS_API_TOKEN environment variable. (sensitive)
- `base_url` (String) API root, default https://api.hetrixtools.com. Can also be set with HETRIXTOOLS_BASE_URL.
