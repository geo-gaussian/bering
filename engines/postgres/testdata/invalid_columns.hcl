table "missing_type" {
  schema = schema.public
  column "id" {
    identity {}
  }
}

table "bad_column_type" {
  schema = schema.public
  column "id" {
    type = "integer["
    null = "yes"
  }
}

table "bad_column_attrs" {
  schema = schema.public
  column "id" {
    type    = bigint
    default = 5
    serial  = 5
    comment = 5
    extra   = 1
  }
}

table "bad_column_nested" {
  schema = schema.public
  column "id" {
    type = bigint
    child {}
    identity {
      kind = "always"
    }
    identity {
      kind = "by_default"
    }
  }
}

table "bad_identity" {
  schema = schema.public
  column "id" {
    type = bigint
    identity {}
  }
}

table "bad_identity_attrs" {
  schema = schema.public
  column "id" {
    type = bigint
    identity {
      kind      = "invalid"
      start     = 1.5
      increment = 1e30
      extra     = 1
      child {}
    }
  }
}

table "bad_identity_missing_kind" {
  schema = schema.public
  column "id" {
    type = bigint
    identity {
      start = 1
    }
  }
}

table "bad_serial" {
  schema = schema.public
  column "id" {
    type   = text
    serial = "huge"
  }
}

table "identity_serial_both" {
  schema = schema.public
  column "id" {
    type   = bigint
    serial = "normal"
    identity {
      kind = "always"
    }
  }
}

table "bad_column_label" {
  schema = schema.public
  column "one" "two" {
    type = bigint
  }
}

table "duplicate_column" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  column "id" {
    type = bigint
  }
}
