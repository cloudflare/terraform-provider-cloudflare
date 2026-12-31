resource "cloudflare_zone_crawler_hints" "%[1]s" {
  zone_id = "%[2]s"
  enabled = %[3]s
}

data "cloudflare_zone_crawler_hints" "%[1]s" {
  zone_id = cloudflare_zone_crawler_hints.%[1]s.zone_id

  depends_on = [cloudflare_zone_crawler_hints.%[1]s]
}
