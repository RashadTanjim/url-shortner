project_name = "url-shortener"
environment  = "dev"
aws_region   = "us-east-1"

enable_https     = false
domain_name      = ""
hosted_zone_id   = ""
frontend_aliases = []

desired_count = 1

rate_limit_requests = 120
rate_limit_window   = "1m"

auth_api_keys = "dev-key:dev-user"
