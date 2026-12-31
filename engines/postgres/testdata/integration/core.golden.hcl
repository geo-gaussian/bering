schema "bering_app" {
  comment = "Application schema"
}

schema "public" {
  comment = "Public schema"
}

enum "work_status" {
  schema  = schema.public
  values  = ["pending", "in_progress", "done"]
  comment = "Task status"
}

table "accounts" {
  schema  = schema.bering_app
  comment = "Accounts"

  column "id" {
    type    = bigint
    null    = false
    comment = "Account identifier"

    identity {
      kind      = "by_default"
      start     = 100
      increment = 5
    }
  }

  column "name" {
    type = "character varying(80)"
    null = false
  }

  column "created_at" {
    type    = "timestamp(3) with time zone"
    null    = false
    default = "now()"
  }

  primary_key "accounts_pkey" {
    columns = [column.id]
  }
}

table "users" {
  schema  = schema.public
  comment = "Application users"

  column "id" {
    type    = bigint
    null    = false
    comment = "Primary identifier"

    identity {
      kind = "always"
    }
  }

  column "account_id" {
    type = bigint
    null = false
  }

  column "legacy_id" {
    type    = integer
    null    = false
    serial  = "normal"
    comment = "Legacy serial identifier"
  }

  column "email" {
    type    = "character varying(255)"
    null    = false
    comment = "Email address"
  }

  column "status" {
    type    = work_status
    null    = false
    default = "'pending'::work_status"
  }

  column "score" {
    type    = numeric(10, 2)
    default = "42"
  }

  column "display_name" {
    type = text
  }

  column "login_count" {
    type    = integer
    default = "0"
  }

  column "created_at" {
    type = "timestamp(3) with time zone"
  }

  column "tags" {
    type = "text[]"
  }

  primary_key "users_pkey" {
    columns = [column.id]
  }

  unique "users_email_unique" {
    columns = [column.email]
  }

  foreign_key "users_account_fk" {
    columns     = [column.account_id]
    ref_table   = table.bering_app.accounts
    ref_columns = [column.id]
    on_delete   = "cascade"
    on_update   = "set_null"
    match       = "full"
  }

  check "users_legacy_positive" {
    expression = "(legacy_id > 0)"
  }

  index "users_email_idx" {
    unique = true
    method = "btree"
    entries = [
      {
        expression = "lower(email::text)"
        opclass    = "text_ops"
        order      = "asc"
        nulls      = "last"
      },
      {
        column  = column.created_at
        opclass = "timestamptz_ops"
        order   = "desc"
        nulls   = "last"
      }
    ]
    include   = [column.id]
    predicate = "(email IS NOT NULL)"
    comment   = "Email lookup"
  }

  index "users_legacy_idx" {
    method = "btree"
    entries = [
      {
        column  = column.legacy_id
        opclass = "int4_ops"
        order   = "asc"
        nulls   = "last"
      }
    ]
  }
}
