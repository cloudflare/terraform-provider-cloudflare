resource "cloudflare_google_tag_gateway" "example_google_tag_gateway" {
  zone_id = "023e105f4ecef8ad9ca31a8372d0c353"
  enabled = true
  endpoint = "/metrics"
  measurement_id = "GTM-P2F3N47Q"
  forward_client_ip_headers = true
  hide_original_ip = true
  set_up_tag = true
}
