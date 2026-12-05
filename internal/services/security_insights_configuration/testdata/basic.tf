resource "cloudflare_security_insights_configuration" "%[1]s" {
  account_id    = "%[2]s"
  scans_enabled = %[3]t
}
