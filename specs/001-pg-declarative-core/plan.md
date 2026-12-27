# 🗺️ Implementation Plan: Stage 1 — PostgreSQL Declarative Core and HCL

**Branch**: `brng-014/stage-1-plan` | **Date**: 27 December 2026 | **Spec**:
[spec.md](./spec.md)

**Input**: Feature specification from `specs/001-pg-declarative-core/spec.md`

## 📝 Summary

Stage 1 delivers Bering HCL v1, the engine boundary and the first real engine:
PostgreSQL. Users can validate and canonically format schema directories and
inspect a live PostgreSQL database into deterministic Bering HCL, including
sequences, extensions, generic built-in/extension-provided types and PostGIS
spatial columns and indexes. The release binary stays pure Go, FreeBSD-first
and Windows-supported.

The technical approach:

- a generic, engine-neutral object graph in `pkg/schema` and a shared
  relational model in `pkg/relational`;
- Bering HCL v1 loading, evaluation, block registration, references,
  diagnostics and comment-preserving formatting in `pkg/hcl`, built on
  HashiCorp HCL v2 and `go-cty`;
- a registered engine boundary with operation contracts and capability traits
  in `pkg/engine`, with thin command handlers that contain no SQL or table
  concepts;
- a PostgreSQL engine in `engines/postgres` using pure-Go `pgx/v5` for
  read-only catalog inspection, generic type parsing and canonical rendering;
- golden fixtures, unit tests with fakes, 100% per-package coverage, real
  PostgreSQL/PostGIS integration tests and FreeBSD/Windows verification.

Stage 1 implements inspection, validation and formatting only. Diff, plan and
apply contracts exist at the boundary; their implementations are Stage 2.

## 🧰 Technical Context

**Language/Version**: Go 1.26.5 as declared in `go.mod`. Release builds use
`CGO_ENABLED=0`; tests enable cgo for `-race`.

**Primary Dependencies**: standard library; existing `github.com/spf13/cobra`
v1.10.2; new `github.com/hashicorp/hcl/v2` (MPL-2.0) for HCL parsing and
`hclwrite` formatting; `github.com/zclconf/go-cty` (MIT, pulled by HCL) for
values, typing and functions; `github.com/jackc/pgx/v5` (MIT) for pure-Go
PostgreSQL connections and catalog queries. No database drivers with cgo.

**Storage**: local schema files only. Bering persists no state file in Stage 1
and performs only read-only catalog queries against PostgreSQL.

**Testing**: `go test -race`, 100% statement coverage per included package,
golden HCL/diagnostic/type fixtures under owning `testdata/` directories,
a fake engine conformance suite, and PostgreSQL/PostGIS integration tests
against pinned CI service containers. FreeBSD VM smoke checks and Windows
build/test jobs in CI.

**Target Platform**: FreeBSD (`amd64`, `arm64`) as the primary release and
verification target; Windows (`amd64`, `arm64`) supported; Linux and macOS
supported. No Docker, Python, root or daemon is required by the binary.

**Project Type**: single Go CLI with reusable library packages (`pkg/...`,
`engines/postgres`) and thin Cobra commands in `command/`.

**Performance Goals**: deterministic outputs and interactive response for
typical schema directories and catalogs (hundreds of tables). No hard latency
SLA is set for Stage 1; catalog inspection scales linearly in inspected
objects and issues bounded queries per object class.

**Constraints**: British English prose with emoji headings; 100% package
coverage (main packages/generated code excluded); 400-line functional Go and
script files, 800-line test files; scripts in files, single-line workflow and
Makefile commands; fluent unabbreviated CLI commands (`format`, not `fmt`);
no third-party code copied; credential redaction; fail-closed inspection;
BSD-3-Clause licence with MPL-2.0 `hcl/v2` recorded as a dependency.

**Scale/Scope**: schema directories with multiple `.hcl`/`.pg.hcl` files and
multiple PostgreSQL schemas; PostgreSQL only in Stage 1; no apply/migrations,
other engines, broker engines, remote modules or data sources.

## 🏛️ Constitution Check

*Gate: satisfied before Phase 0 research; re-checked after Phase 1 design.*

| Principle | Result |
| :--- | :--- |
| **I. Migration Safety First** | Inspection is read-only and fails closed on unsupported managed objects (FR-104, FR-105); URLs and credentials are redacted; formatting validates before rewriting and never partially rewrites on error (FR-106). |
| **II. Every Engine Interaction Behind a Testable Seam** | `pkg/engine` defines the registered boundary and optional operation contracts; `command/` contains no SQL/table concepts; fake engines prove dispatch and duplicate-registration failures (FR-103). |
| **III. Evidence Over Assertion** | Unit tests with fakes, golden fixtures, real PostgreSQL/PostGIS integration tests, FreeBSD VM and Windows CI checks; 100% per-package coverage gate; PostGIS round-trip evidence (SC-101–SC-104). |
| **IV. Specification Before Implementation** | Implementation follows the reviewed Stage 1 specification; this plan and `tasks.md` precede code; diff/plan/apply runtime remains Stage 2. |
| **V. Deterministic and Reversible Output** | Stable ordering and formatting with no timestamps/build metadata, idempotent formatter, no state file, deterministic diagnostics ordering (FR-105, FR-106, SC-102). |
| **VI. Extensible and Platform-Aware Design** | Engine-owned block vocabularies, generic type model for extension types, SQL-free core; pure-Go FreeBSD-first and Windows-supported build (FR-101, FR-103, FR-107, FR-109). |
| **VII. Independent, Clean-Room Design and Licensing** | Bering HCL v1 is independently specified with its own grammar and fixtures; no third-party code/prose copied; MPL-2.0 `hcl/v2` kept at the dependency boundary and recorded (FR-110, NFR-103, NFR-104). |
| **VIII. Scripts and Programs Live in Files** | Any new scripts live under `scripts/`; workflows and Makefile invoke them by single-line commands; test fixtures live under `testdata/`. |
| **IX. No Ticket, No Work** | Work is tracked by `BRNG-014` and child tickets under Stage 1 epics; no reuse of `BRNG-000`. |
| **X. Stages, Epics and Traceable Tasks** | Work is Stage 1; tasks reference `FR-101`–`FR-111`/`SC-101`–`SC-104`; Docker/PostGIS tests use Stage 1 requirements only. |
| **XI. Verification Proportional to Change** | Docs-only changes skip runtime suites; language, engine, CLI, type and inspection changes run unit, golden, integration, coverage and platform checks. |

