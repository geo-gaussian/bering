check_attrs {
  for_each = []
  allowed  = 1
  unknown  = 2
}

string_block {
  good    = "ok"
  number  = 5
  boolean = true
  error   = unknown_function()
  list    = ["a", "b"]
  badlist = "not-list"
  items   = ["a", 2]
  int     = 42
  float   = 1.5
  big     = 1e30
  ref     = schema.public
}

refs_block {
  good            = schema.public
  paren           = (schema.public)
  bad_text        = "text"
  root_only       = schema
  list            = [schema.public, schema.app]
  paren_list      = ([schema.public])
  bad_list        = "schema.public"
  bad_list_item   = ["text", schema.public]
  bad_item_kind   = [table.users]
  columns         = [column.id, column.email]
  bad_columns     = [table.users]
  column_good     = column.id
  column_paren    = (column.id)
  column_bad_kind = table.users
  column_multi    = column.id.extra
  table_simple    = table.users
  table_qualified = table.public.users
  table_bad_kind  = schema.public
  table_too_many  = table.public.users.extra
  child {
    nested = true
  }
}

single_label "one" {}

double_label "one" "two" {}

schema_good {
  schema = schema.public
}

schema_bad_kind {
  schema = table.users
}

schema_too_many {
  schema = schema.public.app
}

schema_bad_text {
  schema = "public"
}

schema_root {
  schema = schema
}

schema_missing {}
