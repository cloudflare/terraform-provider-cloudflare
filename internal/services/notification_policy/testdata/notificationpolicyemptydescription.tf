resource "cloudflare_notification_policy" "%[1]s" {
  name        = "%[1]s"
  account_id  = "%[2]s"
  description = ""
  enabled     = true
  alert_type  = "universal_ssl_event_type"
  mechanisms = {
    "email" : [{ "id" : "test@example.com" }]
  }
}
