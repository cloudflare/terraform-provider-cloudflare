resource "cloudflare_user_group" "user_group_inline_resources_granular" {
  account_id = "%[2]s"
  name       = "%[1]s"
  policies = [
    {
      access = "allow"
      permission_groups = [
        { id = "%[3]s" }
      ]
      resource_groups = jsonencode([
        {
          "scope" : {
            "key" : "com.cloudflare.edge.worker.script.123",
            "objects" : [
              {
                "key" : "*"
              }
            ]
          }
        },
        {
          "scope" : {
            "key" : "com.cloudflare.edge.worker.script.456",
            "objects" : [
              {
                "key" : "*"
              }
            ]
          }
        }
      ])
    }
  ]
}
