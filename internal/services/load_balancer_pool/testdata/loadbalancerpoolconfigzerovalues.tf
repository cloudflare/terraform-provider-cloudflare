
resource "cloudflare_load_balancer_pool" "%[1]s" {
  account_id = "%[2]s"
  name       = "my-tf-pool-zero-%[1]s"

  # The API omits port and the load shedding percents when they are 0
  # (GitHub #7401, #7329).
  origins = [
    {
      name    = "example-1"
      address = "192.0.2.1"
      port    = 0
    },
    {
      name    = "example-2"
      address = "192.0.2.2"
    },
  ]

  load_shedding = {
    default_percent = 0
    default_policy  = "random"
    session_percent = 0
    session_policy  = "hash"
  }
}
