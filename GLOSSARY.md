# 📖 Glossary

## 🗂️ Process

- **Stage** — a delivery increment in `BRD.md` (Stage 1, Stage 2, …). Used for
  milestones (`Stage N — <name>`), labels (`stage/N`), partition epics and
  Stage exit audits.
- **Phase** — Spec Kit's internal structure inside a feature's `plan.md` and
  `tasks.md` (Phase 0 research, Phase 1 design, task groups). Never used for
  delivery scope.
- **Spec Kit** — the specification-driven development tooling under
  `.specify/` and `.opencode/commands/`.
- **Specification** — reviewed feature document under `specs/NNN-name/`.
- **Ticket** — a GitHub issue tracked as `BRNG-<NNN>`; `BRNG-000` is the
  reserved initial-scaffolding ticket and `BRNGDU` is the Dependabot-only
  dependency-update prefix.
- **Task** — a stable `TNNN` entry in a feature `tasks.md`, mapped one-to-one
  to a ticket.
- **Partition epic** — a top-level grouping issue for a Stage's concrete
  tickets.

## 🗄️ Database Schema

- **Declarative workflow** — compare desired schema state with the live
  database and plan/apply changes.
- **Versioned workflow** — generate ordered migration files with checksums and
  apply them.
- **Engine** — a database-specific implementation of inspection, diff, plan,
  apply and HCL decoding.
- **Driver** — the connection layer an engine uses to reach a database.
- **Inspection** — reading the live database catalog into Bering's schema
  model.
- **IR** — the in-memory schema object graph shared between HCL, inspection
  and planning.
- **HCL** — HashiCorp Configuration Language; Bering's schema definition
  syntax for relational engines.
- **Canonical HCL** — deterministic rendering used for generated schema files.
- **Migration checksum (`bering.sum`)** — content hash used to detect edited
  migration files; line-ending insensitive.
- **Destructive change** — a migration that can lose data or rewrite a table.

## 🧰 Platforms and Tooling

- **FreeBSD first** — FreeBSD is the primary release and verification target;
  other platforms are tested but do not outrank it.
- **CGO-free** — the release binary is built with `CGO_ENABLED=0`.
- **Clean-room compatibility** — independent implementation against public
  documentation without copying third-party source or prose.
- **Golden fixture** — committed expected output with source provenance.
