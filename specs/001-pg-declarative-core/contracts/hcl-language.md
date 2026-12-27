# 📘 Contract: Bering HCL v1 Language

**Feature**: `001-pg-declarative-core` |
**Requirements**: `FR-101`, `FR-102`, `FR-106`, `FR-110`, `FR-111`,
`SC-104`

## 🎯 Purpose

Defines the language contract Stage 1 must implement and the reviewed
language specification must document. Bering HCL v1 is independently authored
on HashiCorp HCL syntax; it keeps familiar schema-as-code building blocks
while defining its own semantics, canonical form and diagnostics.

## 🗂️ Document Model

- A schema directory contains `.hcl` files and optionally `.pg.hcl` files
  (PostgreSQL dialect). Both suffixes target the same dialect.
- Files are loaded in lexical path order; all files in a directory form one
  evaluation unit with shared variables and locals.
- Top-level declarations are `variable`, `locals` and engine-registered
  top-level blocks (`schema`, `sequence`, `extension`, enum type declarations
  in the PostgreSQL dialect).
- Unknown top-level blocks or attributes are diagnostics, never silently
  ignored.

## 🧩 Stage 1 PostgreSQL Dialect Vocabulary

The dialect registers at least these blocks and attributes; the language
specification fixes exact names, optionality and canonical attribute order:

- `variable "name"` — optional `type`, `default`, `description`.
- `locals { ... }` — named expressions.
- `schema "name"` — optional `comment`.
- `table "name"` — `schema` reference, ordered `column` blocks,
  optional `primary_key`, `foreign_key`, `unique`, `check` and `index`
  child blocks, optional `comment`.
- `column "name"` — `type` (type grammar), `null` (default true),
  optional `default`, optional `identity`, optional `comment`.
- `primary_key`, `foreign_key`, `unique`, `check`, `index` — constraint and
  index attributes per [data-model.md](../data-model.md).
- `sequence "name"` — schema reference, data type, options, optional owner,
  optional comment.
- `extension "name"` — schema reference, optional version, optional comment.
- Enum type declaration(s) — schema reference, ordered values, optional
  comment.

## 🧮 Expressions and Evaluation

- Expressions use HCL native syntax evaluated with `go-cty`; the language
  specification publishes the curated standard function table.
- Input variables have optional type constraints and defaults; command-line
  `--var name=value` overrides are converted to the declared type or inferred
  as a literal/string. Unknown or unconvertible values are errors.
- `locals` are evaluated once, deterministically, after variables.
- `for_each` is a block meta-argument accepting a map or list/set; it repeats
  the block with `each.key` and `each.value` in scope. Map keys are iterated
  in sorted order; lists/sets preserve deterministic order; resulting
  duplicate names are errors.
- References resolve to object addresses (`schema.public`, `column.id`,
  `schema.public.table.users` across schemas) and must target compatible
  kinds. Unresolved references are errors with source locations.

## 🔤 Type Syntax

- Column `type` attributes use Bering's type grammar rather than ordinary
  function-call evaluation: optional schema qualification, multi-word
  built-in names, modifiers/typmods (including arbitrary nested tokens such as
  `geometry(PointZ, 4326)`) and array dimensions (`[]`, multi-dimensional).
- Variable `type` constraints use ordinary HCL/cty type expressions.
- Canonical rendering normalises whitespace predictably and preserves
  semantics; no extension type name is hard-coded.
- Unknown or extension-provided type names round-trip without requiring the
  extension to be installed locally.

## 🧾 Diagnostics and Formatting

- Every diagnostic carries severity, file, start/end line/column, message and
  optional hint; ordering is deterministic.
- `format` validates first and writes nothing when errors exist; it
  normalises indentation/spacing/alignment via syntax-tree formatting,
  preserves comments and object order, and is idempotent.
- `inspect` renders canonical HCL from the semantic model in stable sorted
  order with no comments, timestamps or build metadata.
- Reloading canonical inspect output yields the same semantic model
  (round-trip invariant).

## 🔢 Versioning and Independence

- The reviewed Bering HCL v1 language specification documents grammar, blocks,
  types, references, expressions, function table, diagnostics, canonical
  formatting and versioning rules.
- Backwards-compatible additions follow v1.x rules; breaking changes require
  a new major language version and migration guidance.
- The language is independently specified from its own fixtures; no
  third-party language prose or code is copied.

## 🧪 Acceptance Checks

- Golden fixtures cover valid files, invalid syntax, unknown blocks,
  duplicate names, unresolved references, variables/locals/`for_each`, type
  grammar variants (multi-word, typmods, arrays, extension types), formatting
  idempotence and canonical inspect output.
- Formatting and diagnostics are byte-identical across LF/CRLF and
  FreeBSD/Windows/Linux/macOS runs.
