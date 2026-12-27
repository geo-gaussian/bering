variable "env" {
  default = "dev"
}

locals {
  label = "app_${var.env}"
}

schema "public" {
  comment = "public schema"
}

schema "app" {}

enum "work_status" {
  schema  = schema.public
  values  = ["pending", "in_progress", "done"]
  comment = "Task status"
}

extension "postgis" {
  schema  = schema.public
  version = "3.5.0"
  comment = "Spatial"
}

sequence "users_id_seq" {
  schema    = schema.public
  data_type = "bigint"
  start     = 1
  increment = 1
  min_value = 1
  max_value = 1000
  cache     = 10
  cycle     = false
  comment   = "sequence"

  owned_by {
    table  = table.public.users
    column = column.id
  }
}

table "users" {
  schema  = schema.public
  comment = "users"

  column "id" {
    type    = bigint
    null    = false
    comment = "id"
  }

  column "manager_id" {
    type = bigint
  }

  column "email" {
    type = varchar(255)
    null = false
  }

  column "location" {
    type = "geometry(PointZ, 4326)[]"
  }

  column "state" {
    type   = integer
    serial = "normal"
  }

  column "generated_id" {
    type = bigint
    identity {
      kind      = "always"
      start     = 1
      increment = 1
    }
  }

  primary_key "users_primary" {
    columns = [column.id]
  }

  unique "users_email_unique" {
    columns = [column.email]
  }

  foreign_key "users_manager_fk" {
    columns     = [column.manager_id]
    ref_table   = table.users
    ref_columns = [column.id]
    on_delete   = "cascade"
    on_update   = "no_action"
    match       = "simple"
  }

  check "email_present" {
    expression = "length(email) > 0"
  }

  index "users_email_idx" {
    unique  = true
    method  = "btree"
    entries = [
      { column = column.email, order = "asc", nulls = "last" },
      { expression = "lower(email)", opclass = "text_ops" },
    ]
    include   = [column.id]
    predicate = "email is not null"
    comment   = "email index"
  }
}

table "accounts" {
  schema = schema.app

  column "id" {
    type = bigint
    null = false
  }

  primary_key {
    columns = [column.id]
  }
}

table "parenthesized" {
  schema = (schema.public)

  column "id" {
    type = bigint
  }

  primary_key {
    columns = ([column.id])
  }
}
