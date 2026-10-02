# Attach a server agent id to a non-heartbeat monitor.
resource "hetrixtools_server_agent" "host" {
  monitor_id = hetrixtools_uptime_monitor.db.id
}
