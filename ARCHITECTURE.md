# 🏗️ Architecture

## 🎯 Purpose and Status

This document describes the implemented structure and the planned
architecture. As-built notes record only verified behaviour; planned sections
are design intent for reviewed specifications.

### 🧭 Stage 1 As Built (PostgreSQL Declarative Core and HCL)

- `main.go` composes the built-in PostgreSQL engine through the public
  `pkg/engine` registry boundary and invokes the thin CLI in `command/`.
- `command/` exposes `bering version`, `bering schema format` and
  `bering schema inspect`. Handlers resolve engines by URL scheme or file
  suffix and call engine contracts for decoding, validation, inspection and
  canonical rendering; they import no PostgreSQL engine or `pgx` code.
- `pkg/schema/` owns engine-neutral object addresses, generic containers and
  deterministic diagnostics.
- `pkg/engine/` owns descriptor validation, duplicate detection, capability
  traits, inspect/diff/plan/apply contracts, optional schema-validation and
  database-rendering hooks, and typed unsupported-operation errors.
- `pkg/hcl/` implements Bering HCL v1 parsing, loading, variables, `locals`,
  `for_each`, expressions, references, diagnostics, comment-preserving
  formatting and the deterministic relational canonical writer.
- `pkg/relational/` holds the shared relational object model, validation and
  generic type parser for SQL engines.
- `pkg/redact/` removes URL credentials and secret query/assignment values
  from diagnostics and errors.
- `engines/postgres/` owns PostgreSQL block decoders, read-only catalog
  inspection through `pgx/v5`, generic built-in/array/extension type handling,
  sequences, extensions, PostGIS spatial types/indexes, fail-closed
  unsupported-object detection, validation and canonical rendering.
- `internal/testdb/` gates PostgreSQL and PostGIS integration tests through
  environment variables. CI runs those tests against PostgreSQL 16 and
  PostGIS 16 services, cross-builds supported platforms, runs FreeBSD VM and
  Windows smoke checks, and enforces 100% per-package statement coverage.
- `docs/bering-hcl-v1.md` is the independently reviewed language
  specification; `docs/cli-reference.md` and man pages are generated from the
  Cobra tree by `internal/docgen`.

## 🧩 Current Structure

```text
.
├── main.go                    # entry point; registers PostgreSQL and runs CLI
├── command/                   # thin Cobra commands and engine dispatch
├── pkg/schema/                # object graph, addresses, diagnostics
├── pkg/engine/                # registry, contracts, capabilities, dispatch
├── pkg/hcl/                   # Bering HCL v1 load/eval/refs/format/writer
├── pkg/relational/            # shared relational model and type parser
├── pkg/redact/                # credential and secret redaction
├── engines/postgres/          # PostgreSQL dialect, catalog inspection
├── internal/docgen/           # CLI reference and man page generator
├── internal/testdb/           # integration database environment harness
├── cmd/bering-docgen/         # docgen entry point
├── scripts/                   # build, install, smoke and quality checks
├── docs/                      # user-facing documentation (GitHub Pages)
├── specs/                     # reviewed feature specifications (Spec Kit)
├── .specify/                  # Spec Kit managed assets and project config
├── .opencode/                 # agent commands and project skills
└── .github/, .forgejo/        # CI workflows, templates and automation
```

## 🗺️ Planned Architecture

```text
pkg/migrate/                   migration directories, checksums, lint framework
engines/{mariadb,sqlite}/      later relational engines
engines/{scylladb,redis}/      later non-relational engines
```

### 🧱 Layering

- **Core** owns object addressing, generic containers, diagnostics and the
  engine registry without depending on relational objects or SQL.
- **Bering HCL v1** is an independently specified language: familiar
  schema-as-code blocks (`schema`, `table`, `column`, ...) for relational
  dialects, engine-registered block vocabularies, Bering-specific lifecycle
  hints and metadata annotations, canonical formatting and source-located
  diagnostics. The loader, evaluator and diagnostics are engine-neutral; the
  canonical relational writer consumes `pkg/relational`.
- **Relational layer** owns shared relational objects, validation and generic
  type parsing; SQL engines and the canonical relational writer share it.
- **Engines** own their HCL block vocabulary, inspection, validation,
  rendering, diff, plan, apply and lint hooks.
- **CLI** depends on engine contracts and engine-neutral packages only. No
  `table`, `column`, PostgreSQL implementation or SQL string appears in the
  command package.
- **Non-relational engines** later use engine-native blocks (for example
  ScyllaDB CQL-shaped `table`, Redis ACL/functions/key patterns).

### 🧭 Future Directions and Design Constraints

These capabilities are **not Stage 1 or MVP scope**. They are recorded so
current language, engine and CLI decisions leave room for them and so later
specifications can promote them into Stages with reviewed requirements.

#### 🌐 Fleet-Wide Multi-Target Convergence

