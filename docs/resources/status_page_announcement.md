---
page_title: "hetrixtools_status_page_announcement Resource - hetrixtools"
subcategory: ""
description: |-
  The announcement banner on a status page / bulk report, set through the legacy API. It overwrites any existing announcement. The API cannot delete an announcement, so destroying sets the colour to none and keeps the title. The announcement is write-only through this API: drift is not detected. Not yet verified against a live status page.
---

# hetrixtools_status_page_announcement (Resource)

The announcement banner on a status page / bulk report, set through the legacy API. It overwrites any existing announcement. The API cannot delete an announcement, so destroying sets the colour to none and keeps the title. The announcement is write-only through this API: drift is not detected. Not yet verified against a live status page.

## Schema

### Required

- `color` (String) none, success, info, warning or danger.
- `status_page_id` (String) Status page (bulk report) ID.
- `title` (String) Announcement title (cannot be empty).

### Optional

- `affected_monitor_ids` (Set of String) Monitors affected by the announcement.
- `body` (String) Message; use \n for new lines.

### Read-Only

- `id` (String)
