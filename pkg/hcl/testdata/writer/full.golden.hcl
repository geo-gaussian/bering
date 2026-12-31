schema "app" {
}

schema "public" {
  comment = "Public \"schema\""
}

enum "role" {
  schema = schema.app
  values = ["admin", "user"]
}

enum "mood" {
  schema  = schema.public
  values  = ["sad", "happy"]
  comment = "Mood"
}

enum "work_status" {
  schema = schema.public
  values = ["pending", "done"]
}

extension "hstore" {
  schema = schema.public
}

extension "postgis" {
  schema  = schema.public
  version = "3.5.0"
  comment = "Spatial \"types\""
}

sequence "minimal_seq" {
  schema = schema.app
}

sequence "cross_seq" {
  schema    = schema.public
  data_type = "integer"

  owned_by {
    table  = table.app.accounts
    column = column.id
  }
}

sequence "users_id_seq" {
  schema    = schema.public
  data_type = "bigint"
  start     = 1
  increment = 1
  min_value = 1
  max_value = 1000
  cache     = 10
  cycle     = true
  comment   = "User ids"

  owned_by {
    table  = table.users
    column = column.id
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

table "audit" {
  schema = schema.public

  column "id" {
    type = bigint
    null = false
  }

  primary_key {
    columns = [column.id]
  }
}

table "users" {
  schema  = schema.public
  comment = "Application users"

  column "id" {
    type    = bigint
    null    = false
    comment = "Primary \"identity\""

    identity {
      kind      = "always"
      start     = 1
      increment = 1
    }
  }

  column "legacy_id" {
    type   = integer
    serial = "normal"
  }

  column "email" {
    type    = varchar(255)
    null    = false
    default = "lower(email)"
    comment = "Email address"
  }

  column "label" {
    type = "character varying(42)"
  }

  column "created_at" {
    type = "timestamp(3) with time zone"
  }

  column "tags" {
    type = "integer[][]"
  }

  column "location" {
    type = "public.geometry(PointZ, 4326)[]"
  }

  column "quoted_type" {
    type = "\"GisSchema\".\"MyType\"(One, Two)[][]"
  }

  column "simple" {
    type = text
  }

  column "status" {
    type = varchar(32)
  }

  column "identity_min" {
    type = integer
    null = false

    identity {
      kind = "by_default"
    }
  }

  primary_key "users_primary" {
    columns = [column.id]
  }

  unique "email_unique" {
    columns = [column.email]
  }

  unique "z_extra_unique" {
    columns = [column.legacy_id, column.id]
  }

  foreign_key "account_fk" {
    columns     = [column.legacy_id]
    ref_table   = table.app.accounts
    ref_columns = [column.id]
    on_delete   = "cascade"
    on_update   = "set_null"
    match       = "full"
  }

  foreign_key "manager_fk" {
    columns     = [column.legacy_id]
    ref_table   = table.users
    ref_columns = [column.id]
  }

  check "email_present" {
    expression = "length(email) > 0"
  }

  check "id_positive" {
    expression = "id > 0"
  }

  index "users_email_idx" {
    unique = true
    method = "btree"
    entries = [
      {
        column  = column.email
        opclass = "text_ops"
        order   = "desc"
        nulls   = "last"
      },
      {
        expression = "lower(email)"
        order      = "asc"
      }
    ]
    include   = [column.id, column.email]
    predicate = "email is not null"
    comment   = "Email \"lookup\""
  }

  index "users_label_gin" {
    method = "gin"
    entries = [
      {
        expression = "lower(label)"
      }
    ]
  }

  index "users_legacy_idx" {
    entries = [
      {
        column = column.legacy_id
      }
    ]
  }
}
