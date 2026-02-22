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

auth_api_keys              = ""
auth_allow_legacy_api_keys = false
auth_api_key_pepper        = "dev-pepper-change-me"
redis_maxmemory_policy     = "allkeys-lru"
max_risk_score             = 70
async_ingestion_provider   = "memory"
tracing_enabled            = true
tracing_exporter           = "stdout"
