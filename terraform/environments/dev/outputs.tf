output "alb_dns_name" {
  value = module.alb.alb_dns_name
}

output "api_ecr_repository_url" {
  value = module.ecr.repository_url
}

output "dynamodb_urls_table" {
  value = module.dynamodb.urls_table_name
}

output "dynamodb_click_events_table" {
  value = module.dynamodb.click_events_table_name
}

output "redis_endpoint" {
  value = module.elasticache.primary_endpoint_address
}

output "cloudfront_domain_name" {
  value = module.cloudfront.distribution_domain_name
}
