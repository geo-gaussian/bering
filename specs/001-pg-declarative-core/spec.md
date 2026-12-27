# 📋 Feature Specification: Stage 1 — PostgreSQL Declarative Core and HCL

**Feature Branch:** `brng-008/stage-1-spec`

**Created:** 27 December 2026

**Status:** Draft

**Input:** BRNG-008; [Stage 1 of BRD.md](../../BRD.md)

## 🎯 Overview

Stage 1 delivers the first product slice of Bering: an independently specified
HCL language (**Bering HCL v1**), a registered engine boundary, and a
PostgreSQL engine that inspects databases into canonical Bering HCL. Operators
can author, validate and format PostgreSQL schema definitions and inspect an
existing database — including sequences, extensions and extension-provided
types such as PostGIS spatial columns — using one pure-Go binary that runs
natively on FreeBSD first and Windows.

Stage 1 does not apply changes yet. The engine boundary includes the
inspect, diff, plan and apply contracts required by the architecture; their
diff/plan/apply implementations are delivered in Stage 2.

### 📐 Scope Boundary

**In scope** — BRD `FR-101` to `FR-111` and `SC-101` to `SC-104`:

- Bering HCL v1 language specification, loading, variables, `locals`,
  `for_each`, expressions and source-located diagnostics;
- canonical formatting and validation of schema files;
- registered engine boundary with PostgreSQL as the first engine;
- read-only PostgreSQL inspection of core schema objects, sequences,
  extensions and generic built-in/extension-provided types;
- canonical HCL rendering from inspection;
- pure-Go builds and operation on FreeBSD (`amd64`, `arm64`) and Windows
  (`amd64`, `arm64`), with Linux and macOS supported.

**Out of scope for Stage 1** (planned for later Stages):

- diff, plan and apply implementations and destructive-change confirmation
  (Stage 2);
- versioned migrations, checksums, lint rules and drift detection (Stage 4);
- views, materialised views, functions, procedures, triggers, event triggers,
  partitions, foreign tables/servers, domains, composite/range types,
  row-level security, policies, roles, users, grants and declarative data
  blocks (Stage 3);
- individual management of extension-owned member objects;
- other database engines (Stage 6) and non-relational engines (Stage 7);
- remote module or data sources, daemons, GUIs and Kubernetes operators.

### 📖 Terminology

- **Bering HCL v1** — Bering's own HCL-based schema language, documented by a
  reviewed language specification covering grammar, blocks, types, references,
  expressions, diagnostics, canonical formatting and versioning.
- **Dialect** — the engine-owned block vocabulary and type syntax for one
  database engine (PostgreSQL in Stage 1).
- **Engine boundary** — the registered contract through which dialects expose
  inspect, diff, plan and apply behaviour without the CLI knowing SQL or table
  concepts.
- **Canonical HCL** — deterministic Bering HCL output with stable ordering,
  stable formatting and no timestamps or build metadata.
- **Extension-owned member object** — a type, function, operator or other
  object created by a database extension (for example PostGIS geometry types
  and functions). Only the extension declaration itself is managed schema
  state.
- **Diagnostic** — a structured, source-located message (file, line, column,
  severity and message) for invalid or unsupported schema input.

## 🎭 User Scenarios and Testing

### 👤 User Story 1 — Author and validate PostgreSQL schemas in Bering HCL v1 (Priority: P1)

A schema author writes a PostgreSQL schema in Bering HCL v1 using variables,
`locals` and `for_each`, validates it and formats it deterministically.

**Why this priority:** without a well-defined, validated language there is no
declarative schema workflow to build on.

**Independent Test:** run formatting and validation against a fixture directory
containing valid and invalid Bering HCL v1 files, checking canonical output and
diagnostic locations.

**Acceptance Scenarios**:

1. **Given** a schema directory with `.hcl` and `.pg.hcl` files using
   `schema`, `table`, `column`, `primary_key`, `index`, `foreign_key`, `check`,
   `sequence` and `extension` blocks, **When** the author runs formatting,
   **Then** files are rewritten in canonical Bering HCL v1 form.
2. **Given** the same directory, **When** formatting runs again, **Then** no
   file changes (idempotent).
3. **Given** variables with defaults and command-line overrides, `locals` and
   `for_each` blocks, **When** the schema is validated, **Then** all values
   resolve deterministically.
