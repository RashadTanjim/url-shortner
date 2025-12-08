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
  source                  = "../../modules/dynamodb"
  urls_table_name         = "${local.name_prefix}-${var.urls_table_name}"
  click_events_table_name = "${local.name_prefix}-${var.click_events_table_name}"
  user_index_name         = "userId-index"
  date_index_name         = "shortCode-date-index"
  min_capacity            = 10
  max_capacity            = 1000
  tags                    = local.common_tags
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
  tags               = local.common_tags
}

module "iam" {
  source              = "../../modules/iam"
  name_prefix         = local.name_prefix
  dynamodb_table_arns = [module.dynamodb.urls_table_arn, module.dynamodb.click_events_table_arn]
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
    SERVER_PORT                 = "8080"
    APP_BASE_URL                = var.enable_https ? "https://${var.domain_name}" : "http://${module.alb.alb_dns_name}"
    DYNAMODB_REGION             = var.aws_region
    DYNAMODB_URLS_TABLE         = module.dynamodb.urls_table_name
    DYNAMODB_CLICK_EVENTS_TABLE = module.dynamodb.click_events_table_name
    REDIS_ADDR                  = "${module.elasticache.primary_endpoint_address}:${module.elasticache.port}"
    AUTH_API_KEYS               = var.auth_api_keys
    RATE_LIMIT_REQUESTS         = tostring(var.rate_limit_requests)
    RATE_LIMIT_WINDOW           = var.rate_limit_window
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
