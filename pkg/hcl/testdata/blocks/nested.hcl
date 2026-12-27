parent "p" {
  for_each = ["a", "b"]
  name     = each.value
  child "c" {
    name = each.value
  }
}