4. **Given** invalid syntax, an unknown block or attribute, a missing variable
   or an unresolved reference, **When** validation runs, **Then** the command
   exits non-zero with diagnostics naming the file, line, column and problem,
   and does not rewrite files.
5. **Given** a schema with duplicate object names or a reference to a
   non-existent column, **When** validation runs, **Then** the error identifies
   the conflicting or unresolved name.

### 👤 User Story 2 — Inspect a PostgreSQL database into canonical Bering HCL v1 (Priority: P1)

An operator points Bering at an existing PostgreSQL database and receives
canonical Bering HCL v1 describing its managed schema, including sequences,
extensions and extension-provided types.

**Why this priority:** inspection is the bridge from existing databases to
declarative schema state and feeds every later workflow.

**Independent Test:** run inspection against a seeded PostgreSQL database and a
PostGIS-enabled database, validate the rendered HCL and compare repeated runs
byte-for-byte.

**Acceptance Scenarios**:

1. **Given** a PostgreSQL database with multiple schemas, tables, columns,
   defaults, identities, comments, primary keys, foreign keys, unique/check
   constraints and indexes, **When** inspection runs, **Then** the output is
   canonical Bering HCL v1 representing every supported object and attribute.
2. **Given** sequences and installed extensions, **When** inspection runs,
   **Then** `sequence` and `extension` blocks are emitted and extension-owned
   member objects are omitted from managed state.
3. **Given** a database with PostGIS columns such as
   `geometry(PointZ, 4326)`, `geography` arrays and a GiST spatial index,
   **When** inspection runs, **Then** type qualifications, modifiers, array
   dimensions, access methods and operator classes are preserved in canonical
   HCL.
4. **Given** the inspected HCL is loaded and rendered again, **When**
   inspection/render runs repeatedly, **Then** the semantic model is unchanged
   and output is byte-identical across runs.
5. **Given** a database contains unsupported managed objects, **When**
   inspection runs, **Then** it fails closed with an actionable message naming
   the unsupported objects and does not emit a lossy schema.
6. **Given** a connection URL containing credentials, **When** an inspection
   error is reported, **Then** credentials are redacted from the error output.

### 👤 User Story 3 — Run the same workflow on FreeBSD and Windows (Priority: P2)

An operator on a FreeBSD server and a developer on Windows use the same Bering
binary and schema files with identical results.

**Why this priority:** cross-platform distribution is a core differentiator
and must be verified from the first engine slice.

**Independent Test:** build and run version, formatting and inspection commands
on FreeBSD and Windows CI runners with the same fixtures, comparing outputs.

**Acceptance Scenarios**:

1. **Given** the repository, **When** release builds are produced, **Then** a
   pure-Go binary is built for FreeBSD (`amd64`, `arm64`) and Windows (`amd64`,
   `arm64`) without `cgo`.
2. **Given** schema files with LF or CRLF line endings, **When** formatted and
   inspected on FreeBSD and Windows, **Then** canonical output and diagnostics
   are byte-identical.
3. **Given** a FreeBSD or Windows environment without Docker, Python or a
   daemon, **When** the binary is run, **Then** the workflow requires only the
   binary and a PostgreSQL connection for inspection.

### 👤 User Story 4 — Add an engine without changing the CLI (Priority: P3)

A contributor can implement a new database dialect against the engine boundary
and register it without adding table or SQL concepts to command handlers.

**Why this priority:** modular engines are a long-term differentiator, and the
boundary should be proven from the first engine rather than retrofitted.

**Independent Test:** register a fake test engine through the boundary and
exercise its inspect contract through the CLI without modifying command code.

**Acceptance Scenarios**:

1. **Given** a registered engine, **When** the CLI dispatches an engine
   operation, **Then** command handlers call only the engine contract and never
   database-specific logic.
2. **Given** two engines attempt to register the same identifier, **When**
   registration runs, **Then** registration fails with a clear error.
3. **Given** an unknown engine identifier or file suffix, **When** the CLI is
   invoked, **Then** it exits non-zero with an actionable error.

### 🔍 Edge Cases

- Empty schema directory, empty schema, or a `for_each` over an empty
  collection.
- Duplicate object names, duplicate `for_each` keys and cross-file references
  to objects in other files of the same directory.
