data "hetrixtools_uptime_report" "db" {
  monitor_id = hetrixtools_uptime_monitor.db.id
}

output "uptime_summary" {
  value = jsondecode(data.hetrixtools_uptime_report.db.json).summary
}
