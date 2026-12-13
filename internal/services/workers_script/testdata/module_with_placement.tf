resource "cloudflare_workers_script" "%[1]s" {
  account_id         = "%[2]s"
  script_name        = "%[1]s"
  content            = "%[3]s"
  main_module        = "worker.mjs"
  compatibility_date = "%[4]s"
  placement          = %[5]s
}
