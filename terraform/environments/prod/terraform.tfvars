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

auth_api_keys                 = ""
auth_allow_legacy_api_keys    = false
auth_api_key_pepper           = "replace-with-secure-pepper"
auth_google_client_ids        = ""
auth_google_allowed_hd        = ""
auth_session_ttl              = "12h"
auth_default_org_id           = "org-default"
auth_default_workspace_id     = "workspace-default"
auth_default_role             = "developer"
auth_default_scopes           = ""
redis_maxmemory_policy        = "allkeys-lru"
max_risk_score                = 70
async_ingestion_provider      = "sqs"
async_ingestion_sqs_queue_url = "https://sqs.us-east-1.amazonaws.com/123456789012/url-shortener-clicks"
tracing_enabled               = true
tracing_exporter              = "otlp"
tracing_otlp_endpoint         = "otel-collector.monitoring.svc.cluster.local:4318"
tracing_sample_ratio          = 0.2
export_webhook_url            = "https://hooks.example.com/url-shortener/exports"
