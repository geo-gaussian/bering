dynamic_column "attribute" {
  for_each = ["same", "same"]
  name     = each.value
  type     = "text"
}
