resource "hetrixtools_scheduled_maintenance" "db" {
  monitor_id = hetrixtools_uptime_monitor.db.id
  start      = "2027-02-01 10:00"
  end        = "2027-02-01 11:00"
  timezone   = "Europe/London"
}
