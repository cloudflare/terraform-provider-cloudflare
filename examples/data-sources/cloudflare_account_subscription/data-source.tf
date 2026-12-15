data "cloudflare_account_subscription" "example_account_subscription" {
  account_id = "account_id"
  zone_id = "zone_id"
  page = 1
  per_page = 1
}
