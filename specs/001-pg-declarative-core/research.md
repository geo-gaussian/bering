# 🔬 Phase 0 Research: Stage 1 — PostgreSQL Declarative Core and HCL

**Feature**: `001-pg-declarative-core` |
**Spec**: [spec.md](./spec.md) |
**Plan**: [plan.md](./plan.md)

Each item records the decision, rationale, alternatives considered and evidence
to capture during implementation.

## 🧰 Language, Tooling and Dependencies

### 📦 R-1 — HCL parsing and evaluation foundation

**Decision**: Build Bering HCL v1 on `github.com/hashicorp/hcl/v2` for native
syntax parsing, `hclwrite` for comment-preserving formatting, and
`github.com/zclconf/go-cty` for values, type constraints and standard
functions. Register block vocabularies per engine instead of hard-coding
them in `pkg/hcl`.

**Rationale**: HCL v2 gives battle-tested syntax parsing, expressions,
ranges, diagnostics and formatting while keeping Bering's language design and
block semantics independently specified. It is a dependency only; no
third-party source is copied. `go-cty` provides typed values needed for
variables, `locals`, `for_each` and later cross-engine portability.

**Alternatives considered**: a hand-written parser (large surface, error-prone
diagnostics, slower to canonical formatting); copying another schema tool's
language implementation (rejected for clean-room and licensing reasons).

### 🔤 R-2 — Variables, `locals`, `for_each` and expressions

**Decision**: HCL expressions are evaluated with `go-cty` using a documented
Bering HCL v1 function table drawn from `go-cty` stdlib. Variables declare an
optional type constraint and default; CLI `--var name=value` overrides are
converted to the declared type (or inferred from HCL literal syntax when no
type is declared), and unknown/missing/unconvertible variables are errors.
`locals` blocks are evaluated deterministically after variables. `for_each` is
a Bering block meta-argument: a block with `for_each = <map or set/list>`
repeats with `each.key`/`each.value` in its evaluation scope; resulting
duplicate object names are errors.

**Rationale**: Uses HCL's native expression engine while defining Bering's
own deterministic block semantics. Map iteration is sorted by key and list
iteration preserves order so output is reproducible across platforms.

**Alternatives considered**: no `for_each` (repetition and deferred Stage 3
computed blocks would be harder); arbitrary external functions (non-portable
and security-sensitive).

### 🧱 R-3 — Type syntax for columns and extension types

**Decision**: A column's `type` attribute is parsed by Bering's dedicated type
grammar from its raw expression text, not evaluated as a normal HCL expression
function call. The type model preserves optional schema qualification, type
name (including multi-word built-ins such as `double precision` and
`timestamp with time zone`), modifiers/typmods (for example
`numeric(10, 2)`, `geometry(PointZ, 4326)`), and array/multi-dimensional
dimensions (`integer[]`, `geometry(Point, 4326)[]`). Variable `type`
constraints use ordinary HCL/cty type expressions and are parsed separately
from engine block attributes.

**Rationale**: Extension typmods and PostgreSQL multi-word types cannot be
represented safely as ordinary function calls, and generic extension support
is a core requirement (`FR-109`, `SC-103`). A dedicated grammar keeps type
canonicalisation deterministic and independent of installed extensions.

**Alternatives considered**: treating `type` as a raw string only (weak
validation and poor diagnostics); evaluating HCL function calls (requires
knowing every extension type up front).

### 🗺️ R-4 — Canonical formatting versus canonical rendering

**Decision**: `bering schema format` uses `hclwrite` syntax-tree formatting to
normalise indentation, spacing and attribute alignment while preserving
comments and object order; it is idempotent and never semantically rewrites
files. `bering schema inspect` uses a canonical IR renderer that emits blocks
in a stable order (schemas, then objects sorted by kind/name, attributes in
language-spec order) with no comments or build metadata. Both produce
Bering HCL v1; parser/formatter round-trips are tested separately from
inspection round-trips.

**Rationale**: Comment preservation is impossible if formatting regenerates
from the semantic model; inspection output must be deterministic and sorted.
Separating the two writers avoids conflicting requirements.

**Alternatives considered**: one renderer for both (would drop comments);
sorting objects during `format` (surprising, comment migration risks).

## 🧩 Engine Boundary and Core Model

### 🔌 R-5 — Registry, operation contracts and capability traits

