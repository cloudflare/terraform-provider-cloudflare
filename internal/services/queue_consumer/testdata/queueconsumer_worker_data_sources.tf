
data "cloudflare_queue_consumer" "%[1]s" {
  account_id  = "%[2]s"
  queue_id    = cloudflare_queue_consumer.%[1]s.queue_id
  consumer_id = cloudflare_queue_consumer.%[1]s.consumer_id
}

data "cloudflare_queue_consumers" "%[1]s" {
  account_id = "%[2]s"
  queue_id   = cloudflare_queue_consumer.%[1]s.queue_id

  depends_on = [cloudflare_queue_consumer.%[1]s]
}
