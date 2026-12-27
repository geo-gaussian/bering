dynamic_column "shipment" {
  for_each = ["beta", "alpha"]
  name     = each.key
  value    = each.value
}
