data "cloudflare_d1_databases" "example_d1_databases" {
  account_id = "023e105f4ecef8ad9ca31a8372d0c353"
  fields = ["uuid"]
  name = "name"
}
