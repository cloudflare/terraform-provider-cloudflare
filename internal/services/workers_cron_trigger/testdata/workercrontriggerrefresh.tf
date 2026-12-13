resource "cloudflare_workers_script" "%[1]s" {
  account_id  = "%[2]s"
  script_name = "%[1]s"
  main_module = "worker.js"
  content     = <<-EOT
    export default {
      async fetch() { return new Response("ok") },
      async scheduled() {},
    }
  EOT
}

resource "cloudflare_workers_cron_trigger" "%[1]s" {
  account_id  = "%[2]s"
  script_name = cloudflare_workers_script.%[1]s.script_name
  schedules = [
    { cron = "%[3]s" },
    { cron = "10 7 * * mon-fri" },
  ]
}
