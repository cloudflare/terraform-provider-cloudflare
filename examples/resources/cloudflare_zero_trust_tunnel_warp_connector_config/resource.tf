resource "cloudflare_zero_trust_tunnel_warp_connector_config" "example_zero_trust_tunnel_warp_connector_config" {
  account_id = "023e105f4ecef8ad9ca31a8372d0c353"
  tunnel_id = "f70ff985-a4ef-4643-bbbc-4a0ed4fc8415"
  ha_mode = "aws"
  config = {
    fnr_id = "eni-0123456789abcdef0"
  }
  nat_mode = true
}
