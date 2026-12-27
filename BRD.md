# 📋 Business Requirements

## 🚧 Status and Scope of This Document

`BRD.md` records intended outcomes, Stage scope, requirements and acceptance
criteria. It does not prove a capability exists; verified behaviour is recorded
in `ARCHITECTURE.md` and specifications under `specs/`.

## 🎯 Intended Outcome

Bering makes database schemas declarative, reviewable and migration-friendly.
Operators define schemas in HCL, inspect live databases, diff desired and
actual state, and generate safe, reproducible migrations. PostgreSQL is the
first engine; the architecture allows community-contributed engines and later
MariaDB, SQLite, ScyllaDB and Redis support.

## 🗺️ Staged Delivery

Delivery increments are **Stages**. Each Stage has a milestone
`Stage N — <name>` and one or more partition epics. Spec Kit's internal
"Phase" vocabulary is reserved for plan/task structure inside a feature and is
never used for delivery scope.

### 🧱 Stage 1 — PostgreSQL Declarative Core and HCL

**Outcome**: schema authors can write PostgreSQL schemas in Bering HCL,
inspect an existing PostgreSQL database into canonical HCL, and validate
schemas on FreeBSD and Windows.

- **FR-101**: The CLI MUST load schema directories containing `.hcl` and
  `.pg.hcl` files written in Bering HCL v1. The PostgreSQL dialect's core
  blocks are `schema`, `table`, `column`, `primary_key`, `index`,
  `foreign_key` and `check`; block vocabularies are registered by engines so
  SQL concepts stay out of the HCL core.
- **FR-102**: The HCL loader MUST support input variables, `locals`,
  `for_each`, expressions and source-located diagnostics.
- **FR-103**: The core MUST expose a registered engine boundary with inspect,
  diff, plan and apply contracts; no table or SQL concept belongs in the CLI.
- **FR-104**: The PostgreSQL engine MUST inspect schemas, tables, columns
  (all PostgreSQL built-in types, arrays, enums and extension-provided types),
  defaults, nullability, identity/serial, comments, primary keys, foreign
  keys, unique/check constraints and indexes including access methods and
  operator classes.
- **FR-105**: `bering schema inspect` MUST render inspected state as canonical,
  deterministic HCL, suitable for round-trip inspection.
- **FR-106**: `bering schema format` MUST format and validate HCL with
  actionable diagnostics. CLI commands and flags MUST use descriptive full
  words rather than abbreviations (for example `format`, not `fmt`).
- **FR-107**: The binary MUST build and run on FreeBSD (`amd64`, `arm64`) and
  Windows (`amd64`, `arm64`), with Linux and macOS supported.
- **FR-108**: The PostgreSQL engine MUST inspect, render and validate sequences
  and extensions, including ownership/schema placement and extension versions.
  Extension-owned member objects MUST be excluded from managed schema state;
  only the extension declaration itself is managed.
- **FR-109**: The schema type model MUST support all PostgreSQL built-in types
  and extension-provided types generically, preserving schema qualification,
  type modifiers (for example `geometry(PointZ, 4326)`) and array dimensions
  for canonical rendering, diffing and SQL generation.
- **FR-110**: Bering HCL v1 MUST have an independently authored, reviewed
  language specification covering grammar, block vocabulary, type syntax,
  references, expressions, source-located diagnostics, canonical formatting
  and versioning rules. It MUST keep familiar schema-as-code building blocks
  while allowing Bering-specific improvements such as lifecycle hints and
  metadata annotations.
- **FR-111**: The language and tooling MUST prioritise ergonomics: consistent
  naming, low repetition, clear references, predictable canonical formatting
  and high-quality source-located diagnostics designed together. Commands and
  flags MUST use fluent, descriptive full words rather than abbreviations.
- **SC-101**: A representative PostgreSQL schema covering Stage 1 objects
  round-trips through inspect → HCL → inspect without semantic loss.
- **SC-102**: The schema fixtures parse and render deterministically across
  repeated runs and platforms.
- **SC-103**: A PostGIS schema with `geometry` and `geography` columns using
  SRID and Z/M modifiers, arrays of extension types and a GiST spatial index
  round-trips through inspect → HCL → inspect on PostgreSQL with PostGIS
  installed.
- **SC-104**: The Bering HCL v1 specification and golden fixtures cover the
  Stage 1 grammar, diagnostics and canonical formatting.

Out of scope for Stage 1 (planned for later Stages): applying schema changes,
versioned migrations, other engines, views and materialised views, functions
and procedures, triggers and event triggers, partitions, foreign tables and
servers, domains and composite/range types, row-level security and policies,
roles/permissions, declarative data blocks and direct management of
extension-owned member objects.

### 🧱 Stage 2 — Declarative Diff, Plan and Apply

**Outcome**: `bering schema diff|plan|apply` reconcile live PostgreSQL
databases with HCL state safely.

- **FR-201**: Compare inspected and desired schemas into an ordered,
  reviewable diff.
- **FR-202**: Plan SQL statements with dependency ordering (including
  extensions before objects that depend on extension-provided types),
  transactional awareness and safe identifier quoting.
- **FR-203**: Apply plans with explicit confirmation for destructive changes
  and a non-interactive flag for CI.
- **FR-204**: Support an optional dev database URL for normalisation.
- **SC-201**: A seeded database converges to a target schema and re-planning
  produces an empty diff.
