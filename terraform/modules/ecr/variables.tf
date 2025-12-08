variable "name_prefix" {
  type = string
}

variable "repository_name" {
  type = string
}

variable "tags" {
  type    = map(string)
  default = {}
}