- HCL syntax errors, unknown blocks/attributes, malformed expressions, missing
  or type-mismatched variables and unknown command-line variable overrides.
- Type names that are schema-qualified or unqualified, have modifiers with
  commas, quotes or negative values (`numeric(10,2)`,
  `geometry(PointZ, 4326)`), enums, arrays and multi-dimensional arrays of
  built-in or extension types.
- Sequences with ownership links, extension schema/version variations and
  extension-owned member objects.
- Indexes with non-default access methods, operator classes, uniqueness,
  expressions, partial predicates, sort order or null ordering where
  PostgreSQL exposes them.
- PostgreSQL objects outside Stage 1 support, objects in schemas beyond
  `public`, read-only inspection, empty databases and databases with comments
  on supported objects.
- CRLF/LF inputs, non-ASCII identifiers/comments and Windows path separators.
- Connection URL secrets in success or failure output.

## 📋 Requirements

### ✅ Functional Requirements

- **FR-101 (Schema loading and PostgreSQL dialect blocks)**: Bering MUST load
  schema directories containing `.hcl` and `.pg.hcl` files in deterministic
  order. The PostgreSQL dialect MUST support `schema`, `table`, `column`,
  `primary_key`, `index`, `foreign_key`, `check`, `sequence` and `extension`
  blocks plus enum type declarations, with engine-owned vocabularies registered
  through the engine boundary rather than hard-coded in the CLI.
