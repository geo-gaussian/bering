# 🧭 Bering Constitution

## 🧱 Core Principles

### 🛡️ I. Safety First

Database migrations change data that operators cannot always restore. Every plan MUST be reviewable before it is applied: destructive changes — dropping tables, columns, constraints or indexes that hold data, narrowing types and rewrites — MUST be reported explicitly, and applying them MUST require explicit confirmation or a dedicated non-interactive flag. The engine MUST quote identifiers safely, MUST NOT interpolate user input into SQL strings, and MUST keep credentials out of logs, plans, fixtures and generated documentation. Privileges are limited to the configured database connection; Bering does not require host root access.

### 🧩 II. Testable Seams

Domain logic MUST NOT talk to databases directly. Connection, inspection, diffing, planning and application MUST sit behind narrow engine interfaces so the CLI, HCL language and migration logic can be tested with fakes and golden fixtures without a live server. Commands MUST stay thin: validate input, delegate and render. Engines are registered, not hard-coded into the command tree. PostgreSQL is the first engine; the boundary MUST remain usable by relational and, later, non-relational engines.

### ✅ III. Evidence Over Assertion (NON-NEGOTIABLE)

Every included package MUST reach 100% statement coverage; only `main.go` files and generated code are excluded. Behaviour changes MUST carry focused tests including failure cases. SQL rendering, inspection and compatibility claims are proven by golden fixtures and integration tests against real PostgreSQL versions; FreeBSD runtime verification runs in a FreeBSD VM. No capability may be documented, claimed or closed as complete without evidence, and unverified platform gaps MUST be reported rather than implied.

### 📐 IV. Deterministic and Reversible Design

Identical inputs MUST produce identical outputs: canonical HCL rendering, stable ordering of objects and SQL statements, and deterministic migration plans. Checksums are computed over a documented canonical form that is insensitive to line-ending differences. Generated files carry no timestamps or build metadata. Configuration and persisted state are versioned and written atomically in a cross-platform way. Migrations MUST be reversible or carry an explicit rollback and recovery path where the database operation permits it.

### ⚙️ V. Technology and Platform Constraints

The deliverable is a single Go binary (Go 1.26 or later) built with `CGO_ENABLED=0`. FreeBSD is the primary release and verification target (`amd64` and `arm64`); Windows (`amd64`, `arm64`), Linux and macOS are supported. The CLI MUST NOT require root, a daemon, a database, Python, Perl or a container runtime to inspect or plan. Platform-specific behaviour is isolated behind build-tagged files and never embedded in command handlers. Secrets and connection strings MUST NOT appear in source, logs, fixtures or examples.

### ♻️ VI. DRY (Don't Repeat Yourself)

Every authoritative schema rule, HCL definition, engine operation, diagnostic, check and golden fixture MUST have one canonical home. Shared helpers, extension points and generated outputs MUST be reused instead of copied between engine or command implementations; the same rule MUST NOT be independently reimplemented in the CLI and an engine. Repetition MAY remain only where isolation is required and the reason is recorded.

### 🧭 VII. KISS (Keep It Simple and Straightforward)

Prefer simple, explicit designs and native Go or HCL capabilities over unnecessary dependencies, daemons, databases, `cgo`, abstractions or configuration. Complexity MUST have a present need, a clear trade-off and a maintenance owner. The required cross-platform determinism, safety and evidence obligations still apply.

### 🌱 VIII. YAGNI (You Aren't Gonna Need It)

Implement only the reviewed requirements of the current Stage. Do not add speculative engines, language constructs, migration machinery, configuration or compatibility layers for hypothetical later Stages. Future ideas belong in `BRD.md`, reviewed specifications or tickets until a real requirement and evidence exist.

### 🧾 IX. Independent, Clean-Room Design and Licensing

Bering defines its own HCL schema language using HashiCorp HCL and implements engines from public database documentation and independently authored fixtures. It never copies third-party source code, fixtures, documentation prose or branding. The project is BSD-3-Clause; dependencies with other licences, including MPL-2.0 `hcl/v2`, MUST be recorded and kept at the dependency boundary. No third-party code enters the repository without licence review.

## ⚖️ Governance and Amendment Rules

This constitution governs how work is done in this repository; `BRD.md` and the reviewed specifications govern what behaviour is required. Where process and specification conflict, the specification decides behaviour and this constitution decides process, and the conflict MUST be raised rather than silently resolved. `AGENTS.md`, `CONTRIBUTING.md` and `DEVELOPMENT.md` carry day-to-day guidance and MUST stay consistent with this document. Generic Stage, ticket, pull-request, style and quality-check procedures live in those guidance documents and the `sdd-template` conventions rather than being duplicated here.

Merge authority rests with the maintainer. Agents and automation MUST open a pull request and stop there: passing checks make a pull request ready for review, not complete. Agents MUST NOT merge, squash, rebase or otherwise land a pull request, and MUST NOT push to the default branch unless the maintainer explicitly authorises it.

Amendments MUST be proposed by pull request against `.specify/memory/constitution.md`, reviewed and ratified by the maintainer. Version numbers follow semantic versioning: MAJOR for a removed or redefined principle, MINOR for a new principle or materially expanded guidance, and PATCH for clarifications that change no obligation. Every pull request MUST state its compliance with these principles and justify any deviation; unresolved violations block merge.

**Version**: 2.0.0 | **Ratified**: 2026-12-27 | **Last Amended**: 2026-12-31
