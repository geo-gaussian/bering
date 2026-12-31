schema "public" {
  comment = "Public schema"
}

table "users" {
  schema  = schema.public
  comment = "Application users"

  column "id" {
    type    = bigint
    null    = false
    comment = "Primary key"
  }

  column "email" {
    type = "character varying(255)"
  }

  primary_key "users_pkey" {
    columns = [column.id]
  }
}
