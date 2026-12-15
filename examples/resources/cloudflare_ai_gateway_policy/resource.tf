resource "cloudflare_ai_gateway_policy" "example_ai_gateway_policy" {
  account_id = "3ebbcb006d4d46d7bb6a8c7f14676cb0"
  gateway_id = "my-gateway"
  action = {
    type = "no-limit"
  }
  actor = "actor"
  condition = "condition"
  name = "name"
  resource = {
    models = ["string"]
    providers = ["string"]
  }
  enabled = true
}
