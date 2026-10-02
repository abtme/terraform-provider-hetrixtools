# HetrixTools API notes

Everything here was verified against a live account unless marked otherwise. The OpenAPI spec for v3 is at
`https://docs.hetrixtools.com/api/v3/api.yaml`; the legacy endpoints are documented only as separate doc pages.

## API generations
- **v3** (`https://api.hetrixtools.com/v3/...`, `Authorization: Bearer <token>`): reads, private notes, maintenance,
  scheduled maintenance, server agent attach/detach and warning policies, status-page monitor membership. No
  create/edit/delete for uptime monitors, blacklist monitors or contact lists. No GET by id: list with `?id=`.
- **v2 legacy** (`https://api.hetrixtools.com/v2/<token>/...`, token in the path): uptime monitor add/edit/delete,
  blacklist add/edit/delete, bulk-report announcements, blacklist checks. Limits: 120 requests/minute and a monthly
  quota by plan. Errors arrive as HTTP 200 with `{"status":"ERROR","error_message":...}`.

## Uptime monitors (legacy)
- `POST /uptime/add/` **ignores `MID` and always creates a new monitor** (`"action":"added"`). Editing is
  `POST /uptime/edit/` with `MID` (`"action":"updated"`, id preserved). The add-endpoint docs say MID is for editing;
  that is wrong in practice. Edit accepts partial payloads: only the fields sent change.
- Types: `1` website, `2` ping/service, `3` SMTP, `9` server-agent heartbeat. **A service (TCP port) monitor is
  type 2 with a `Port`; ping is type 2 with an empty `Port`.**
- Create requires `Frequency`. At least 3 locations. `FailedLocations` empty means automatic.
- Delete of a missing id returns `monitor id does not exist`.

## Blacklist monitors (legacy, form-encoded)
- `POST /blacklist/add/` `target,label,contact`; `/blacklist/edit/` (empty label clears it, empty contact keeps the
  current list); `/blacklist/delete/` `target`. Monitors are keyed by target. A range or CIDR block expands into many
  monitors, so the resource accepts a single IP or domain only.

## Read-after-write lag
v3 list responses lag legacy writes by about 5 to 15 seconds (not keyed on the query string: a nonce parameter does
not help) and monitor *status* after a maintenance change by up to about 75 seconds. Direct GETs (private notes,
server agent, warning policies, scheduled maintenance list) were consistent immediately. Never trust an immediate read.

## Smaller facts
- `GET /v3/schedule-maintenance` returns times as `YYYY-MM-DD HH:MM:SS`; the create call takes `YYYY-MM-DD HH:MM`.
- `POST /v3/schedule-maintenance` does not return the new id; it is found by listing and diffing.
- Scheduled maintenance cannot be edited, only removed and re-added.
- Contact-list objects contain webhook URLs and keys. The provider exposes only id, name and default flag.
- Status pages cannot be created via the API, so the status-page resources are untested live.
