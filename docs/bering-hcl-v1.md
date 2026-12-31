# 📘 Bering HCL v1 Language Specification

**Status:** Reviewed Stage 1 specification draft
**Version:** 1.0
**Applies to:** Bering HCL v1 with the PostgreSQL dialect

## 🎯 Purpose and Design Goals

Bering HCL v1 is Bering's declarative schema language. It uses HashiCorp HCL
native syntax and expressions, but its block vocabulary, type grammar,
references, diagnostics, canonical formatting and versioning rules are defined
independently by this specification.

Design goals:

- **Familiar building blocks**: core relational concepts use readable blocks
  (`schema`, `table`, `column`, `primary_key`, `index`, `foreign_key`,
  `check`) while engine-owned dialects register their own vocabularies.
- **Engine-neutral core**: SQL and table concepts belong to the PostgreSQL
  dialect, never to the HCL core.
- **Ergonomics**: consistent naming, low repetition, clear cross-file
  references, predictable canonical formatting and source-located diagnostics
  designed together.
- **Generic types**: built-in and extension-provided types are preserved
  generically, including schema qualification, type modifiers and arrays.
- **Determinism**: formatting and canonical rendering are reproducible and
  idempotent across platforms and line endings.

Stage 2 planning will define lifecycle hints (for example rename intent and
destructive-change protection) and object metadata annotations. Reserved
extension points are described under [Versioning and Extension Points](#-versioning-and-extension-points).

## 🗂️ Documents and Loading

- Schema inputs are local files ending in `.hcl` or `.pg.hcl`; both suffixes
  target the PostgreSQL dialect in Stage 1.
- A directory input loads its immediate `.hcl` and `.pg.hcl` files in lexical
  path order. Multiple files in one directory form a single evaluation unit
  with shared variables, locals and object graph.
- Schema files are UTF-8 with LF or CRLF line endings. Line endings are
  normalised when hashing, formatting and decoding.
- Every file is parsed as HCL native syntax. Syntax and evaluation
  diagnostics are reported with source locations.
- Local filesystem inputs only; remote modules and data sources are not part
  of v1.0.
- Duplicate object names, duplicate variable/local names and conflicting block
  labels are errors.

## ✍️ Lexical and Expression Syntax

Bering HCL v1 uses HCL native syntax:

- `#`, `//` and `/* ... */` comments are accepted; comments are preserved by
  formatting.
- Identifiers, quoted labels, strings, numbers, booleans, `null`, lists,
  tuples, objects and native operators follow HCL syntax.
- Expressions are evaluated with `go-cty`. A block may use references,
  conditionals, arithmetic, string interpolation and the standard functions
  listed below.
- Evaluation is deterministic: map iteration for `for_each` and canonical
  output is sorted; source order is preserved where semantics depend on order
  (columns, enum values, index entries).

### 🔤 Standard Functions

The v1.0 function table is curated from `go-cty` standard functions:

| Function | Purpose |
|---|---|
| `concat(lists...)` | Concatenate lists |
| `contains(list, value)` | Membership test |
| `coalesce(values...)` | First non-null/non-empty value |
| `format(spec, args...)` | Formatted string |
| `join(separator, list)` | Join strings |
| `jsondecode(string)` | Decode JSON into a HCL value |
| `jsonencode(value)` | Encode a HCL value as JSON |
| `keys(map)` | Sorted map keys |
| `length(value)` | Collection or string length |
| `lookup(map, key, default?)` | Map lookup |
| `lower(string)` / `upper(string)` | Case conversion |
| `merge(maps...)` | Merge maps |
| `replace(string, search, replacement)` | Replace substrings |
| `split(separator, string)` | Split a string into a list |
| `trim(string, cutset)` | Trim characters from both ends |
| `trimprefix(string, prefix)` | Trim a prefix |
| `trimspace(string)` | Trim whitespace |
| `trimsuffix(string, suffix)` | Trim a suffix |
| `values(map)` | Map values in sorted key order |

Calling an unknown function, passing wrong argument types or invalid argument
counts is an error. No network, filesystem, environment or clock functions are
available in v1.0.

## 🧮 Variables, Locals and `for_each`

### 📦 `variable`

```hcl
variable "environment" {
  type        = string
  default     = "development"
  description = "Deployment environment"
}
```

- The label is the variable name; names are unique in the directory.
- `type` is an optional cty type constraint: `string`, `number`, `bool`,
  `any`, `list(T)`, `set(T)`, `map(T)`, `object({...})`, `tuple([...])`.
- `default` is optional and must satisfy the type constraint when present.
- `description` is optional documentation.
- Values are referenced as `var.<name>`.
- Command-line overrides use repeatable `--var <name>=<value>`. Values are
  converted to the declared type when present. Without a declared type, a
  value that parses as a HCL literal uses that type; otherwise it is a string.
  Unknown variable names, duplicate overrides and conversion failures are
  errors.
- A variable without a default that is not supplied is an error.

### 🧰 `locals`

```hcl
locals {
  table_name = "users_${var.environment}"
}
```

- `locals` is a single block per directory with unique attribute names.
- Locals may reference variables, other locals and object addresses.
- Dependency order is resolved automatically; cycles are errors.
- Values are referenced as `local.<name>`.

### 🔁 `for_each`

`for_each` is a block meta-argument on repeatable blocks. It accepts a map or a
list/set of non-null values.

```hcl
table "users" {
  schema = schema.public

  column "id" {
    type = bigint
    null = false
  }

  dynamic_column "attribute" {
    for_each = var.columns
    name     = each.key
    type     = each.value
  }
}
```

Stage 1 syntax reserves `for_each` for blocks whose dialect declares the block
repeatable (for example columns or dynamic extension blocks). Evaluation rules:

- Map iteration is sorted by key; `each.key` is the key and `each.value` is the
  value.
- List iteration uses the zero-based decimal index as `each.key` and the
  element as `each.value`.
- Set iteration is sorted by canonical value form; `each.key` and
  `each.value` are the element.
- Duplicate generated block names, null collections and unsupported collection
  types are errors.
- The expanded block's labels and attributes are evaluated with `each` in
  scope.

## 🔗 References and Addresses

Objects have stable addresses made of a lowercase kind prefix followed by one
or more name segments separated by dots:

```text
schema.public
table.users
table.public.users
column.id
sequence.users_id_seq
extension.postgis
enum.status
```

- Within a table, `column.<name>` resolves against the current table.
- `table.<name>` resolves in the current schema; `table.<schema>.<name>`
  qualifies a table in another schema.
- A reference must target a compatible kind (`schema = ...` accepts a schema
  address, `columns = [...]` accepts column addresses, and so on).
- Cross-file references are resolved after evaluating all files in the
  directory.
- Unresolved references, wrong-kind references, ambiguous unqualified
  references and duplicate object addresses are errors with source locations.

## 🐘 PostgreSQL Dialect Vocabulary (v1.0)

All blocks below belong to the PostgreSQL dialect. Attribute names are full
words in `snake_case`; lists and blocks are described below.

### 🗃️ `schema`

```hcl
schema "public" {
  comment = "Application schema"
}
```

- Label is the schema name (required, unique per directory).
- Optional `comment`.

### 🗂️ `enum`

```hcl
enum "work_status" {
  schema  = schema.public
  values  = ["pending", "in_progress", "done"]
  comment = "Task workflow"
}
```

- Label is the enum type name.
- `schema` (required) references a schema.
- `values` (required) is a non-empty ordered list of unique non-empty labels.

### 🧩 `extension`

```hcl
extension "postgis" {
  schema  = schema.public
  version = "3.5.0"
  comment = "Spatial types and functions"
}
```

- Label is the extension name.
- `schema` (required) references a schema.
- `version` is optional informational text in Stage 1 inspection output;
  upgrade semantics are defined with Stage 2 planning.
- Extension-owned member objects are never declared or managed as standalone
  blocks. Columns may reference extension-provided types.

### 🔢 `sequence`

```hcl
sequence "users_id_seq" {
  schema    = schema.public
  data_type = "bigint"
  start     = 1
  increment = 1
  min_value = 1
  max_value = 1000000
  cache     = 10
  cycle     = false
  comment   = "User identifier sequence"

  owned_by {
    table  = table.users
    column = column.id
  }
}
```

- `schema` (required); label is the sequence name.
- Optional `data_type` (default `"bigint"`), `start`, `increment`, `min_value`,
  `max_value`, `cache`, `cycle` (default `false`), `comment` and `owned_by`.
- `increment` must not be zero; `cache` must be positive; `min_value` must be
  less than `max_value`; `start` must fall within configured bounds when both
  are set.
- `owned_by` identifies an existing table column; the owning table's schema is
  used as the sequence schema context.

### 📋 `table`

```hcl
table "users" {
  schema  = schema.public
  comment = "Application users"

  column "id" {
    type = bigint
    null = false
  }

  column "email" {
    type = varchar(255)
    null = false
  }

  column "location" {
    type = geometry(Point, 4326)
    null = true
  }

  primary_key "users_primary" {
    columns = [column.id]
  }

  unique "users_email_key" {
    columns = [column.email]
  }

  foreign_key "users_manager_fk" {
    columns     = [column.id]
    ref_table   = table.users
    ref_columns = [column.id]
    on_delete   = "no_action"
    on_update   = "no_action"
    match       = "simple"
  }

  check "email_non_empty" {
    expression = "length(email) > 0"
  }

  index "users_email_idx" {
    unique  = true
    method  = "btree"
    entries = [{ column = column.email }]
  }
}
```

- Label is the table name; `schema` (required) references a schema; optional
  `comment`.
- One or more `column` blocks are required; column order is semantic and
  preserved.
- Child constraint and index blocks may appear in any order; their names are
  unique within the table (primary key names are optional, others required).

#### 📊 `column`

```hcl
column "id" {
  type    = bigint
  null    = false
  default = "nextval('users_id_seq')"
  comment = "Primary identifier"
}
```

- Label is the column name.
- `type` (required) uses the type grammar below.
- `null` (optional boolean) defaults to `true` (nullable), matching SQL.
- `default` (optional string) contains a SQL default expression; it is an HCL
  string value and may use interpolation or escapes.
- `serial` (optional string: `"small"`, `"normal"`, `"big"`) marks a
  serial-origin column. It requires an integer-like type and no array
  dimensions.
- `identity` (optional block) declares a generated identity column:

  ```hcl
  column "id" {
    type = bigint
    identity {
      kind      = "always"        # or "by_default"
      start     = 1
      increment = 1
    }
  }
  ```

  `identity` requires an integer-like type, no array dimensions and cannot be
  combined with `serial`.
- `comment` is optional.

#### 🔑 Constraints and Index

- `primary_key` (at most one per table): optional label/name, required
  `columns = [column.<name>, ...]` (non-empty, unique column references).
- `unique "<name>"`: required `columns` (non-empty, unique column references).
- `check "<name>"`: required `expression` string (non-blank SQL expression).
- `foreign_key "<name>"`: required `columns` (local columns), `ref_table`
  (table address), `ref_columns` (equal-length list of unique referenced
  columns), optional `on_delete`/`on_update` (`"no_action"`, `"restrict"`,
  `"cascade"`, `"set_null"`, `"set_default"`; default `"no_action"`) and
  `match` (`"full"`, `"partial"`, `"simple"`; optional).
- `index "<name>"`: optional `unique` (default `false`), `method` (default
  `"btree"`), required `entries` (non-empty list of objects), optional
  `include` (column references), `predicate` (SQL expression string) and
  `comment`. Each entry object sets exactly one of `column` (column reference,
  optional `opclass` string, `order` `"asc"`/`"desc"`, `nulls`
  `"first"`/`"last"`) or `expression` (non-blank SQL expression string).

### 🔤 Type Grammar

The `type` attribute is parsed by Bering's dedicated type grammar, not
evaluated as an ordinary HCL function call:

```text
<type>     = [ <schema> "." ] <name> [ "(" <modifier> { "," <modifier> } ")" ] { "[]" }
<schema>   = identifier | quoted identifier
<name>     = identifier { identifier }
```

- Unquoted identifiers fold to lowercase; quoted identifiers preserve case and
  are written with double quotes and `""` escaping.
- Multi-word built-in types are supported (`double precision`,
  `character varying(255)`, `timestamp(3) with time zone`,
  `time without time zone`).
- Type modifiers/typmods are comma-separated raw token lists rendered with
  `, ` spacing: `numeric(10, 2)`, `geometry(PointZ, 4326)`. Nested parenthesis
  and quoted modifier tokens are preserved.
- Array suffixes are empty brackets, repeated for dimensions: `integer[]`,
  `geometry(Point, 4326)[][]`.
- Unknown and extension-provided type names round-trip generically; no
  extension type name is hard-coded.
- Modifier placement for `timestamp`/`time` `with time zone` and
  `without time zone` is preserved in canonical rendering.
- PostgreSQL inspection reads `format_type` output under the fixed
  `pg_catalog, public` search path: built-ins and public extension types render
  unqualified, while types in other schemas keep their qualification.

## 🧾 Diagnostics and Formatting

### 🚨 Diagnostics

Every diagnostic has severity (`error` or `warning`), file path, start/end
line and column, message and optional hint. Rendered diagnostics follow:

```text
<file>:<line>:<column>: <severity>: <message>
hint: <optional hint>
```

Diagnostics are sorted by file path, start line, start column, end line, end
column, severity, message and hint. Errors prevent formatting writes and CLI
operations from proceeding.

### 🪄 Canonical Formatting (`bering schema format`)

- Formatting operates on the HCL syntax tree and preserves comments and object
  order.
- Formatting normalises whitespace, indentation (two spaces per nesting
  level), spacing around `=`, list/object separators and attribute alignment.
- Formatting is idempotent and never semantically rewrites files.
- `--check` performs no writes and exits non-zero when files are unformatted or
  invalid; `--var` overrides variables during validation.
- If any input has errors, no files are rewritten.

### 🔎 Canonical Rendering (`bering schema inspect`)

Inspection rendering from the semantic model is deterministic and separate
from formatting:

- Blocks are emitted in a fixed dialect order: `schema`, `enum`, `extension`,
  `sequence`, then `table`. Schemas are sorted by name; objects of each kind
  are sorted by schema and then object name.
- Within a table, `column` blocks preserve order, followed by optional
  `primary_key`, then `unique`, `foreign_key`, `check` and `index` blocks
  sorted by name. A sequence's `owned_by` block follows its attributes.
- Column order, enum value order and index entry order are preserved because
  they are semantic.
- Optional attributes are omitted when empty or equal to their semantic
  default (`null = true`, `cycle = false`, `unique = false`); non-default values
  are emitted explicitly.
- Attributes are emitted in the order documented by this specification.
- Object `comment` attributes are emitted; no generated `#` comments, header
  comments, timestamps or build metadata are included.
- Reloading canonical output produces the same semantic model.

## 🔢 Versioning and Extension Points

- **v1.0** is the current language version. Backwards-compatible block,
  attribute or function additions may ship as v1.x releases.
- Breaking grammar or semantic changes require a new major language version
  with migration guidance; v1 syntax is not silently reinterpreted.
- Files do not contain a version attribute in v1.0; the CLI and dialect
  determine the language version. A future major version opt-in mechanism is
  specified with that release.
- **Reserved extension namespace:** blocks and attributes prefixed with
  `bering` (for example a `bering { ... }` meta-block) are reserved for
  Bering-specific metadata annotations and lifecycle hints such as rename
  intent and destructive-change protection. v1.0 reserves this namespace;
  unknown attributes inside it are rejected until defined by a reviewed v1.x
  specification.

## 🔗 Related Documents

- [Stage 1 specification](../specs/001-pg-declarative-core/spec.md)
- [PostgreSQL inspection contract](../specs/001-pg-declarative-core/contracts/postgres-inspection.md)
- [Data model](../specs/001-pg-declarative-core/data-model.md)
- [Stage 1 plan](../specs/001-pg-declarative-core/plan.md)
