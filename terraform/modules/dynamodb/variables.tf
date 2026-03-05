variable "urls_table_name" {
  type = string
}

variable "click_events_table_name" {
  type = string
}

variable "api_keys_table_name" {
  type = string
}

variable "users_table_name" {
  type = string
}

variable "custom_domains_table_name" {
  type = string
}

variable "blocked_domains_table_name" {
  type = string
}

variable "analytics_exports_table_name" {
  type = string
}

variable "workspaces_table_name" {
  type = string
}

variable "workspace_members_table_name" {
  type = string
}

variable "user_index_name" {
  type    = string
  default = "userId-index"
}

variable "lookup_index_name" {
  type    = string
  default = "lookupKey-index"
}

variable "date_index_name" {
  type    = string
  default = "shortCode-date-index"
}

variable "api_key_workspace_index_name" {
  type    = string
  default = "workspaceId-index"
}

variable "user_provider_sub_index_name" {
  type    = string
  default = "providerSubject-index"
}

variable "domain_workspace_index_name" {
  type    = string
  default = "workspaceId-index"
}

variable "export_workspace_index_name" {
  type    = string
  default = "workspaceId-index"
}

variable "min_capacity" {
  type    = number
  default = 5
}

variable "max_capacity" {
  type    = number
  default = 200
}

variable "read_capacity" {
  type    = number
  default = 5
}

variable "write_capacity" {
  type    = number
  default = 5
}

variable "target_utilization_percent" {
  type    = number
  default = 70
}

variable "tags" {
  type    = map(string)
  default = {}
}
