data "hetrixtools_contact_lists" "default" {
  name = "Default Contact"
}

# TCP port check (a "service" monitor).
resource "hetrixtools_uptime_monitor" "db" {
  type            = "service"
  name            = "db"
  target          = "db.example.com"
  port            = 5432
  locations       = ["amsterdam", "london", "frankfurt"]
  contact_list_id = data.hetrixtools_contact_lists.default.lists[0].id
}

resource "hetrixtools_uptime_monitor" "site" {
  type                = "website"
  name                = "site"
  target              = "https://example.com"
  locations           = ["amsterdam", "london", "frankfurt"]
  keyword             = "Example Domain"
  accepted_http_codes = [200, 301]
}

# Server-agent heartbeat; pass server_agent_id to the agent installer.
resource "hetrixtools_uptime_monitor" "host" {
  type    = "heartbeat"
  name    = "host"
  timeout = 300
  grace   = 60
}
