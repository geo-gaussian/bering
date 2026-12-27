locals {
  columns = {
    "email"      = "text"
    "created_at" = "timestamp"
  }
}

dynamic_column "attribute" {
  for_each = local.columns
  name     = each.key
  type     = each.value
}
