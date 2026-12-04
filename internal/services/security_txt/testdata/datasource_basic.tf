resource "cloudflare_security_txt" "%[1]s" {
  zone_id = "%[2]s"
  enabled = true
  expires = "2027-12-31T00:00:00Z"
  contact = ["mailto:security@cloudflare.invalid"]
}

data "cloudflare_security_txt" "%[1]s" {
  zone_id   = "%[2]s"
  depends_on = [cloudflare_security_txt.%[1]s]
}
