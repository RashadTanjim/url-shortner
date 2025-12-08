variable "urls_table_name" {
  type = string
}

variable "click_events_table_name" {
  type = string
}

variable "user_index_name" {
  type    = string
  default = "userId-index"
}

variable "date_index_name" {
  type    = string
  default = "shortCode-date-index"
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

variable "tags" {
  type    = map(string)
  default = {}
}