**Decision**: `pkg/engine` provides a registry keyed by engine name with
duplicate/invalid-name rejection, connection scheme mapping, file suffix
metadata and optional operation interfaces: `Inspector`, `Differ`, `Planner`
and `Applier`. Engines register HCL block decoders and dialect metadata with
the registry. Stage 1's PostgreSQL engine implements `Inspector` and declares
capability traits (`transactional`, `asynchronous`, `eventually_consistent`,
`retry_safe`, `inspect_complete`, `destructive_changes`) as metadata;
unimplemented operations return an actionable unsupported-operation error.
`command/` dispatches through the registry and contains no SQL/table logic.

**Rationale**: Optional operation interfaces keep Stage 1 from forcing no-op
diff/plan/apply stubs while fixing contracts for Stage 2. Capability traits
carry forward the future-directions constraint for brokers without
implementing them now.

**Alternatives considered**: one fat interface requiring all methods now
(noisy stubs, harder non-SQL engines); free-form function globals (harder to
test and extend).

### 🧱 R-6 — Core versus relational layers

**Decision**: `pkg/schema` holds engine-neutral containers, addresses,
diagnostics and object contracts. `pkg/relational` holds shared relational
objects (schema, table, column, type reference, constraints, index, sequence,
extension, enum type). `engines/postgres` maps its dialect blocks to and from
the relational model and owns PostgreSQL-specific inspection and rendering.
No PostgreSQL identifiers, SQL strings or pgx types appear in `pkg/schema`,
`pkg/engine`, `pkg/hcl` or `command/`.

**Rationale**: Satisfies the engine-neutral core and makes future MariaDB and
SQLite reuse plausible without guessing a universal model now.

**Alternatives considered**: PostgreSQL structs everywhere (blocks future
engines and cross-engine portability); fully generic maps only (loses type
safety and validation).

### 🧾 R-7 — Object addresses and references

**Decision**: Every object has a stable, kind-prefixed address such as
`schema.public`, `table.users`, `column.id` within table scope and
`schema.public.table.users` where cross-schema resolution is required.
References in expressions are resolved against the document/directory scope
and must target a compatible kind; unresolved or duplicate references are
errors. The address grammar is generic (`kind` + name parts) and is defined in
the HCL language contract, reserving room for future module qualification.

**Rationale**: Stable identity is needed for validation, canonical ordering
and future composition/cross-engine work; generic kind-prefixed addresses do
not assume SQL tables in the core.

**Alternatives considered**: raw name strings (ambiguity, poor diagnostics);
file-path-relative references (break under composition).

## 🐘 PostgreSQL Inspection and Types

### 🔎 R-8 — Read-only catalog inspection with pgx/v5

**Decision**: Inspect through `pgx/v5` using only `SELECT` queries against
`pg_catalog` and read-only session settings. Use explicit catalog joins to
collect schemas, relations, columns, types, defaults, identity/serial markers,
comments, constraints, indexes, sequences and extensions; use
`format_type(atttypid, atttypmod)` under a deterministic `search_path` as the
authoritative type display and parse it with the generic type grammar.
Database connections are opened per invocation and never used to write.

**Rationale**: Pure-Go pgx supports FreeBSD and Windows without cgo. Catalog
joins avoid parsing DDL text and work for inspect-only workflows. Controlled
`search_path` prevents session differences from changing canonical output.

**Alternatives considered**: parsing `pg_dump` output (fragile, loses catalog
metadata); information_schema only (insufficient for indexes, extensions,
ownership and types).

### 🧬 R-9 — Generic type model and PostGIS

**Decision**: The type parser/model handles schema-qualified or unqualified
names, multi-word built-ins, quoted identifiers, typmods with arbitrary
nested tokens (including `geometry(PointZ, 4326)`), arrays and
multi-dimensional arrays. No extension type is hard-coded. Extension-owned
types, functions and operators are ordinary type references in columns and
indexes but never emitted as managed objects. PostGIS spatial indexes retain
access method (`gist`) and operator class metadata.

**Rationale**: Satisfies `FR-109`/`SC-103` and future extension support.

**Alternatives considered**: hard-coding PostGIS types (unmaintainable);
string pass-through without parsing (fails validation and future canonical
diffing).

### 🧪 R-10 — Serial, identity, sequence and extension ownership