No principle is violated; no complexity exception is required.

## 📁 Project Structure

### 📚 Documentation (this feature)

```text
specs/001-pg-declarative-core/
├── spec.md                  # reviewed feature specification
├── plan.md                  # this file
├── research.md              # Phase 0 decisions and rationale
├── data-model.md            # entities, fields and validation rules
├── contracts/               # CLI, engine, HCL and inspection contracts
├── quickstart.md            # end-to-end validation guide
├── checklists/
│   └── requirements.md
└── tasks.md                 # created by /speckit.tasks
```

### 🧱 Source Code (repository root)

```text
command/                     # thin Cobra commands: schema inspect, schema format
pkg/schema/                  # generic object graph, stable addresses, diagnostics
pkg/engine/                  # engine registry, operation contracts, capabilities
pkg/relational/              # shared relational model (schema/table/column/etc.)
pkg/hcl/                     # Bering HCL v1 load/eval/blocks/refs/format/writer
engines/postgres/            # dialect blocks, pgx inspector, type parser, renderer
internal/docgen/             # existing CLI reference/man generator
internal/testdb/             # integration harness gated by environment variables
testdata/                    # provenance conventions; per-package golden fixtures
scripts/                     # existing build/install/quality scripts
specs/                       # feature specifications and plans
```

**Structure Decision**: keep the core engine-neutral. `pkg/schema` and
`pkg/engine` know nothing about tables or SQL. `pkg/relational` holds shared
relational IR used by `engines/postgres` (future relational engines reuse it);
`pkg/hcl` handles generic HCL loading/evaluation/diagnostics/formatting and
accepts engine-registered block decoders. `engines/postgres` owns the
PostgreSQL dialect vocabulary, type syntax, catalog inspection and rendering.
`command/` validates flags, resolves engines and renders output only. No new
persisted state or daemon is introduced.

## 🧭 Workstreams and Design Notes

Workstreams follow the Stage 1 partition epics without adding Spec Kit Phase
confusion:

1. **Bering HCL v1 language** (BRNG-003): language specification, loader,
   variables/locals/`for_each`, references, diagnostics, canonical formatting
   and golden fixtures. See [contracts/hcl-language.md](./contracts/hcl-language.md).
2. **Engine boundary and CLI foundation** (BRNG-004): registry, operation
   contracts, capability traits, schema commands, fully qualified command
   names, cross-platform build hooks and redaction. See
   [contracts/engine.md](./contracts/engine.md) and
   [contracts/cli.md](./contracts/cli.md).
3. **PostgreSQL inspection and types** (BRNG-005): pgx connection, read-only
   catalog queries, generic type parser/model, sequences/extensions, PostGIS
   types/indexes, canonical HCL rendering. See
   [contracts/postgres-inspection.md](./contracts/postgres-inspection.md) and
   [data-model.md](./data-model.md).
4. **Verification and Stage exit** (BRNG-006): golden fixture harness,
   PostGIS/PostgreSQL integration setup, FreeBSD VM and Windows checks, Stage
   1 documentation and exit evidence. See [quickstart.md](./quickstart.md).

## ✅ Post-Design Constitution Re-check

The design preserves all principles above. Key checks:

- Core packages remain engine-neutral; PostgreSQL details stay in
  `engines/postgres`.
- Determinism is enforced through sorted object emission, stable diagnostics
  ordering and idempotent formatting tests.
- Fail-closed inspection is contractually required and tested with unsupported
  objects.
- PostGIS and extension types are handled generically through the type model
  and extension-member exclusion, without hard-coded PostGIS logic.
- FreeBSD-first/Windows support is covered by cross-build, VM smoke and
  Windows test jobs.

## 🔭 Open Decisions

- Exact curated list of Bering HCL v1 standard functions is settled in the
  language spec task using `go-cty` stdlib functions.
- Pinned PostgreSQL and PostGIS container image tags are chosen in the
  integration harness task.
- Diff, plan and apply runtime semantics remain Stage 2; only contracts and
  capability traits are fixed here.
- Future provider/plugin distribution, multi-target project config and
  cross-engine portability stay in the documented Future Directions.

## 📚 Further Reading

- [spec.md](./spec.md)
- [research.md](./research.md)
- [data-model.md](./data-model.md)
- [contracts/cli.md](./contracts/cli.md)
- [contracts/engine.md](./contracts/engine.md)
- [contracts/hcl-language.md](./contracts/hcl-language.md)
- [contracts/postgres-inspection.md](./contracts/postgres-inspection.md)
- [quickstart.md](./quickstart.md)
- [BRD.md](../../BRD.md) and [ARCHITECTURE.md](../../ARCHITECTURE.md)
