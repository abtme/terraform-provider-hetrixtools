resource "hetrixtools_monitor_maintenance" "db" {
  monitor_id         = hetrixtools_uptime_monitor.db.id
  enabled            = true
  with_notifications = false
}
