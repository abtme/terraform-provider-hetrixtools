resource "hetrixtools_server_agent_warning_policies" "host" {
  monitor_id = hetrixtools_server_agent.host.monitor_id
  policies_json = jsonencode({
    cpu_usage_warn = { enabled = true, threshold = 90, time_frame = 5, warn_frequency = 60 }
    ram_usage_warn = { enabled = true, threshold = 95, time_frame = 10, warn_frequency = 60 }
  })
}
