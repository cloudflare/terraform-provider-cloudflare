resource "cloudflare_zero_trust_gateway_profile" "example_zero_trust_gateway_profile" {
  account_id = "699d98642c564d2e855e9661899b7252"
  expression = "http.request.host == \"example.com\""
  name = "Corporate HTTP profile"
  description = "Matches corporate HTTP traffic."
}
