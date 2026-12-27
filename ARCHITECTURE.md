# 🏗️ Architecture

## 🎯 Purpose and Status

This document describes the current implemented structure and the planned
architecture. As-built notes record only verified behaviour; planned sections
are design intent for reviewed specifications.

### 🧭 Stage 0 As Built (Bootstrap, `BRNG-000`)

The repository currently contains the project process foundation, quality
tooling and a minimal CLI:

- `main.go` and `command/` expose `bering` and `bering version` using Cobra.
- `internal/docgen` renders `docs/cli-reference.md` and man pages from the
  Cobra command tree.
- `scripts/quality-checks/` enforces formatting, documentation links, YAML
  extensions, file lengths, inline-program hygiene, platform cross-builds,
  coverage and pull-request rules.
- `pkg/schema`, `pkg/engine`, `pkg/hcl`, `pkg/migrate`, `pkg/relational` and
  `engines/postgres` do **not** exist yet; they belong to Stage 1 and later.

## 🧩 Current Structure

```text
.
├── main.go                    # entry point; excluded from coverage gate
├── command/                   # thin Cobra command layer
├── internal/docgen/           # CLI reference and man page generator
├── cmd/bering-docgen/         # docgen entry point
├── scripts/                   # build, install and quality checks
├── docs/                      # user-facing documentation (GitHub Pages)
├── specs/                     # reviewed feature specifications (Spec Kit)
├── .specify/                  # Spec Kit managed assets and project config
├── .opencode/                 # agent commands and project skills
└── .github/, .forgejo/        # CI workflows, templates and automation
```

## 🗺️ Planned Architecture

```text
command/                       thin CLI: parse, validate, delegate, render
pkg/schema/                    generic object graph; no table/SQL assumptions
pkg/engine/                    engine registration and diff/plan/apply contracts
pkg/hcl/                       HCL loading, evaluation, block decoders, diagnostics
pkg/relational/                shared relational helpers for SQL engines
pkg/migrate/                   migration directories, checksums, lint framework
engines/postgres/              PostgreSQL driver, IR, inspector, DDL planner
engines/{mariadb,sqlite}/       later relational engines
engines/{scylladb,redis}/       later non-relational engines
```

### 🧱 Layering

- **Core** owns object addressing, generic containers and the engine registry.
- **Bering HCL v1** is an independently specified language: familiar
  schema-as-code blocks (`schema`, `table`, `column`, ...) for relational
  dialects, engine-registered block vocabularies, Bering-specific lifecycle
  hints and metadata annotations, canonical formatting and source-located
  diagnostics. It is documented by its own language specification and golden
  fixtures, not defined by compatibility with another tool.
- **Relational layer** owns relational objects and SQL quoting/ordering; SQL
  engines share it without the core depending on it.
- **Engines** own their HCL block vocabulary, inspection, diff, plan, apply
  and lint hooks.
- **CLI** depends on engine contracts only. No `table`, `column` or SQL string
  appears in the command package.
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

- Unit tests with fake engines; 100% per-package statement coverage gate.
- Golden HCL and SQL fixtures under `testdata/` with provenance.
- PostgreSQL integration tests in CI containers, including a PostGIS-enabled
  PostgreSQL service for extension and spatial-type round-trip tests.
- FreeBSD VM runtime checks as the primary platform gate; Windows build and
  test jobs; Linux/macOS support.

## 🔭 Open Decisions

- Bering HCL v1 language specification, block vocabulary and conformance
  fixture corpus, including Stage 1 sequences/extensions and Stage 3 advanced
  PostgreSQL objects.
- Syntax and semantics for lifecycle hints (renames, destructive-change
  protection) and object metadata annotations.
- Dev-database strategy without requiring Docker in the core.
- Migration checksum canonicalisation details.
- Public engine SDK shape once a second relational engine is specified.
- Stage 3 apply semantics for data blocks, security objects, triggers and
  partitioning.
- Generic extension-type representation details (qualified names, typmods and
  arrays) and exclusion of extension-owned member objects.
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
