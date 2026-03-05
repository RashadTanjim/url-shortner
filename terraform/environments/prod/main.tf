locals {
  name_prefix    = "${var.project_name}-${var.environment}"
  log_group_name = "/ecs/${local.name_prefix}/api"
  common_tags = merge(var.tags, {
    Project     = var.project_name
    Environment = var.environment
    ManagedBy   = "terraform"
  })
}

resource "random_id" "frontend_suffix" {
  byte_length = 4
}

resource "aws_security_group" "redis" {
  name        = "${local.name_prefix}-redis-sg"
  description = "Redis security group"
  vpc_id      = module.vpc.vpc_id

  ingress {
    from_port   = 6379
    to_port     = 6379
    protocol    = "tcp"
    cidr_blocks = [var.vpc_cidr]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = local.common_tags
}

module "vpc" {
  source               = "../../modules/vpc"
  name_prefix          = local.name_prefix
  cidr_block           = var.vpc_cidr
  azs                  = var.azs
  public_subnet_cidrs  = var.public_subnet_cidrs
  private_subnet_cidrs = var.private_subnet_cidrs
  tags                 = local.common_tags
}

module "ecr" {
  source          = "../../modules/ecr"
  name_prefix     = local.name_prefix
  repository_name = "api"
  tags            = local.common_tags
}

module "dynamodb" {
  source                       = "../../modules/dynamodb"
  urls_table_name              = "${local.name_prefix}-${var.urls_table_name}"
  click_events_table_name      = "${local.name_prefix}-${var.click_events_table_name}"
  api_keys_table_name          = "${local.name_prefix}-${var.api_keys_table_name}"
  users_table_name             = "${local.name_prefix}-${var.users_table_name}"
  custom_domains_table_name    = "${local.name_prefix}-${var.custom_domains_table_name}"
  blocked_domains_table_name   = "${local.name_prefix}-${var.blocked_domains_table_name}"
  analytics_exports_table_name = "${local.name_prefix}-${var.analytics_exports_table_name}"
  workspaces_table_name        = "${local.name_prefix}-${var.workspaces_table_name}"
  workspace_members_table_name = "${local.name_prefix}-${var.workspace_members_table_name}"
  user_index_name              = "userId-index"
  lookup_index_name            = "lookupKey-index"
  date_index_name              = "shortCode-date-index"
  api_key_workspace_index_name = "workspaceId-index"
  user_provider_sub_index_name = "providerSubject-index"
  domain_workspace_index_name  = "workspaceId-index"
  export_workspace_index_name  = "workspaceId-index"
  min_capacity                 = 10
  max_capacity                 = 1000
  target_utilization_percent   = 65
  tags                         = local.common_tags
}

module "acm" {
  count = var.enable_https ? 1 : 0

  source         = "../../modules/acm"
  domain_name    = var.domain_name
  hosted_zone_id = var.hosted_zone_id
  tags           = local.common_tags
}

module "alb" {
  source            = "../../modules/alb"
  name_prefix       = local.name_prefix
  vpc_id            = module.vpc.vpc_id
  public_subnet_ids = module.vpc.public_subnet_ids
  target_port       = 8080
  certificate_arn   = var.enable_https ? module.acm[0].certificate_arn : ""
  tags              = local.common_tags
}

module "elasticache" {
  source             = "../../modules/elasticache"
  name_prefix        = local.name_prefix
  subnet_ids         = module.vpc.private_subnet_ids
  security_group_ids = [aws_security_group.redis.id]
  node_type          = var.redis_node_type
  maxmemory_policy   = var.redis_maxmemory_policy
  tags               = local.common_tags
}

module "iam" {
  source              = "../../modules/iam"
  name_prefix         = local.name_prefix
  dynamodb_table_arns = module.dynamodb.all_table_arns
  log_group_arn       = "arn:aws:logs:${var.aws_region}:*:log-group:${local.log_group_name}"
  tags                = local.common_tags
}

module "ecs" {
  source                  = "../../modules/ecs"
  name_prefix             = local.name_prefix
  vpc_id                  = module.vpc.vpc_id
  private_subnet_ids      = module.vpc.private_subnet_ids
  alb_security_group_id   = module.alb.security_group_id
  target_group_arn        = module.alb.target_group_arn
  task_execution_role_arn = module.iam.task_execution_role_arn
  task_role_arn           = module.iam.task_role_arn
  container_image         = var.api_image
  desired_count           = var.desired_count
  region                  = var.aws_region
  log_group_name          = local.log_group_name

  environment = {
    SERVER_PORT                         = "8080"
    APP_BASE_URL                        = var.enable_https ? "https://${var.domain_name}" : "http://${module.alb.alb_dns_name}"
    APP_PRIMARY_DOMAIN                  = var.enable_https ? var.domain_name : module.alb.alb_dns_name
    APP_CLOUDFRONT_DOMAIN               = module.cloudfront.distribution_domain_name
    DYNAMODB_REGION                     = var.aws_region
    DYNAMODB_URLS_TABLE                 = module.dynamodb.urls_table_name
    DYNAMODB_CLICK_EVENTS_TABLE         = module.dynamodb.click_events_table_name
    DYNAMODB_API_KEYS_TABLE             = module.dynamodb.api_keys_table_name
    DYNAMODB_USERS_TABLE                = module.dynamodb.users_table_name
    DYNAMODB_CUSTOM_DOMAINS_TABLE       = module.dynamodb.custom_domains_table_name
    DYNAMODB_BLOCKED_DOMAINS_TABLE      = module.dynamodb.blocked_domains_table_name
    DYNAMODB_ANALYTICS_EXPORTS_TABLE    = module.dynamodb.analytics_exports_table_name
    DYNAMODB_WORKSPACES_TABLE           = module.dynamodb.workspaces_table_name
    DYNAMODB_WORKSPACE_MEMBERS_TABLE    = module.dynamodb.workspace_members_table_name
    DYNAMODB_USER_INDEX_NAME            = "userId-index"
    DYNAMODB_URL_LOOKUP_INDEX_NAME      = "lookupKey-index"
    DYNAMODB_DATE_INDEX_NAME            = "shortCode-date-index"
    DYNAMODB_API_KEY_WORKSPACE_INDEX    = "workspaceId-index"
    DYNAMODB_USER_PROVIDER_SUB_INDEX    = "providerSubject-index"
    DYNAMODB_DOMAIN_WORKSPACE_INDEX     = "workspaceId-index"
    DYNAMODB_EXPORT_WORKSPACE_INDEX     = "workspaceId-index"
    REDIS_ADDR                          = "${module.elasticache.primary_endpoint_address}:${module.elasticache.port}"
    AUTH_ALLOW_LEGACY_API_KEYS          = tostring(var.auth_allow_legacy_api_keys)
    AUTH_API_KEYS                       = var.auth_api_keys
    AUTH_API_KEY_PEPPER                 = var.auth_api_key_pepper
    AUTH_GOOGLE_CLIENT_IDS              = var.auth_google_client_ids
    AUTH_GOOGLE_ALLOWED_HD              = var.auth_google_allowed_hd
    AUTH_SESSION_TTL                    = var.auth_session_ttl
    AUTH_DEFAULT_ORG_ID                 = var.auth_default_org_id
    AUTH_DEFAULT_WORKSPACE_ID           = var.auth_default_workspace_id
    AUTH_DEFAULT_ROLE                   = var.auth_default_role
    AUTH_DEFAULT_SCOPES                 = var.auth_default_scopes
    RATE_LIMIT_REQUESTS                 = tostring(var.rate_limit_requests)
    RATE_LIMIT_WINDOW                   = var.rate_limit_window
    SECURITY_MAX_RISK_SCORE             = tostring(var.max_risk_score)
    ASYNC_INGESTION_PROVIDER            = var.async_ingestion_provider
    ASYNC_INGESTION_SQS_QUEUE_URL       = var.async_ingestion_sqs_queue_url
    ASYNC_INGESTION_KINESIS_STREAM_NAME = var.async_ingestion_kinesis_stream_name
    TRACING_ENABLED                     = tostring(var.tracing_enabled)
    TRACING_EXPORTER                    = var.tracing_exporter
    TRACING_OTLP_ENDPOINT               = var.tracing_otlp_endpoint
    TRACING_SAMPLE_RATIO                = tostring(var.tracing_sample_ratio)
    EXPORT_S3_BUCKET                    = module.s3.bucket_id
    EXPORT_BI_WEBHOOK_URL               = var.export_webhook_url
  }

  tags = local.common_tags
}

module "s3" {
  source      = "../../modules/s3"
  bucket_name = "${local.name_prefix}-frontend-${random_id.frontend_suffix.hex}"
  tags        = local.common_tags
}

module "cloudfront" {
  source              = "../../modules/cloudfront"
  name_prefix         = local.name_prefix
  bucket_id           = module.s3.bucket_id
  bucket_arn          = module.s3.bucket_arn
  bucket_domain_name  = module.s3.bucket_domain_name
  acm_certificate_arn = var.enable_https ? module.acm[0].certificate_arn : ""
  aliases             = var.frontend_aliases
  tags                = local.common_tags
}

module "monitoring" {
  source                  = "../../modules/monitoring"
  name_prefix             = local.name_prefix
  log_group_name          = local.log_group_name
  ecs_cluster_name        = module.ecs.cluster_name
  ecs_service_name        = module.ecs.service_name
  alb_arn_suffix          = module.alb.alb_arn_suffix
  target_group_arn_suffix = module.alb.target_group_arn_suffix
  alarms_enabled          = true
  retention_in_days       = 90
  tags                    = local.common_tags
}
