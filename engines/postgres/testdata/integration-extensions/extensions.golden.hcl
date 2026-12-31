schema "bering_ext" {
  comment = "Extension schema"
}

schema "public" {
  comment = "Public schema"
}

extension "hstore" {
  schema  = schema.public
  version = "1.8"
  comment = "Key-value store"
}

sequence "ext_seq" {
  schema    = schema.bering_ext
  data_type = "smallint"
  start     = 7
  increment = 3
  min_value = 4
  max_value = 100
  cache     = 2
  comment   = "Extension schema sequence"
}

sequence "explicit_seq" {
  schema    = schema.public
  data_type = "integer"
  start     = 15
  increment = 5
  min_value = 10
  max_value = 1000
  cache     = 3
  cycle     = true
  comment   = "Explicit cyclic sequence"
}

sequence "owned_seq" {
  schema    = schema.public
  data_type = "bigint"
  start     = 50
  increment = 10
  min_value = 5
  max_value = 5000
  cache     = 4

  owned_by {
    table  = table.widgets
    column = column.owner_id
  }
}

table "widgets" {
  schema = schema.public

  column "id" {
    type = bigint
    null = false

    identity {
      kind = "always"
    }
  }

  column "old_id" {
    type   = integer
    null   = false
    serial = "normal"
  }

  column "owner_id" {
    type = bigint
    null = false
  }

  column "attributes" {
    type = hstore
  }

  primary_key "widgets_pkey" {
    columns = [column.id]
  }
}
