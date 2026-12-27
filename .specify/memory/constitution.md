# 🧭 Bering Constitution

## 🧱 Core Principles

### 🛡️ I. Migration Safety First

Database migrations change data that operators cannot always restore. Every
plan MUST be reviewable before it is applied: destructive changes (dropping
tables, columns, constraints or indexes that hold data, narrowing types and
rewrites) MUST be reported explicitly, and applying them MUST require explicit
confirmation or a dedicated non-interactive flag. The engine MUST quote
identifiers safely, MUST NOT interpolate user input into SQL strings, and MUST
keep credentials out of logs, plans, fixtures and generated documentation.
Privileges are limited to the configured database connection; `bering` does not
require host root access.

*Rationale*: schema tools act directly on production databases. A tool that
silently drops a column or leaks a connection string is worse than no tool, so
safety is a product requirement rather than a polish item.

### 🧩 II. Every Engine Interaction Behind a Testable Seam

Domain logic MUST NOT talk to databases directly. Connection, inspection,
diffing, planning and application MUST sit behind narrow engine interfaces, so
the CLI, HCL language and migration logic can be tested with fakes and golden
fixtures without a live server. Commands stay thin: validate input, delegate
and render. Engines are registered, not hard-coded into the command tree.
PostgreSQL is the first engine; the boundary MUST remain usable by relational
and, later, non-relational engines.

*Rationale*: the core product must be developed and tested off the target
platforms and without production databases. A clear engine seam also delivers
the extensibility needed for community engines.

### ✅ III. Evidence Over Assertion (NON-NEGOTIABLE)

Every included package MUST reach 100% statement coverage; only `main.go`
files and generated code are excluded. Behaviour changes MUST carry focused
tests including failure cases. SQL rendering, inspection and compatibility
claims are proven by golden fixtures and integration tests against real
PostgreSQL versions; FreeBSD runtime verification runs in a FreeBSD VM.
No capability may be documented, claimed or closed as complete without
evidence. Unverified platform gaps MUST be reported rather than implied.

*Rationale*: generated SQL and migration plans are easy to get subtly wrong.
Golden outputs and real database runs are the only defence against plausible
but incorrect code.

### 📐 IV. Specification Before Implementation

Each Stage MUST have reviewed requirements in `BRD.md` and each substantial
feature a reviewed specification under `specs/` before implementation. Work
MUST stay within the current Stage; later-Stage behaviour MUST NOT be pulled
forward without a reviewed specification. Behaviour-changing work follows
specify → plan → tasks → implement with review at the specification and plan
gates. Where a Stage simplifies a long-term design, the specification MUST
record the simplification and its migration path.

*Rationale*: requirements written before code expose ambiguities and keep
scope reviewable. A Stage boundary is a delivery decision, not a suggestion.

### 🔁 V. Deterministic and Reversible Output

Identical inputs MUST produce identical outputs: canonical HCL rendering,
stable ordering of objects and SQL statements, and deterministic migration
plans. Checksums are computed over a documented canonical form that is
insensitive to line-ending differences. Generated files carry no timestamps or
build metadata. Configuration and persisted state are versioned and written
atomically in a cross-platform way. Simplicity wins: no daemon, no database,
no `cgo` and no unnecessary abstraction without a second implementation on the
horizon.

*Rationale*: migration checksums and review diffs are only trustworthy when
output is reproducible. Cross-platform deterministic behaviour is required for
FreeBSD-first development with Windows contributors.

### 🔧 VI. Extensible and Platform-Aware Design

Database engines MUST be addable without editing the command layer. Each
engine owns its HCL block vocabulary, inspection, diff, plan, apply and lint
hooks. The core MIR and CLI MUST NOT assume SQL tables. The release binary is
pure Go (`CGO_ENABLED=0`). **FreeBSD is the first-class release and
verification target**; Windows is fully supported; Linux and macOS are
supported. Platform-specific behaviour is isolated behind build-tagged files
and never embedded in command handlers.

*Rationale*: a modular engine API is the product's community story, and a
pure-Go binary is what makes native FreeBSD and Windows distribution practical.

### 🧾 VII. Independent, Clean-Room Design and Licensing

Bering defines its own HCL schema language using HashiCorp HCL, and implements
engines from public database documentation and independently authored fixtures.
It never copies third-party source code, fixtures, documentation prose or
branding. The project is BSD-3-Clause; dependencies with other licences
(including MPL-2.0 `hcl/v2`) MUST be recorded and kept at the dependency
boundary. No third-party code enters the repository without licence review.

*Rationale*: independent design and clear licensing protect provenance and
keep the project's HCL language its own work.

### 📜 VIII. Scripts and Programs Live in Files

Executable programs and shell scripts MUST live in standalone files, normally
under `scripts/`, and MUST be invoked by path. Workflow `run:` blocks, Makefile
recipes, CI configuration and Go source MUST NOT embed multi-line shell
commands, scripts or programs inline; only a single command or script
invocation is permitted. Test fixtures with multi-line content belong in files
under the owning package's `testdata/` directory. Project-owned scripts MUST be
POSIX-compatible `sh`, validate arguments, quote expansions and fail
explicitly. Managed Spec Kit scripts are exempt.

