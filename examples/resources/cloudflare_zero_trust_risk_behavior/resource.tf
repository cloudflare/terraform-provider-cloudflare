resource "cloudflare_zero_trust_risk_behavior" "example_zero_trust_risk_behavior" {
  account_id = "0ee7ea44703746e777422a5a11d797b9"
  behaviors = {
    foo = {
      enabled = true
      points = 50
      risk_level = "info"
    }
  }
}
