table "no_schema" {
  column "id" {
    type = bigint
  }
}

table "bad_schema_ref" {
  schema = schema.public.extra
  column "id" {
    type = bigint
  }
}

table "bad_comment" {
  schema  = schema.public
  comment = 1
  column "id" {
    type = bigint
  }
}

table "unknown_attr" {
  schema = schema.public
  extra  = 1
  column "id" {
    type = bigint
  }
}

table "unknown_child" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  weird {}
}

table "dup_primary" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  primary_key {
    columns = [column.id]
  }
  primary_key {
    columns = [column.id]
  }
}

table "bad table" {
  schema = schema.public
  column "id" {
    type = bigint
  }
}

table "bad pk" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  primary_key "a" "b" {
    columns = "id"
  }
}

table "bad_pk_columns" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  primary_key {
    columns = [table.users]
  }
}

table "missing_pk_columns" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  primary_key {}
}

table "pk_unknown_attr" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  primary_key {
    columns = [column.id]
    child {}
  }
}

table "empty" {
  schema = schema.public
}

table "bad unique" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  unique {}
}

table "bad_unique_ref" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  unique "u" {
    columns = [column.missing]
  }
}

table "bad_check" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  check "c" {}
}

table "bad_check_blank" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  check "c" {
    expression = "   "
  }
}

table "bad_fk" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  foreign_key "f" {
    columns     = [column.id]
    ref_table   = table.users
    ref_columns = [column.id]
    on_delete   = 1
  }
}

table "bad_fk_ref" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  foreign_key "f" {
    columns     = [column.id]
    ref_table   = "users"
    ref_columns = [column.id]
  }
}

table "bad_fk_columns" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  foreign_key "f" {
    columns     = [column.id]
    ref_table   = table.users
    ref_columns = [column.id, column.other]
  }
}

table "bad_fk_match" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  foreign_key "f" {
    columns     = [column.id]
    ref_table   = table.users
    ref_columns = [column.id]
    match       = "regex"
  }
}

table "bad_index" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {}
}

table "bad_index_entries" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = "id"
  }
}

table "bad_index_entry" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [1]
  }
}

table "bad_index_entry_key" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ (1 + 2) = "x" }]
  }
}

table "bad_index_entry_dup" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ column = column.id, column = column.id }]
  }
}

table "bad_index_entry_unknown" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ bogus = 1 }]
  }
}

table "bad_index_entry_column" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ column = table.users }]
  }
}

table "bad_index_entry_expression" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ expression = 5 }]
  }
}

table "bad_index_entry_opclass" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ column = column.id, opclass = 5 }]
  }
}

table "bad_index_entry_both" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ column = column.id, expression = "id" }]
  }
}

table "bad_index_entry_order" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ column = column.id, order = "sideways" }]
  }
}

table "bad_index_include" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ column = column.id }]
    include = [table.users]
  }
}

table "bad_index_attrs" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ column = column.id }]
    extra = 1
    child {}
  }
}

table {
  schema = schema.public
  column "id" {
    type = bigint
  }
}

table "bad_pk_expr" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  primary_key {
    columns = ["id"]
  }
}

table "unique_missing_columns" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  unique "u" {}
}

table "fk_no_label" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  foreign_key {
    columns     = [column.id]
    ref_table   = table.users
    ref_columns = [column.id]
  }
}

table "check_no_label" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  check {
    expression = "id > 0"
  }
}

table "index_no_label" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index {
    entries = [{ column = column.id }]
  }
}

table "index_col_literal" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ column = "id" }]
  }
}

table "index_expr_eval" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ expression = unknown_function() }]
  }
}

table "index_order_eval" {
  schema = schema.public
  column "id" {
    type = bigint
  }
  index "i" {
    entries = [{ column = column.id, order = unknown_function() }]
  }
}
