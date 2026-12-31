# header comment
variable "label" {
  type    = string
  default = "public"
}
variable "enabled" {
  type    = bool
  default = true
}
locals {
  name = var.label
}
schema "public" {
  comment = local.name
}
table "users" {
  for_each = { "only" = true }
  schema   = schema.public
  column "id" {
    type = bigint
    null = false
  }
  primary_key { columns = [column.id] }
}