**Decision**: Detect serial-origin columns from owned sequences plus
`nextval` defaults and represent them canonically as `serial`/`smallserial`/
`bigserial`, omitting their implicit sequence from managed sequence output.
Explicit sequences are emitted as `sequence` blocks with type, options and
ownership. Identity columns carry identity kind and options. Extensions come
from `pg_extension`; extension member objects are excluded via `pg_depend`
(`deptype = 'e'`). In Stage 1 extensions are inspected and validated in HCL,
not created or dropped.

**Rationale**: Round-trips must not duplicate serial sequences or emit
extension-owned functions/types as driftable schema. This matches PostgreSQL
catalog reality while keeping HCL readable.

**Alternatives considered**: always emitting explicit sequences plus defaults
(verbose and changes user-intended serial declarations); including
extension-owned objects (hundreds of noisy/unsafe objects).

### 🛑 R-11 — Unsupported objects fail closed

**Decision**: During inspection, detect schema-scoped managed objects outside
Stage 1 support and fail with an actionable error listing them: views,
materialised views, foreign tables, partitioned tables/partitions, triggers,
policies, row-level security enabled/forced tables, user functions/procedures
(not extension-owned), standalone domains, composite/range types and other
unsupported relation kinds. System schemas (`pg_catalog`, `information_schema`,
`pg_toast`, temporary schemas) are excluded from user schema state. Supported
objects remain unaffected by extension-owned members.

**Rationale**: Silently omitting unsupported objects would emit lossy HCL that
could later drop them. Failing closed is safer and testable.

**Alternatives considered**: warning-and-continue (lossy, unsafe);
auto-managing unsupported objects (out of Stage 1 scope).

## 🖥️ CLI, Cross-Platform and Verification

### 🧰 R-12 — Fluent CLI contract and redaction

**Decision**: Expose `bering schema inspect` and `bering schema format`
(full word; never `fmt`) with long, unabbreviated flags and a shared output
contract. `format` takes optional files/directories (default `.`), supports
`--check` and repeatable `--var name=value`; `inspect` requires `--url` and
optional `--output`. Exit code 0 means success and non-zero means failure;
errors go to stderr, normal output to stdout. Diagnostics are source-located
and sorted deterministically. All URLs/error output run through a redactor
that strips userinfo and secret-like query values.

**Rationale**: Matches `FR-106`, `FR-111` and `SC-102`, supports shell use in
CI and keeps secrets out of logs.

**Alternatives considered**: short aliases such as `fmt` (rejected by
requirement); unstructured error text (hard to verify).

### 🚀 R-13 — Cross-platform verification shares one fixture corpus

**Decision**: Unit tests and fixture checks run on FreeBSD VM and Windows CI;
cross-builds cover FreeBSD, Windows, Linux and macOS. PostgreSQL/PostGIS
integration tests run against pinned service containers on Linux CI and are
opt-in locally via `BERING_TEST_DATABASE_URL` and
`BERING_TEST_POSTGIS_URL`; tests skip clearly when unset. CRLF/LF fixtures and
Windows path handling are part of the fixture corpus.

**Rationale**: Proves byte-identical output across platforms without
requiring Docker or PostGIS on developer hosts, satisfying the FreeBSD-first
and Windows-supported constraints.

**Alternatives considered**: running PostGIS inside FreeBSD/Windows CI only
(slow and brittle); one OS only (does not satisfy platform requirements).

### 🧪 R-14 — Coverage, fixtures and documentation gates

**Decision**: Maintain 100% per-package statement coverage using fakes for
engine/connection seams; golden fixtures carry provenance under owning
`testdata/` directories and use fixed inputs; generated `docs/cli-reference.md`
is refreshed with `make docs` when commands change. Integration harness code
in `internal/testdb` is covered by unit tests for URL/env gating and exercised
in CI.

**Rationale**: Satisfies the constitution and Stage 1 evidence requirements
without special exemptions beyond main packages/generated code.

**Alternatives considered**: coverage exclusions for adapters (not allowed by
constitution); network-dependent unit tests (brittle).

## ❓ Resolved Unknowns

All technical context unknowns are resolved by R-1–R-14. Remaining choices
such as the exact curated function table, pinned container tags, future
provider protocol and Stage 2 diff/plan/apply semantics are recorded as
implementation tasks or future directions, not blockers for this plan.
