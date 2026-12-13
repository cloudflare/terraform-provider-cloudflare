resource "cloudflare_workers_script" "%[1]s" {
  account_id = "%[2]s"
  script_name = "%[1]s"
  content = <<-EOT
    import {DurableObject} from "cloudflare:workers"
    export class MyDurableObject extends DurableObject {}
    export class MySecondDurableObject extends DurableObject {}
    export default { fetch() {return new Response("updated")} }
  EOT
  main_module = "worker.js"
  migrations = {
    old_tag = "v1"
    new_tag = "v2"
    new_sqlite_classes = ["MySecondDurableObject"]
  }
  bindings = [
    {
      name = "MY_DO"
      type = "durable_object_namespace"
      class_name = "MyDurableObject"
    },
    {
      name = "MY_SECOND_DO"
      type = "durable_object_namespace"
      class_name = "MySecondDurableObject"
    }
  ]
}
