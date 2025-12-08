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

variable "auth_api_keys" {
  type = string
}

variable "rate_limit_requests" {
  type    = number
  default = 1000
}

variable "rate_limit_window" {
  type    = string
  default = "1m"
}

variable "tags" {
  type    = map(string)
  default = {}
}