- **SC-202**: A PostGIS schema with extensions, spatial columns and spatial
  indexes converges on a PostGIS-enabled PostgreSQL database and re-plans
  cleanly.

### 🧱 Stage 3 — Advanced PostgreSQL Objects

**Outcome**: Bering HCL, inspection, diff, plan and apply cover the full set of
PostgreSQL schema objects needed for production databases.

- **FR-301**: Views and materialised views, including definitions, column
  types, dependencies, comments and check options.
- **FR-302**: Functions, procedures, triggers and event triggers.
- **FR-303**: Table partitioning (declarative parent/child partitions) and
  foreign tables/servers.
- **FR-304**: Domains, composite types and range types.
- **FR-305**: Row-level security, policies and policy roles/commands.
- **FR-306**: Roles, users, grants, permissions and default privileges.
- **FR-307**: Declarative data blocks for seed/reference rows (insert, upsert
  and synchronise modes with explicit key handling).
- **SC-301**: A representative advanced PostgreSQL schema round-trips through
  inspect → HCL → inspect and produces safe, reviewable plans.

### 🧱 Stage 4 — Versioned Migrations and Linting

**Outcome**: teams generate, validate and apply versioned migration
directories.

- **FR-401**: `bering migrate diff|apply|status|validate` with checksums
  insensitive to line endings.
- **FR-402**: Pluggable lint rules for destructive changes, locking and
  rewrites.
- **FR-403**: Drift detection with non-zero exit status and machine-readable
  output.
- **SC-401**: A migration directory applies cleanly on FreeBSD and Windows
  against PostgreSQL.

### 🧱 Stage 5 — CI Integrations

**Outcome**: first-class GitHub Actions and other CI usage.

- **FR-501**: Official GitHub Action wrapper, GitLab CI component and generic
  container/pre-commit recipes.
- **FR-502**: FreeBSD and Windows CI jobs run unit and PostgreSQL integration
  tests.

### 🧱 Stage 6 — Engine SDK and Additional Engines

**Outcome**: community and first-party engines are added without changing the
command layer.

- **FR-601**: Public engine SDK, documentation and example engine.
- **FR-602**: MariaDB and SQLite engines.

### 🧱 Stage 7 — Non-relational Engines

**Outcome**: engine-native HCL blocks for ScyllaDB (CQL-shaped tables) and
Redis (ACL users, functions, key-pattern contracts). Requirements are defined
when the Stage is specified.

## 🔭 Future Directions

The capabilities below are **not Stage requirements yet** and do not carry
requirement IDs. Each must be promoted into a new Stage through a reviewed
specification before implementation. They are recorded so earlier Stages stay
open to them.

- **Fleet-wide convergence**: one shared schema definition converging multiple
  target databases on the same or different servers, with per-target plans,
  drift reports, target groups and safe partial-failure handling. Bering
  reconciles each target to declared state; it is not database-to-database
  copying and has no distributed transaction.
- **Composable schema modules**: reusable shared components included by
  multiple targets that otherwise have different schemas, with target-local
  objects, explicit overrides, stable object identity and collision/reference
  validation. Versioned or parameterised module registries come later.
- **Portable cross-engine objects**: a logical portable subset bound to
  different engines (for example PostgreSQL and MariaDB) through capability
  and type-mapping rules, with explicit rejection of unsupported constructs
  instead of silent degradation. Engine-native dialects remain first-class;
  compatibility linting explains portability limits.
- **Streaming and message broker engines**: engine-native declarative support
  for durable streams and brokers such as JetStream and RabbitMQ, with
  capability-aware contracts for non-transactional, asynchronous, eventually
  consistent and retry-safe operations. A unified plan can eventually cover
  database and messaging topology.
- **Advanced schema evolution**: expand/contract sequencing, rename/refactor
  intent, data-aware staged migrations and contract-aware checks against
  consumer/API expectations, building on the Stage 4 lint foundation.
- **Design boundary**: synchronisation means convergence of declared schema
  and objects, not row-level data replication or CDC; declarative seed data in
  Stage 3 remains limited to managed lookup/reference rows.

### 🚫 Out of Scope

A daemon, GUI, paid proprietary feature tiers, copying third-party code or
documentation, Kubernetes operators and in-cluster controllers (not a
FreeBSD-native runtime target), host root operations, row-level replication
and CDC, and `cgo` dependencies.

## 🧪 Non-Functional Requirements

- **NFR-101**: Pure-Go release build (`CGO_ENABLED=0`); no mandatory runtime
  dependency.
- **NFR-102**: 100% statement coverage per included package, golden fixtures
  and real PostgreSQL integration tests.
- **NFR-103**: Deterministic output and independent clean-room design; no
  copied third-party code or prose.
- **NFR-104**: BSD-3-Clause project licence with recorded dependency licences.

## 📚 Documentation, Security and Traceability

- **NFR-105**: User and architecture documentation stay current with verified
  behaviour; generated CLI reference is not hand-edited.
- **NFR-106**: Secrets and connection strings must never appear in logs,
  fixtures or generated files.
- **NFR-107**: Requirements use Stage-scoped IDs (`FR-<S><NN>`); every task
  and ticket cites them.

## 📝 Requirements Process

New requirements are added to the current Stage in `BRD.md` through maintainer
review before implementation. Later-Stage work is not pulled forward without a
reviewed specification.
