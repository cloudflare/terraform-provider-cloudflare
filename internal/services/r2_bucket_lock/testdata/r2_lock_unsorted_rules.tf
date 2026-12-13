resource "cloudflare_r2_bucket" "%[1]s" {
  account_id = "%[2]s"
  name       = "%[1]s"
}

resource "cloudflare_r2_bucket_lock" "%[1]s" {
  account_id  = "%[2]s"
  bucket_name = cloudflare_r2_bucket.%[1]s.name

  rules = [{
    id      = "lock-snapshots"
    enabled = true
    prefix  = "snapshots/"
    condition = {
      type            = "Age"
      max_age_seconds = 86400
    }
  }, {
    id      = "lock-data"
    enabled = true
    prefix  = "data/"
    condition = {
      type            = "Age"
      max_age_seconds = 86400
    }
  }]
}