- **FR-102 (HCL evaluation and diagnostics)**: Bering HCL v1 MUST support
  input variables with defaults and command-line overrides, `locals`,
  `for_each`, expressions (conditionals, arithmetic, string interpolation,
  collection operations and the language specification's standard functions)
  and produce source-located diagnostics (file, line, column, severity,
  message). Unknown variables, invalid references and duplicate definitions
  MUST be errors.
- **FR-103 (Engine boundary)**: The core MUST expose a registered engine
  boundary with inspect, diff, plan and apply contracts. Command handlers MUST
  contain no table, column or SQL logic. Registration MUST reject duplicate
  or invalid engine identifiers, and unknown engines/suffixes MUST fail with an
  actionable error. Stage 1 implements the inspect contract for PostgreSQL;
  diff, plan and apply contracts are defined for Stage 2.
- **FR-104 (PostgreSQL inspection)**: The PostgreSQL engine MUST read
  PostgreSQL catalog state (`pg_catalog`) and inspect schemas, tables, columns (all
  built-in types, arrays, enums and extension-provided types), defaults,
  nullability, identity/serial state, comments, primary keys, foreign keys,
  unique/check constraints, indexes including access methods and operator
  classes, sequences and extensions. Inspection MUST be read-only, MUST NOT
  mutate the target database and MUST handle multiple schemas.
- **FR-105 (Inspect command and canonical HCL)**: `bering schema inspect` MUST
  render inspected state as canonical Bering HCL v1 to stdout or a requested
  output path. Output MUST have stable ordering and formatting with no
  timestamps or build metadata. Extension-owned member objects MUST be omitted
  from managed state; unsupported managed objects MUST cause a fail-closed
  error naming them rather than lossy output. Re-loading rendered HCL MUST
  produce the same semantic model.
- **FR-106 (Formatting and validation)**: `bering schema format` MUST validate and
  canonically format schema files in place and support a non-mutating check
  mode that fails when files are not canonical. Formatting MUST be idempotent
  and MUST preserve comments; validation errors MUST prevent file rewrites and
  exit non-zero.
- **FR-107 (Platform support)**: Release binaries MUST build with
  `CGO_ENABLED=0` and run natively on FreeBSD (`amd64`, `arm64`) and Windows
  (`amd64`, `arm64`), with Linux and macOS supported. Formatting, validation,
  inspection and CLI help MUST behave consistently across platforms and line
  endings; no Docker, Python, root privileges or daemon is required.
- **FR-108 (Sequences and extensions)**: The PostgreSQL engine MUST inspect,
  render and validate `sequence` and `extension` declarations, including
  schema qualification, sequence data type/options/ownership and extension
  version. Extension-owned member objects MUST be excluded from managed state;
  inspecting a database with extension-owned objects MUST still succeed for
  supported columns that reference those types.
- **FR-109 (Generic type model)**: The schema model MUST represent all
  PostgreSQL built-in types and extension-provided types generically,
  preserving schema qualification, type modifiers and array/multi-dimensional
  dimensions for canonical rendering, validation and future diff/SQL work.
  Unknown or custom type names MUST round-trip without hard-coded knowledge of
  every extension.
- **FR-110 (Bering HCL v1 specification)**: Stage 1 MUST deliver an
  independently authored, reviewed Bering HCL v1 language specification
  covering grammar, block vocabulary, type syntax, references, expressions,
  source-located diagnostics, canonical formatting and versioning rules. It
  MUST keep familiar schema-as-code building blocks while allowing
  Bering-specific lifecycle hints and metadata annotations in the language
  design.
- **FR-111 (Ergonomics)**: The language and tooling MUST provide consistent
  naming, low repetition, clear cross-file references, predictable idempotent
  canonical formatting and high-quality source-located diagnostics designed
  together. Diagnostics MUST identify the offending file/symbol/flag and
  include an actionable hint where a fix is known; unresolved references and
  invalid flags MUST produce errors in the same diagnostic style. Commands and
  flags MUST use fluent, descriptive full words rather than abbreviations (for
  example `format`, not `fmt`).

### 🗃️ Key Entities

- **Schema directory and documents** — local `.hcl`/`.pg.hcl` files loaded as
  one deterministic schema definition with variables and locals.
- **Schema** — named PostgreSQL schema owning tables, sequences, extensions and
  types, with optional comment.
- **Table** — named relation with columns, primary key, foreign keys, unique
  and check constraints, indexes and comment.
- **Column** — name, generic type (qualification, modifiers, array dimensions),
  nullability, default, identity/serial state, generated expression if
  applicable and comment.
- **Constraint and index** — primary key, foreign key with actions, unique,
  check expression; index name, uniqueness, columns/expressions, access
  method, operator classes, ordering, predicate and comment where supported.
- **Sequence and extension** — sequence name/schema/data type/options and
  ownership; extension name/schema/version, with extension-owned members
  excluded from managed objects.
- **Diagnostic** — severity, source location, message and optional hint.
- **Engine contract** — registered identifier, dialect metadata and
  inspect/diff/plan/apply operation boundaries.

## ✅ Success Criteria

### 📊 Measurable Outcomes

- **SC-101**: Every supported Stage 1 object and attribute in the schema
  fixture corpus survives inspect → HCL → inspect without semantic loss; the
  semantic comparison reports zero differences.
- **SC-102**: Repeated formatting and inspection runs produce byte-identical
  canonical HCL and identical diagnostic ordering on FreeBSD, Windows, Linux
  and macOS, including LF and CRLF inputs.
- **SC-103**: A PostGIS schema with `geometry`/`geography` columns using SRID
  and Z/M modifiers, arrays of extension types and a GiST spatial index
  round-trips through inspect → HCL → inspect on PostgreSQL with PostGIS
  installed, with zero extension-owned objects emitted as managed state.
- **SC-104**: The reviewed Bering HCL v1 language specification and golden
  fixtures cover Stage 1 grammar, diagnostics and canonical formatting; all
  Stage 1 fixtures pass validation and formatting checks.

## ❓ Assumptions

- Stage 1 provides inspection, validation and formatting only; applying schema
  changes and migration planning are Stage 2/4 work.
- Only PostgreSQL is implemented as an engine in Stage 1; `.hcl` and `.pg.hcl`
  files are treated as the PostgreSQL dialect.
- Schema inputs are local filesystem paths only; Stage 1 has no remote modules
  or data sources. Variable values are supplied through defaults and CLI
  overrides.
- Inspection fails closed when it encounters managed objects outside Stage 1
  support so it never emits lossy HCL.
- Bering requires no local PostGIS installation; PostGIS integration tests run
  against a PostgreSQL service with the extension installed.
- Extension creation and sequence ownership changes are modelled and validated
  in Stage 1 but applied in Stage 2.
- Lifecycle hints (renames, destructive-change protection) and metadata
  annotations are part of the Bering HCL v1 design; their full runtime
  semantics are specified with the Stage 2 planning model.
- Stage 1 uses the repository's existing BSD-3-Clause licence and independent
  clean-room language design; no third-party source, fixtures or documentation
  prose are copied.
