---
name: spec-kit-workflow
description: Use when running Spec Kit specification, clarification, planning, tasking or implementation commands, reviewing generated artefacts or mapping specification work to Bering tickets and managed assets.
license: BSD-3-Clause
compatibility: Requires a Bering checkout and the repository tooling; Spec Kit commands operate on local specifications, plans, tasks and tickets without a daemon.
---

# 🧩 Spec Kit Workflow

Read [AGENTS.md](../../../AGENTS.md), [CONTRIBUTING.md](../../../CONTRIBUTING.md),
[DEVELOPMENT.md](../../../DEVELOPMENT.md), the
[constitution](../../../.specify/memory/constitution.md) and
[.specify/project.yaml](../../../.specify/project.yaml) first.

## 🗺️ Command Selection and Review Gates

- Use `/speckit-specify` for substantial features and review the resulting
  specification before planning. Use `/speckit-clarify` for ambiguous
  requirements and `/speckit-analyze` or `/speckit-checklist` when warranted.
- Use `/speckit-plan`, review the plan, then `/speckit-tasks` and review the
  task list before `/speckit-implement`. Scaffold output is not implemented
  behaviour.
- Stay within the current **Stage** in [BRD.md](../../../BRD.md). `Phase` is
  reserved for Spec Kit plan/task structure; delivery increments are Stages.
- Requirements are Stage-scoped (`FR-101` for Stage 1, `FR-201` for Stage 2,
  and similarly `NFR-`/`SC-`/`US-`); `001`–`099` are global. Never renumber IDs.
- Use `/speckit-converge` or a follow-up specification when reviewed scope
  changes. Amend the constitution only through `/speckit-constitution` with
  maintainer review.

## 🔐 Managed Assets and Tickets

- Preserve managed Spec Kit assets under `.specify/templates/`,
  `.specify/scripts/`, `.specify/workflows/`, `.specify/integrations/` and
  `.opencode/commands/`.
- Map each concrete task to one ticket (`BRNG-<NNN>`) with `Spec task: TNNN`,
  `Requirements:` and `Depends on:`. Follow the `pull-request-lifecycle`
  skill for branches, checks and draft PRs.
- Tick tasks only in the final PR that completes them; record leftover scope
  as follow-up tickets.
