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

## 📚 Further Reading

- [BRD.md](./BRD.md)
- [GLOSSARY.md](./GLOSSARY.md)
- [DEVELOPMENT.md](./DEVELOPMENT.md)
