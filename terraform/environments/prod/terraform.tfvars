project_name = "url-shortener"
environment  = "prod"
aws_region   = "us-east-1"

api_image        = "123456789012.dkr.ecr.us-east-1.amazonaws.com/url-shortener-prod-api:latest"
enable_https     = true
domain_name      = "short.example.com"
hosted_zone_id   = "Z1234567890EXAMPLE"
frontend_aliases = ["app.short.example.com"]

desired_count = 3

rate_limit_requests = 1000
rate_limit_window   = "1m"

auth_api_keys = "replace-with-production-keys"
