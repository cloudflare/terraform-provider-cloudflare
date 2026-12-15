resource "cloudflare_load_balancer_pool" "example_load_balancer_pool" {
  account_id = "023e105f4ecef8ad9ca31a8372d0c353"
  name = "primary-dc-1"
  origins = [{
    address = "0.0.0.0"
    enabled = true
    flatten_cname = true
    header = {
      host = ["example.com"]
    }
    name = "app-server-1"
    port = 0
    virtual_network_id = "a5624d4e-044a-4ff0-b3e1-e2465353d4b4"
    weight = 0.6
  }]
  check_regions = ["WEU", "ENAM"]
  description = "Primary data center - Provider XYZ"
  enabled = false
  health_sources = ["regional", "global"]
  latitude = 0
  load_shedding = {
    default_percent = 0
    default_policy = "random"
    mode = "dynamic"
    scaling_factor = 1
    session_percent = 0
    session_policy = "hash"
    target_load = 0
  }
  longitude = 0
  minimum_origins = 0
  monitor = "monitor"
  monitor_group = "monitor_group"
  networks = ["cloudflare", "jdcloud"]
  notification_email = "someone@example.com,sometwo@example.com"
  notification_filter = {
    origin = {
      disable = true
      healthy = true
    }
    pool = {
      disable = true
      healthy = false
    }
  }
  origin_steering = {
    policy = "random"
  }
}
