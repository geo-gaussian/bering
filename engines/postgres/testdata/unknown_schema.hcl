enum "status" {
  schema = schema.missing
  values = ["a"]
}

extension "postgis" {
  schema = schema.missing
}

sequence "seq" {
  schema = schema.missing
}

table "users" {
  schema = schema.missing
  column "id" {
    type = bigint
  }
}
