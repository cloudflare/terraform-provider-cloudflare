resource "cloudflare_queue" "example_queue" {
  account_id = "023e105f4ecef8ad9ca31a8372d0c353"
  queue_name = "example-queue"
  jurisdiction = "eu"
  settings = {
    delivery_delay = 5
    delivery_paused = false
    message_retention_period = 345600
  }
}
