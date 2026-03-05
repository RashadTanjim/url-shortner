variable "project_name" {
  type    = string
  default = "url-shortener"
}

variable "environment" {
  type    = string
  default = "prod"
}

variable "aws_region" {
  type    = string
  default = "us-east-1"
}

variable "vpc_cidr" {
  type    = string
  default = "10.20.0.0/16"
}

variable "azs" {
  type    = list(string)
  default = ["us-east-1a", "us-east-1b"]
}

variable "public_subnet_cidrs" {
  type    = list(string)
  default = ["10.20.1.0/24", "10.20.2.0/24"]
}

variable "private_subnet_cidrs" {
  type    = list(string)
  default = ["10.20.11.0/24", "10.20.12.0/24"]
}

variable "api_image" {
  type = string
}

variable "frontend_aliases" {
  type    = list(string)
  default = []
}

variable "enable_https" {
  type    = bool
  default = true
}

variable "domain_name" {
  type = string
}

variable "hosted_zone_id" {
  type = string
}

variable "desired_count" {
  type    = number
  default = 3
}

variable "redis_node_type" {
  type    = string
  default = "cache.t4g.small"
}

variable "urls_table_name" {
  type    = string
  default = "urls"
}

variable "click_events_table_name" {
  type    = string
  default = "click_events"
}

variable "api_keys_table_name" {
  type    = string
  default = "api_keys"
}

variable "users_table_name" {
  type    = string
  default = "users"
}

variable "custom_domains_table_name" {
  type    = string
  default = "custom_domains"
}

variable "blocked_domains_table_name" {
  type    = string
  default = "blocked_domains"
}

variable "analytics_exports_table_name" {
  type    = string
  default = "analytics_exports"
}

variable "workspaces_table_name" {
  type    = string
  default = "workspaces"
}

variable "workspace_members_table_name" {
  type    = string
  default = "workspace_members"
}

variable "auth_api_keys" {
  type = string
}

variable "auth_allow_legacy_api_keys" {
  type    = bool
  default = false
}

variable "auth_api_key_pepper" {
  type    = string
  default = ""
}

variable "auth_google_client_ids" {
  type    = string
  default = ""
}

variable "auth_google_allowed_hd" {
  type    = string
  default = ""
}

variable "auth_session_ttl" {
  type    = string
  default = "12h"
}

variable "auth_default_org_id" {
  type    = string
  default = "org-default"
}

variable "auth_default_workspace_id" {
  type    = string
  default = "workspace-default"
}

variable "auth_default_role" {
  type    = string
  default = "developer"
}

variable "auth_default_scopes" {
  type    = string
  default = ""
}

variable "rate_limit_requests" {
  type    = number
  default = 1000
}

variable "rate_limit_window" {
  type    = string
  default = "1m"
}

variable "max_risk_score" {
  type    = number
  default = 70
}

variable "async_ingestion_provider" {
  type    = string
  default = "memory"
}

variable "async_ingestion_sqs_queue_url" {
  type    = string
  default = ""
}

variable "async_ingestion_kinesis_stream_name" {
  type    = string
  default = ""
}

variable "tracing_enabled" {
  type    = bool
  default = true
}

variable "tracing_exporter" {
  type    = string
  default = "stdout"
}

variable "tracing_otlp_endpoint" {
  type    = string
  default = ""
}

variable "tracing_sample_ratio" {
  type    = number
  default = 1.0
}

variable "redis_maxmemory_policy" {
  type    = string
  default = "allkeys-lru"
}

variable "export_webhook_url" {
  type    = string
  default = ""
}

variable "tags" {
  type    = map(string)
  default = {}
}
