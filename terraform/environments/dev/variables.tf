variable "project_name" {
  type    = string
  default = "url-shortener"
}

variable "environment" {
  type    = string
  default = "dev"
}

variable "aws_region" {
  type    = string
  default = "us-east-1"
}

variable "vpc_cidr" {
  type    = string
  default = "10.10.0.0/16"
}

variable "azs" {
  type    = list(string)
  default = ["us-east-1a", "us-east-1b"]
}

variable "public_subnet_cidrs" {
  type    = list(string)
  default = ["10.10.1.0/24", "10.10.2.0/24"]
}

variable "private_subnet_cidrs" {
  type    = list(string)
  default = ["10.10.11.0/24", "10.10.12.0/24"]
}

variable "api_image" {
  type    = string
  default = "public.ecr.aws/docker/library/nginx:latest"
}

variable "frontend_aliases" {
  type    = list(string)
  default = []
}

variable "enable_https" {
  type    = bool
  default = false
}

variable "domain_name" {
  type    = string
  default = ""
}

variable "hosted_zone_id" {
  type    = string
  default = ""
}

variable "desired_count" {
  type    = number
  default = 1
}

variable "redis_node_type" {
  type    = string
  default = "cache.t4g.micro"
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
  type    = string
  default = "demo-key:demo-user"
}

variable "rate_limit_requests" {
  type    = number
  default = 120
}

variable "rate_limit_window" {
  type    = string
  default = "1m"
}

variable "tags" {
  type    = map(string)
  default = {}
}
