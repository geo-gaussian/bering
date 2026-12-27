# 🗃️ Data Model: Stage 1 — PostgreSQL Declarative Core and HCL

**Feature**: `001-pg-declarative-core` | **Spec**: [spec.md](./spec.md) |
**Plan**: [plan.md](./plan.md) | **Contracts**: added in the next planning
layer

## 🎯 Purpose

This document fixes the logical entities, fields and validation rules for
Stage 1 independent of implementation language details. The model is divided
into an engine-neutral schema graph, shared relational objects and
engine-boundary metadata.

## 🧱 Engine-Neutral Schema Graph (`pkg/schema`)

### 📍 Object Address

- **Parts**: optional kind prefix (`schema`, `table`, `column`, etc.) followed
  by one or more name segments (for example `schema.public`, `table.users`,
  `column.id` in table scope, `schema.public.table.users` cross-schema).
- **Rules**: names are non-empty; kind prefixes are lowercase identifiers;
  address rendering is deterministic; resolved addresses must target
  compatible kinds. The grammar is generic and reserves module qualification
  for future composition.
- **Relationships**: objects are owned by a container; references point to
  object addresses.

### 🗂️ Containers

- **SchemaDirectory**: ordered set of loaded documents, variable values,
  locals and an evaluated object graph. No persisted state.
- **Schema** (relational container): `name`, `comment?`, child objects
  (tables, sequences, extensions, enum types).
- **Database** (inspection root): set of schemas; excludes PostgreSQL system
  schemas.

### 🧾 Diagnostic

- **Fields**: severity (`error`/`warning`), file path, start and end
  line/column, message, optional hint, optional source snippet.
- **Rules**: deterministic ordering by file path, line, column, severity and
  message; diagnostics never contain connection credentials.

### 🔌 Engine Metadata (`pkg/engine`)

- **EngineDescriptor**: `name`, URL `schemes`, `file_suffixes`, dialect
  label, HCL block decoders, capability traits.
- **Capabilities**: `transactional`, `asynchronous`, `eventually_consistent`,
  `retry_safe`, `inspect_complete`, `destructive_changes` (booleans used by
  future planning; PostgreSQL declares transactional and inspect-complete).
- **Operation contracts**: `Inspector`, `Differ`, `Planner`, `Applier`;
  Stage 1 implements `Inspector`.

## 🐘 Relational Objects (`pkg/relational`)

### 🗃️ Schema

- `name` (required, unique in database), `comment?`.
- Owns tables, sequences, extensions and enum types.
- **Validation**: names cannot be empty or duplicate; system schema names are
  rejected for managed state.

### 📋 Table

- `schema`, `name`, `columns` (ordered), `primary_key?`, `foreign_keys`,
  `unique_constraints`, `checks`, `indexes`, `comment?`.
- **Validation**: at least one column; column names unique; all constraint
  column references resolve to local columns; foreign keys reference existing
  target columns; index names unique within schema; comment is optional text.

### 📊 Column

- `name`, `type` (`TypeRef`), `nullable` (default `true`, mirroring SQL
  unless `null = false`), `default?` (SQL expression text), `identity?`
  (`always`/`by_default` plus optional sequence options), `serial?`
  (`small`/`normal`/`big`), `comment?`.
- **Validation**: name non-empty and unique in table; type parses under the
  generic type grammar; `serial`/`identity` cannot be combined with an
  explicit incompatible default; identity/serial allowed only on integer-like
  types; array dimensions are non-negative.

### 🔤 TypeRef (generic)

- `name` (may be multi-word for PostgreSQL built-ins such as
  `double precision` or `timestamp with time zone`), `schema?` (optional
  qualification), `modifiers?` (raw canonical typmod token list, e.g.
  `numeric(10, 2)`, `geometry(PointZ, 4326)`), `array_dimensions` (0 or
  more).
- **Validation**: qualified names parse quoted/unquoted identifiers; modifier
  tokens are balanced; array brackets are well-formed; rendering is canonical
  and round-trippable. No extension type names are hard-coded.

### 🔑 Constraints and Indexes

- **PrimaryKey**: `name?`, ordered `columns` (no expressions); unique per
  table.
- **ForeignKey**: `name`, ordered local `columns`, referenced schema/table and
  columns, `on_delete`/`on_update` (`no_action`, `restrict`, `cascade`,
  `set_null`, `set_default`), optional `match`; column counts must match;
  referenced columns must exist and be unique/PK when known.
- **UniqueConstraint**: `name`, ordered `columns`.
- **CheckConstraint**: `name`, `expression` (non-empty SQL expression text).
- **Index**: `name`, `unique` (bool), `method` (default `btree`), ordered
  entries each with `column?` or `expression?`, optional `opclass?`, `order?`
  (`asc`/`desc`), `nulls?` (`first`/`last`), `include` columns, optional
  `predicate?` (partial index), `comment?`.
- **Validation**: index entries non-empty; an entry cannot be both column and
  expression; referenced columns resolve; name unique in schema; method and
  operator class non-empty when present.

### 🔢 Sequence

- `schema`, `name`, `data_type` (default `bigint`), `start?`, `increment?`,
  `min_value?`, `max_value?`, `cache?`, `cycle` (bool), `owned_by?`
  (`schema.table.column`), `comment?`.
- **Validation**: owned-by target exists when known; options numeric where
  required; implicit serial sequences are represented by the owning column and
  omitted from managed sequence list.

### 🧩 Extension

- `schema`, `name`, `version?`, `comment?`.
- **Validation**: name non-empty; version is informational for inspection;
  extension-owned member objects are excluded from managed state and never
  emitted as tables/functions/types.

### 🏷️ Enum Type

- `schema`, `name`, ordered `values`, `comment?`.
- **Validation**: name non-empty; values unique and non-empty; at least one
  value when declared.

### 🏗️ Object Graph Relationships

- `Database` 1—N `Schema` 1—N `Table` 1—N `Column`; `Table` 1—N constraints
  and indexes; `Column` N—1 `TypeRef`; `Table`/`Column` references cross-link
  via resolved addresses.
- `Sequence` optionally 0—1 `Column` (owned-by); implicit serial sequences
  are folded into their column.
- `Extension` is standalone; its member objects are deliberately outside the
  managed graph.

## 📣 Diagnostics and Validation Pipeline

1. Parse files into syntax documents (HCL parser diagnostics).
2. Evaluate variables, locals and `for_each`, expanding blocks (evaluation
   diagnostics).
3. Decode blocks through the engine vocabularies and collect object
   definitions (block/attribute/type diagnostics).
4. Resolve references across the schema directory and validate uniqueness,
   required fields and compatibility (reference/semantic diagnostics).
5. Format succeeds only when diagnostics contain no errors; inspect fails
   closed when unsupported objects are discovered.

Diagnostics are sorted deterministically and include file, line, column,
severity and message; hints are optional. All diagnostic ordering must be
identical across platforms and line endings.
