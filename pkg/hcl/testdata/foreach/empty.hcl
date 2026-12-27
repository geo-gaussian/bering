dynamic_column "attribute" {
  for_each = []
  name     = each.key
}
