schema "bad schema" {
  comment = 5
}

schema "unknown_attr" {
  bad = 1
}

schema "nested_block" {
  child {}
}

enum "missing_schema" {
  values = ["a"]
}

enum "bad_schema_ref" {
  schema = table.users
  values = ["a"]
}

enum "bad_schema_names" {
  schema = schema.public.extra
  values = ["a"]
}

enum "bad_values_type" {
  schema = schema.public
  values = "a"
}

enum "bad_values_item" {
  schema = schema.public
  values = ["a", 2]
}

enum "bad_values_missing" {
  schema = schema.public
}

enum "bad_comment" {
  schema  = schema.public
  values  = ["a"]
  comment = 5
}

enum {
  schema = schema.public
  values = ["a"]
}

enum "one" "two" {
  schema = schema.public
  values = ["a"]
}

enum "unknown_attr" {
  schema = schema.public
  values = ["a"]
  extra  = 1
}

enum "nested_block" {
  schema = schema.public
  values = ["a"]
  child {}
}

extension "missing_schema" {}

extension "bad_version" {
  schema  = schema.public
  version = 1
}

extension "bad_comment" {
  schema  = schema.public
  comment = true
}

extension "unknown_attr" {
  schema = schema.public
  extra  = 1
}

sequence "bad_int" {
  schema = schema.public
  start  = 1.5
}

sequence "bad_big_int" {
  schema = schema.public
  start  = 1e30
}

sequence "bad_type" {
  schema = schema.public
  start  = "one"
}

sequence "bad_bool" {
  schema = schema.public
  cycle  = "yes"
}

sequence "bad_data_type" {
  schema    = schema.public
  data_type = 1
}

sequence "bad_comment" {
  schema  = schema.public
  comment = false
}

sequence "bad_nested" {
  schema = schema.public
  unknown {}
}

sequence "bad_owner_attr" {
  schema = schema.public
  owned_by {
    table  = table.users
    column = column.id
    extra  = 1
  }
}

sequence "bad_owner_nested" {
  schema = schema.public
  owned_by {
    table  = table.users
    column = column.id
    child {}
  }
}

sequence "bad_owner_table" {
  schema = schema.public
  owned_by {
    table  = "users"
    column = column.id
  }
}

sequence "bad_owner_column" {
  schema = schema.public
  owned_by {
    table  = table.users
    column = column.id.extra
  }
}

sequence "missing_owner_column" {
  schema = schema.public
  owned_by {
    table = table.users
  }
}

sequence "bad_owner_table_ref" {
  schema = schema.public
  owned_by {
    table  = schema.public
    column = column.id
  }
}

sequence "duplicate_owner" {
  schema = schema.public
  owned_by {
    table  = table.users
    column = column.id
  }
  owned_by {
    table  = table.users
    column = column.id
  }
}

sequence "bad_ref_column" {
  schema = schema.public
  owned_by {
    table  = table.users
    column = "id"
  }
}

sequence "missing_column_ref" {
  schema = schema.public
  owned_by {
    table  = table.users
    child {}
  }
}

schema "bad schema two" {}

enum "bad enum" {
  schema = schema.public
  values = ["a"]
}

extension "bad extension" {
  schema = schema.public
}

sequence "bad sequence" {
  schema = schema.public
}

schema {}

enum "eval_error" {
  schema = schema.public
  values = unknown_function()
}

enum "dup_values" {
  schema = schema.public
  values = ["a", "a"]
}

enum "paren" {
  schema = (schema.public)
  values = (["a"])
}

enum "root_ref" {
  schema = schema
  values = ["a"]
}

extension "bad_version_whitespace" {
  schema  = schema.public
  version = "  "
}

sequence "no_schema" {}

sequence "bad_increment" {
  schema    = schema.public
  increment = 0
}

sequence "eval_bool" {
  schema = schema.public
  cycle  = unknown_function()
}

sequence "eval_int" {
  schema = schema.public
  start  = unknown_function()
}

extension {}

extension "eval_comment" {
  schema  = schema.public
  comment = unknown_function()
}

sequence {}
