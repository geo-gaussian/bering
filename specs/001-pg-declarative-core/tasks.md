# ✅ Tasks: Stage 1 — PostgreSQL Declarative Core and HCL

**Input**: Design documents from `specs/001-pg-declarative-core/`

**Prerequisites**: [plan.md](./plan.md), [spec.md](./spec.md),
[research.md](./research.md), [data-model.md](./data-model.md),
[contracts/](./contracts/) and [quickstart.md](./quickstart.md)

**Tests**: Every task that changes executable behaviour includes focused unit
tests (including failure cases) and maintains 100% statement coverage per
included package. Golden fixtures live under the owning package's `testdata/`
directory. Documentation-only tasks have no test task.

**Organisation**: Tasks are grouped by user story in priority order. Each task
is one concrete deliverable sized for one pull request under the 20 files/800
added lines guide; a ticket stays open until the whole task is complete.

## 🧰 Phase 1: Setup (Shared Infrastructure)

**Purpose**: Add dependencies and licence records every later task builds on.

- [x] T001 Add HCL v2, go-cty and pgx/v5 dependencies and record third-party
      licences in `go.mod`, `go.sum`, `THIRD_PARTY_NOTICES.md` and
      `.cspell/project-terms.txt` (FR-101, FR-104, NFR-104; epic #4; no
      dependencies)

**Checkpoint**: Dependencies resolve and licence records are present.

---

## 🧱 Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Engine-neutral models, relational entities, type grammar, engine
boundary and CLI safety primitives that every user story needs.

**⚠️ Critical**: No user story work starts until this phase is complete.

- [x] T002 Implement the engine-neutral schema graph, stable object addresses
      and deterministic diagnostic ordering in `pkg/schema/address.go`,
      `pkg/schema/diagnostic.go`, `pkg/schema/container.go` with tests
      (`data-model.md` Object Address, `Diagnostic.severity`, `Diagnostic.file`,
      `Diagnostic.range`, `Diagnostic.message`, `Diagnostic.hint`,
      `SchemaDirectory`, `Database`; FR-102, FR-103, FR-111; epic #4; depends
      on T001)
