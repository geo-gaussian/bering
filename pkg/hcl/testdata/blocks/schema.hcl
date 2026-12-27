variable "env" {
  default = "dev"
}

locals {
  schema_name = "app_${var.env}"
}

schema "public" {}

schema "app" {}
