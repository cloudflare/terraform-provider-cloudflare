resource "cloudflare_address_map" "%[1]s" {
  account_id  = "%[2]s"
  description = "%[1]s"
  enabled     = false
  ips         = ["%[3]s"]
  memberships = [{
    identifier = "%[4]s"
    kind       = "zone"
  }]
}