- [x] T003 [P] Implement relational primary entities and validation in
      `pkg/relational/model.go`, `pkg/relational/validate.go` with tests
      (`data-model.md` `Schema.name`, `Schema.comment`, `Table.schema`,
      `Table.name`, `Table.columns`, `Table.primary_key`, `Table.foreign_keys`,
      `Table.unique_constraints`, `Table.checks`, `Table.indexes`,
      `Table.comment`, `Column.name`, `Column.type`, `Column.nullable`,
      `Column.default`, `Column.identity`, `Column.serial`, `Column.comment`,
      `TypeRef.name`, `TypeRef.schema`, `TypeRef.modifiers`,
      `TypeRef.array_dimensions`, `PrimaryKey.name`, `PrimaryKey.columns`,
      `ForeignKey.name`, `ForeignKey.schema`, `ForeignKey.table`,
      `ForeignKey.columns`, `ForeignKey.on_delete`, `ForeignKey.on_update`,
      `ForeignKey.match`, `UniqueConstraint.name`, `UniqueConstraint.columns`,
      `CheckConstraint.name`, `CheckConstraint.expression`; FR-104, FR-109;
      epic #5; depends on T002)
- [x] T004 [P] Implement relational secondary entities and validation in
      `pkg/relational/index.go`, `pkg/relational/sequence.go`,
      `pkg/relational/extension.go`, `pkg/relational/enum.go` with tests
      (`data-model.md` `Index.name`, `Index.unique`, `Index.method`,
      `Index.entries`, `Index.column`, `Index.expression`, `Index.opclass`,
      `Index.order`, `Index.nulls`, `Index.include`, `Index.predicate`,
      `Index.comment`, `Sequence.schema`, `Sequence.name`, `Sequence.data_type`,
      `Sequence.start`, `Sequence.increment`, `Sequence.min_value`,
      `Sequence.max_value`, `Sequence.cache`, `Sequence.cycle`,
      `Sequence.owned_by`, `Sequence.comment`, `Extension.schema`,
      `Extension.name`, `Extension.version`, `Extension.comment`,
      `EnumType.schema`, `EnumType.name`, `EnumType.values`, `EnumType.comment`;
      FR-104, FR-108, FR-109; epic #5; depends on T002)
- [x] T005 [P] Implement the generic type grammar parser and canonical renderer
      in `pkg/relational/typeparse.go` with golden fixtures under
      `pkg/relational/testdata/types/` (`data-model.md` `TypeRef.name`,
      `TypeRef.schema`, `TypeRef.modifiers`, `TypeRef.array_dimensions`;
      FR-109, SC-101, SC-103; epic #5; depends on T003)
- [x] T006 [P] Implement the engine registry, descriptor, capability traits and
      inspect/diff/plan/apply contract types in `pkg/engine/registry.go`,
      `pkg/engine/contracts.go`, `pkg/engine/capabilities.go` with tests
      (`data-model.md` `EngineDescriptor.name`, `EngineDescriptor.schemes`,
      `EngineDescriptor.file_suffixes`, `EngineDescriptor.dialect`,
      `EngineDescriptor.block_decoders`, `EngineDescriptor.capabilities`,
      `Capabilities.transactional`, `Capabilities.asynchronous`,
      `Capabilities.eventually_consistent`, `Capabilities.retry_safe`,
      `Capabilities.inspect_complete`, `Capabilities.destructive_changes`,
      operation contracts; FR-103; epic #4; depends on T001)
- [x] T007 [P] Implement structured CLI errors, exit status and credential
      redaction in `command/errors.go`, `command/redact.go`,
      `command/root.go` with tests (FR-103, FR-107, FR-111; epic #4; depends on
      T001)

**Checkpoint**: Core models, type grammar, engine contracts and CLI safety are
green; user stories can start.

---

## 📝 Phase 3: User Story 1 — Author and validate PostgreSQL schemas in Bering HCL v1 (Priority: P1)

**Goal**: Bering HCL v1 is specified, loaded, evaluated, validated and
formatted deterministically with source-located diagnostics.

**Independent Test**: format and validate fixture directories, checking
canonical output, idempotence and diagnostics with file/line/column.

- [x] T008 [P] [US1] Author the reviewed Bering HCL v1 language specification in
      `docs/bering-hcl-v1.md` covering grammar, block vocabulary, type syntax,
      references, expressions and function table, diagnostics, canonical
      formatting and versioning; link it from `docs/index.md` and `README.md`
      (FR-101, FR-102, FR-106, FR-110, FR-111, SC-104; epic #3; no
      dependencies)
- [x] T009 [US1] Implement HCL file discovery, parsing and source-located
      diagnostic conversion in `pkg/hcl/load.go`, `pkg/hcl/parse.go`,
      `pkg/hcl/diagnostic.go` with golden fixtures under
      `pkg/hcl/testdata/load/` (`data-model.md` `SchemaDirectory`,
      `Diagnostic.severity`, `Diagnostic.file`, `Diagnostic.range`,
      `Diagnostic.message`, `Diagnostic.hint`; FR-101, FR-102, FR-111; epic #3;
      depends on T002)
- [x] T010 [US1] Implement variable evaluation (defaults and `--var`
      overrides), `locals`, expression evaluation and the curated function
      table in `pkg/hcl/eval.go`, `pkg/hcl/functions.go` with tests
      (`data-model.md` `SchemaDirectory`; FR-102, FR-111; epic #3; depends on
      T009)
- [x] T011 [US1] Implement deterministic `for_each` block expansion with
      `each.key`/`each.value`, duplicate-name diagnostics and map/list ordering
      in `pkg/hcl/foreach.go` with golden fixtures
      `pkg/hcl/testdata/foreach/` (FR-102, SC-102; epic #3; depends on T010)
- [x] T012 [US1] Implement engine-registered block decoding hooks and
      cross-file address reference resolution in `pkg/hcl/blocks.go`,
      `pkg/hcl/refs.go` with tests (FR-101, FR-102, FR-111; epic #3; depends on
      T006, T009)
- [x] T013 [US1] Implement PostgreSQL dialect block decoders and semantic
      validation in `engines/postgres/blocks.go`,
      `engines/postgres/validate.go` with tests (`data-model.md` `Schema.name`,
      `Table.name`, `Column.name`, `Column.type`, `Column.nullable`,
      `Column.default`, `Column.identity`, `Column.serial`, `TypeRef.name`,
      `PrimaryKey.columns`, `ForeignKey.columns`, `ForeignKey.on_delete`,
      `ForeignKey.on_update`, `UniqueConstraint.columns`,
      `CheckConstraint.expression`, `Index.name`, `Index.unique`,
      `Index.method`, `Index.entries`, `Index.opclass`, `Index.order`,
      `Index.nulls`, `Index.include`, `Index.predicate`, `Sequence.name`,
      `Sequence.data_type`, `Sequence.owned_by`, `Extension.name`,
      `Extension.version`, `EnumType.values`; FR-101, FR-104, FR-108, FR-109;
      epic #5; depends on T003, T004, T005, T012)
- [x] T014 [US1] Implement comment-preserving canonical formatting in
      `pkg/hcl/format.go` with idempotence and LF/CRLF golden fixtures under
      `pkg/hcl/testdata/format/` (FR-106, FR-111, SC-102, SC-104; epic #3;
      depends on T009)
- [x] T015 [US1] Implement `bering schema format` with path discovery,
      `--check`, repeatable `--var`, atomic writes and no-write-on-error
      behaviour in `command/schema_format.go`, `command/schema.go` with tests
      (FR-101, FR-102, FR-106, FR-111; epic #4; depends on T006, T007, T008,
      T010, T011, T013, T014)
- [x] T016 [US1] Implement the canonical HCL writer from the semantic model in
      `pkg/hcl/writer.go` with golden fixtures under `pkg/hcl/testdata/writer/`
      (FR-105, FR-110, SC-101, SC-102; epic #3; depends on T003, T004, T012)

**Checkpoint**: Bering HCL v1 authoring, validation and formatting work and are
testable independently.

---

## 🐘 Phase 4: User Story 2 — Inspect a PostgreSQL database into canonical Bering HCL v1 (Priority: P1)

**Goal**: Read-only PostgreSQL/PostGIS inspection renders canonical Bering HCL
v1 including sequences, extensions and generic extension-provided types, and
fails closed on unsupported objects.

**Independent Test**: inspect seeded PostgreSQL and PostGIS databases, verify
byte-identical output and round-trip equivalence, and confirm unsupported
objects fail with no HCL output.

- [x] T017 [US2] Implement the pgx/v5 connection lifecycle, read-only catalog
      session and redacted connection errors in `engines/postgres/conn.go`,
      `engines/postgres/inspect.go` with unit tests (FR-104, FR-105; epic #5;
      depends on T006, T007)
- [x] T018 [US2] Inspect schemas, tables, columns, defaults, nullability and
      identity/serial state in `engines/postgres/catalog.go` with fixture tests
      under `engines/postgres/testdata/catalog/` (FR-104; epic #5; depends on
      T005, T017)
- [x] T019 [US2] Inspect primary keys, foreign keys, unique/check constraints
      and enum types in `engines/postgres/constraints.go`,
      `engines/postgres/enums.go` with fixture tests (FR-104, FR-108; epic #5;
      depends on T018)
- [x] T020 [US2] Inspect indexes including access methods, operator classes,
      expressions, predicates, include columns and sort/null ordering in
      `engines/postgres/indexes.go` with fixture tests (FR-104, SC-103; epic
      #5; depends on T018)
- [x] T021 [US2] Inspect sequences, serial/identity ownership, extensions and
      exclude extension-owned member objects in
      `engines/postgres/sequences.go`, `engines/postgres/extensions.go` with
      fixture tests (FR-104, FR-108, FR-109; epic #5; depends on T018)
- [x] T022 [US2] Implement PostgreSQL `format_type` parsing and canonical type
      rendering for multi-word built-ins, typmods, arrays and PostGIS types in
      `engines/postgres/types.go` with golden fixtures (FR-109, SC-103; epic #5;
      depends on T005, T017)
- [x] T023 [US2] Implement fail-closed unsupported object detection and
      actionable errors in `engines/postgres/unsupported.go` with tests
      (FR-104, FR-105; epic #5; depends on T017)
- [x] T024 [US2] Implement the `bering schema` command group and
      `bering schema inspect` with required `--url`, optional atomic `--output`,
      engine dispatch and failure handling in `command/schema.go`,
      `command/schema_inspect.go` with tests (FR-103, FR-105, FR-107, FR-111;
      epic #4; depends on T006, T007, T016, T023)
- [x] T025 [P] [US2] Build the environment-gated PostgreSQL/PostGIS integration
      harness in `internal/testdb/` with unit tests for gating and skip
      behaviour (FR-104, SC-101, SC-102, SC-103; epic #6; depends on T001)
- [x] T026 [US2] Add PostgreSQL core-schema integration tests and golden
      round-trip fixtures under `engines/postgres/testdata/integration/`
      covering inspect → HCL → inspect equivalence (FR-104, SC-101, SC-102;
      epic #6; depends on T018, T019, T020, T022, T023, T024, T025)
- [x] T027 [US2] Add PostgreSQL integration tests and fixtures for sequences,
      extensions, serial/identity ownership and fail-closed unsupported objects
      under `engines/postgres/testdata/integration-extensions/` (FR-108,
      SC-101, SC-102; epic #6; depends on T021, T023, T025)
- [x] T028 [US2] Add PostGIS integration tests and fixtures for spatial columns,
      SRID/Z/M modifiers, extension-type arrays and GiST/operator-class indexes
      under `engines/postgres/testdata/integration-postgis/` (FR-109, SC-103;
      epic #6; depends on T020, T022, T025)

**Checkpoint**: PostgreSQL and PostGIS inspection produces canonical Bering HCL
and fails closed with no lossy output.

---

## 🖥️ Phase 5: User Story 3 — Run the same workflow on FreeBSD and Windows (Priority: P2)

**Goal**: Formatting, validation and inspection behave identically across
FreeBSD-first and Windows-supported platforms.

**Independent Test**: run fixture formatting/validation/inspection on FreeBSD
VM and Windows CI and compare outputs byte-for-byte.

- [ ] T029 [US3] Add CRLF/LF and Windows path fixture tests across
      `pkg/hcl/testdata/line-endings/`, `pkg/hcl/format_test.go` and
      `pkg/relational/testdata/types/` (FR-107, SC-102; epic #6; depends on
      T009, T014, T016, T024)
- [ ] T030 [US3] Extend `.github/workflows/builder.yaml` and
      `.forgejo/workflows/builder.yaml` with FreeBSD VM formatting/inspect
      smoke checks and Windows test/build jobs using the Stage 1 fixtures
      (FR-107, SC-102; epic #6; depends on T015, T024, T025, T029)

**Checkpoint**: FreeBSD and Windows verification runs the same fixtures with
identical results.

---

## 🔌 Phase 6: User Story 4 — Add an engine without changing the CLI (Priority: P3)

**Goal**: The engine boundary is proven by fake-engine registration and
dispatch tests without database-specific logic in commands.

**Independent Test**: register a fake engine, invoke the engine contract through
the CLI seam and assert duplicate/unknown engine errors and import boundaries.

- [ ] T031 [US4] Add fake engine conformance tests and core import-boundary
      tests in `pkg/engine/fake_test.go`, `command/boundary_test.go` and engine
      dispatch tests proving duplicate registration, unknown engines/suffixes
      and unimplemented operation errors (FR-103; epic #4; depends on T006,
      T024)

**Checkpoint**: The engine boundary is externally testable and the CLI stays
SQL-free.

---

## ✨ Phase 7: Polish and Cross-Cutting Concerns

**Purpose**: Documentation currency, generated CLI reference and Stage 1 exit
evidence.

- [ ] T032 [P] Update `README.md`, `ARCHITECTURE.md` as-built notes,
      `DEVELOPMENT.md` and generated `docs/cli-reference.md` (via `make docs`)
      for new commands, packages and dependency licence records (FR-104,
      FR-105, FR-107, FR-110, FR-111; epic #6; depends on T015, T024)
- [ ] T033 Run the [quickstart.md](./quickstart.md) validation scenarios on
      PostgreSQL/PostGIS, FreeBSD VM and Windows, record evidence and update
      `ARCHITECTURE.md`/Stage 1 documentation (FR-107, SC-101, SC-102, SC-103,
      SC-104; epic #6; depends on T026, T027, T028, T030, T031, T032)

---

## 🔗 Dependencies and Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: T001 starts immediately.
- **Foundational (Phase 2)**: T002–T007 depend on Setup; blocks all user
  stories.
- **User Stories (Phase 3–6)**: start after Foundational. US1 is the first
  deliverable; US2 follows after T016; US3 and US4 depend on the CLI and
  inspection tasks noted per task.
- **Polish (Phase 7)**: depends on all desired user stories.

### Within Each User Story

- Models and parsers before services; language loading/evaluation before
  formatting; CLI commands after their package logic; integration tests after
  the implementation they exercise.
- Tests are written with the behaviour they cover and must fail before the
  implementation is treated as complete.

### Parallel Opportunities

- Setup T001 has no dependency; documentation T008 can run alongside Setup.
- Foundational tasks T003, T004, T005, T006 and T007 can run in parallel (each
  touches different files/packages).
- Within US1, T009–T014 touch distinct files and can proceed in parallel once
  T002/T006/T009 dependencies are met; T008 (docs) can proceed independently.
- Within US2, T018–T023 touch different engine files and can run in parallel
  after T017/T018; T025 integration harness can run beside engine implementation.
- T029 (platform fixtures) and T030 (CI jobs) can run once their dependencies
  are met.

### Parallel Example: Foundational Phase

```text
Task T003: pkg/relational primary model
Task T004: pkg/relational secondary model
Task T005: pkg/relational type grammar
Task T006: pkg/engine registry and contracts
Task T007: command errors and redaction
```

### Parallel Example: User Story 2 Engine Work

```text
Task T018: catalog inspection
Task T020: indexes inspection
Task T021: sequences/extensions inspection
Task T022: canonical type rendering
Task T023: unsupported fail-closed detection
```

---

## 🚀 Implementation Strategy

### MVP First (User Story 1 and User Story 2)

1. Complete Phase 1 Setup and Phase 2 Foundational.
2. Complete Phase 3 (Bering HCL v1 authoring, validation, formatting).
3. **STOP and VALIDATE** User Story 1 with golden fixtures.
4. Complete Phase 4 (PostgreSQL/PostGIS inspection and canonical output).
5. **STOP and VALIDATE** User Stories 1 and 2 with the quickstart guide.
6. Deliver Phase 5–7 platform verification, boundary proof and documentation.

### Incremental Delivery

1. Setup + Foundational → models, type grammar and registry green.
2. US1 → Bering HCL v1 authoring/formatting usable.
3. US2 → PostgreSQL/PostGIS inspection usable; language plus inspection is the
   Stage 1 MVP.
4. US3 → FreeBSD/Windows verified.
5. US4 + Polish → boundary proven, docs and exit evidence recorded.

---

## 📝 Notes

- `[P]` marks tasks touching different files/packages that can run in parallel.
- `[USn]` maps directly to the specification user stories.
- Every task is sized for one pull request under the review size guide; split
  into stacked PRs only when a task cannot fit one PR.
- Task ticket mapping is created after task-list review: one concrete ticket
  per `TNNN`, with `Spec task: TNNN`, `Requirements:` and `Depends on:` fields.
- Task IDs are stable; do not renumber when tasks are split or clarified.
