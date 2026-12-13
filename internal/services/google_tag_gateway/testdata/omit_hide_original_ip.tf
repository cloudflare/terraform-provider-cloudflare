resource "cloudflare_google_tag_gateway" "%[2]s" {
  zone_id        = "%[1]s"
  enabled        = true
  endpoint       = "/gtm"
  measurement_id = "GTM-XXXXXXX"
  set_up_tag     = true
}
