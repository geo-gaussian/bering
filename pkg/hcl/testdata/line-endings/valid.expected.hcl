# line ending fixture
schema "public" { # inline comment
  comment = "line endings"
}
table "users" {
  schema = schema.public
  column "id" { type = bigint }
  primary_key { columns = [column.id] }
}
