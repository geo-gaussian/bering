dynamic "item" {
  for_each = var.items
  name     = each.key
}

plain "static" {}
