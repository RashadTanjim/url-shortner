variable "name_prefix" {
  type = string
}

variable "dynamodb_table_arns" {
  type = list(string)
}

variable "log_group_arn" {
  type = string
}

variable "tags" {
  type    = map(string)
  default = {}
}
