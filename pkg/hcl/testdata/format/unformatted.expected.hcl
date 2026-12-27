# header comment
schema "public" {    # inline comment
  comment = "public" // trailing comment
}

table "users" {
  schema = schema.public
  column "id" {
    type = bigint
    null = false
  }
  column "email" {
    type = varchar(255)
    // comment before comment attribute
    comment = "user email"
  }
  primary_key { columns = [column.id] }
}
