---
name: ticket-audit
description: Use when creating or updating Bering tickets, checking Stage hierarchy, task traceability, ticket titles or running ticket hygiene checks.
license: BSD-3-Clause
compatibility: Requires a Bering checkout with the repository quality checks; read-only unless creating or updating tickets.
---

# 🎫 Ticket and Tracking Audit Workflow

Read [AGENTS.md](../../../AGENTS.md), [CONTRIBUTING.md](../../../CONTRIBUTING.md),
[DEVELOPMENT.md](../../../DEVELOPMENT.md) and
[.specify/project.yaml](../../../.specify/project.yaml) first.

## 🏷️ Identity and Titles

- Read the ticket key from `.specify/project.yaml` (`BRNG`). Ticket identifiers
  are `BRNG-<NNN>` where `NNN` is the GitHub issue number padded to at least
  three digits. `BRNG-000` is reserved only for the initial scaffolding and is
  retired after its PR merges.
- Issue titles: `BRNG-NNN: <simple present/imperative phrase>`.
  PR titles and commit subjects: `BRNG-NNN: <gerund phrase>`.
- `BRNGDU: ` is accepted only for Dependabot-authored dependency updates.

## 🧭 Stage Hierarchy and Traceability

- Every concrete ticket belongs to the current Stage milestone
  `Stage N — <name>`, carries label `stage/N`, and is a direct sub-issue of
  exactly one partition epic.
- Each ticket carries `Spec task: TNNN` or `Spec task: none (reason)`,
  `Requirements:` using Stage-scoped IDs (`FR-101`, `NFR-101`, `SC-101`,
  `US-101`, global `00x` allowed) or `none (reason)`, and `Depends on:`.
- One task maps to one ticket. Tick tasks and close tickets only in the final
  PR completing the definition of done.
- Carry-overs require maintainer approval and an explicit comment naming the
  Stage, reason, receiving Stage, residual risk and review trigger. Agents
  never approve carry-overs or close incomplete tickets.