*Rationale*: a file has one name, one history and one place to review, test and
diff. Inline programs hide quoting and line-ending defects across platforms.

### 🎫 IX. No Ticket, No Work

Every change MUST be traceable to a ticket before work starts. Tickets use
`BRNG-<NNN>` where `NNN` is the GitHub issue number padded to at least three
digits. `BRNG-000` is reserved exclusively for the initial repository
scaffolding and MUST NOT be used for product work or reused afterwards.
Dependabot-authored dependency updates MAY use the `BRNGDU: ` prefix instead
of a ticket number. Branches, commit subjects and pull request titles MUST cite
the ticket. Work discovered during delivery MUST be captured in a ticket
before it merges. Commit subjects and PR titles use `BRNG-<NNN>: <gerund
phrase>`; issue titles use a simple present/imperative phrase.

*Rationale*: a ticket is what makes review, progress tracking and Stage
roll-up possible. Work without one is invisible until it lands.

### 🗂️ X. Stages, Epics and Traceable Tasks

Delivery increments are **Stages** (`Stage 1`, `Stage 2`, …), a term reserved
for `BRD.md` delivery scope; **Phase** is reserved for Spec Kit's internal
plan/task structure (`Phase 0` research, `Phase 1` design, task groups). Each
Stage has one milestone `Stage N — <name>`, a label `stage/N`, and one or more
partition epics. Every concrete ticket is a direct sub-issue of exactly one
partition epic, carries the Stage label and belongs to the Stage milestone.
Their task lists use stable `TNNN` identifiers, each mapped to exactly one
ticket. Requirements are Stage-scoped: functional requirements are `FR-<S><NN>`
(Stage 1 starts at `FR-101`, Stage 2 at `FR-201`), with `NFR-` and `SC-` using
the same scheme; `001`–`099` are reserved for global requirements. Tickets and
PRs record `Task: TNNN`, `Requirements: FR-101` and `Depends on: TNNN` (or
`none (reason)`). A Stage MUST NOT be declared exited until product exit
criteria and Stage housekeeping are verified; carry-overs require maintainer
approval and are never granted by an agent.

*Rationale*: clear vocabulary, scoped IDs and one-to-one traceability keep
requirements, tasks, tickets and delivery honest.

### 🧪 XI. Verification Proportional to Change

Every change MUST run the checks its risk requires, and all applicable
non-runtime checks MUST run. Documentation and process-only changes SHOULD skip
expensive database or platform runtime suites while still reporting required
checks clean. Runtime, migration, engine, workflow and build changes MUST run
the applicable integration and cross-platform build checks. Scope
classification MUST be explicit, conservative and default to full checks.

*Rationale*: running a full PostgreSQL suite for a typo discourages small
reviewable changes, while skipping it for engine changes hides real risk.

## ⚙️ Technology and Platform Constraints

The deliverable is a single Go binary (Go 1.26 or later) built with
`CGO_ENABLED=0`. FreeBSD is the primary release and verification target
(`amd64` and `arm64`); Windows (`amd64`, `arm64`), Linux and macOS are
supported. The CLI MUST NOT require root, a daemon, a database, Python, Perl or
a container runtime to inspect or plan. Secrets and connection strings MUST NOT
appear in source, logs, fixtures or examples.

## 🔄 Workflow and Quality Gates

- Tickets: `BRNG-<NNN>` in titles/branches/commits; `BRNG-000` bootstrap
  exception; `BRNGDU` Dependabot exception only.
- Requirements: `FR-<S><NN>`, `NFR-<S><NN>`, `SC-<S><NN>`, `US-<S><NN>`;
  `00x` global band. IDs are stable and never reused.
- Pull requests are opened as drafts, kept within 20 changed files and 800
  added lines (excluding `testdata/`; the `BRNG-000` bootstrap PR is exempt),
  and carry the template's `Task:`, `Requirements:`, `Closes`/`Refs` lines and
  ticked high-level Testing boxes before being marked ready.
- Functional Go files and project-owned shell scripts stay at or below 400
  lines; `*_test.go` files at or below 800 lines. New code must not extend a
  baseline.
- Project prose is British English; Markdown headings at levels 1–3 begin with
  a relevant emoji. Project-authored YAML uses `.yaml` (managed/tool-required
  filenames are exempt).
- `make check-spelling`, `check-format`, `check-yaml-ext`, `check-docs`,
  `check-file-length`, `check-inline-programs`, `check-line-length`, `check-platforms`, `vet`,
  `test` and `coverage-gate` are the gates; `gofmt` is mandatory.
- Agents MUST NOT merge, squash, rebase or push to `main`. Merge authority
  rests with the maintainer.
- Amendments follow semantic versioning and maintainer review.

**Version**: 1.0.0 | **Ratified**: 2026-12-27