- A project (`bering.hcl`) can define named targets and target groups, each with
  an engine, connection/secret reference and schema source. One shared schema
  definition can converge several databases on the same or different servers.
- Multi-target plans/applies report per-target drift, ordering, idempotent
  retries and partial failures. There is no distributed transaction: targets
  converge independently toward the shared desired state and retry safely.
- Bering reconciles each target against declared state rather than copying
  database-to-database; drift detection reports every target that diverged.

#### 🧩 Composable Schema Modules

- Shared tables and objects can live in reusable modules/components included by
  multiple targets, alongside target-local objects and explicit overrides.
- Object identity and addressing must stay stable across files and composition
  boundaries, with validation for collisions, unresolved references and
  cross-target dependencies.
- Local filesystem modules come first; versioned or parameterised module
  registries are a later option.

#### 🌉 Portable Cross-Engine Objects

- A logical, portable subset of objects can be declared once and bound to
  different engines (for example PostgreSQL and MariaDB), while engine-native
  dialects remain first-class.
- Each engine exposes capability and type-mapping descriptors. Planning lowers
  logical objects to native types/SQL or **rejects unsupported constructs
  explicitly** — never silently degrades or produces lossy migrations.
- Compatibility linting explains why a shared object is not portable and
  suggests an engine-specific binding.
- This reinforces the separation between the core logical model and
  engine-owned physical models; the core must never assume PostgreSQL.

#### 📨 Streaming and Message Broker Engines

- Durable streams and message brokers (for example JetStream and RabbitMQ) can
  become engines with engine-native HCL blocks (streams/consumers/subjects,
  vhosts/exchanges/queues/bindings) and dedicated file suffixes.
- Engine contracts must tolerate non-transactional, asynchronous and
  eventually consistent operations, including capability flags for atomic,
  asynchronous, eventual and retry-safe behaviour.
- A single project plan can eventually cover database and messaging topology
  together; broker support is not required in Stage 1.

#### 🔁 Schema Evolution and Contracts

- Advanced evolution support builds on Stage 4 linting: expand/contract
  sequencing, lock/rewrite awareness, rename/refactor intent (`rename_from`)
  and data-aware staged migrations.
- Contract-aware checks can flag breaking changes against consumer/API
  contracts before apply.
- Declarative seed/reference data (Stage 3 `FR-307`) is limited to managed
  lookup data. Row-level replication and CDC between databases remain out of
  scope; synchronisation means convergence of declared schema/objects, not
  data replication.

#### 🧱 Constraints to Preserve Now

- Keep the core engine-neutral: no table, column, SQL or database-URL concepts
  in `pkg/schema`, HCL core or the CLI.
- Use generic target/endpoint terminology in project configuration; a target
  may be a database, broker or future engine endpoint.
- Model the object graph so stable identity, composition and generic
  addressing can be added without breaking Bering HCL v1.
- Keep logical objects separate from engine-owned physical types, SQL and
  capabilities; engine contracts carry operation capability flags.
- Treat reconciliation as convergent desired-state management, not replication
  or distributed transaction orchestration.

### 🧪 Testing Strategy

- Unit tests with fake engines and static import-boundary checks; 100%
  per-package statement coverage gate.
- Golden HCL and type fixtures under package `testdata/` directories with
  provenance.
- PostgreSQL and PostGIS integration tests gated by environment variables in
  CI service containers for round-trip and fail-closed verification.
- FreeBSD VM runtime checks as the primary platform gate; Windows build and
  test jobs; Linux/macOS cross-build support.
- Stage 1 exit validation results are recorded in
  [evidence.md](./specs/001-pg-declarative-core/evidence.md).

## 🔭 Open Decisions

- Syntax and semantics for lifecycle hints (renames, destructive-change
  protection) and object metadata annotations.
- PostgreSQL diff, plan and apply ordering, confirmation and capability-aware
  planning semantics for Stage 2.
- Dev-database strategy without requiring Docker in the core.
- Migration checksum canonicalisation details.
- Public engine SDK shape once a second relational engine is specified.
- Stage 3 apply semantics for data blocks, security objects, triggers and
  partitioning.
- Project configuration schema for future multi-target groups, module
  composition and generic endpoint references.
- Portable cross-engine object subset, type mapping and capability descriptor
  model.
- Broker engine traits (non-transactional, asynchronous, eventually consistent
  and retry-safe operations) and their effect on plan/apply contracts.

## 📚 Further Reading

- [BRD.md](./BRD.md)
- [GLOSSARY.md](./GLOSSARY.md)
- [DEVELOPMENT.md](./DEVELOPMENT.md)
- [Bering HCL v1 specification](./docs/bering-hcl-v1.md)
- [CLI reference](./docs/cli-reference.md)
- [Stage 1 quickstart](./specs/001-pg-declarative-core/quickstart.md)
- [Stage 1 exit evidence](./specs/001-pg-declarative-core/evidence.md)
- [Third-party notices](./THIRD_PARTY_NOTICES.md)
