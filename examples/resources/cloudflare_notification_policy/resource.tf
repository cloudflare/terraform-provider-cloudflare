resource "cloudflare_notification_policy" "example_notification_policy" {
  account_id = "023e105f4ecef8ad9ca31a8372d0c353"
  alert_type = "universal_ssl_event_type"
  enabled = true
  mechanisms = {
    email = [{
      id = "id"
    }]
    pagerduty = [{
      id = "f174e90afafe4643bbbc4a0ed4fc8415"
    }]
    webhooks = [{
      id = "f174e90afafe4643bbbc4a0ed4fc8415"
    }]
  }
  name = "SSL Notification Event Policy"
  alert_interval = "30m"
  description = "Something describing the policy."
  filters = {
    actions = ["string"]
    affected_asns = ["string"]
    affected_components = ["string"]
    affected_locations = ["string"]
    airport_code = ["string"]
    alert_trigger_preferences = ["string"]
    alert_trigger_preferences_long_window = ["4h"]
    alert_trigger_preferences_minimum_threshold = ["string"]
    alert_trigger_preferences_operator = [">"]
    alert_trigger_preferences_short_window = ["5m"]
    alert_trigger_preferences_value = ["string"]
    check_id = ["699d9864-2c56-4d2e-855e-9661899b7252"]
    enabled = ["string"]
    environment = ["string"]
    event = ["string"]
    event_source = ["string"]
    event_type = ["string"]
    execution_interval = ["5m"]
    group_by = ["string"]
    health_check_id = ["string"]
    incident_impact = ["INCIDENT_IMPACT_NONE"]
    input_id = ["string"]
    insight_class = ["string"]
    limit = ["string"]
    logo_tag = ["string"]
    megabits_per_second = ["string"]
    new_health = ["string"]
    new_status = ["string"]
    packets_per_second = ["string"]
    pool_id = ["string"]
    pop_names = ["string"]
    product = ["string"]
    project_id = ["string"]
    protocol = ["string"]
    query_id = ["string"]
    query_tag = ["string"]
    requests_per_second = ["string"]
    selectors = ["string"]
    services = ["string"]
    slo = ["99.9"]
    source = ["sql_api"]
    status = ["string"]
    target_hostname = ["string"]
    target_ip = ["string"]
    target_zone_name = ["string"]
    token_id = ["x"]
    total_spend_dollars = ["100"]
    traffic_exclusions = ["security_events"]
    tunnel_id = ["string"]
    tunnel_name = ["string"]
    type = ["string"]
    where = ["string"]
    zones = ["string"]
  }
}
