resource "hetrixtools_monitor_private_notes" "db" {
  monitor_id = hetrixtools_uptime_monitor.db.id
  notes      = "Owner: platform team"
}
