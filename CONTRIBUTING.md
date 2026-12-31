# 🤝 Contributing

## 🚀 Getting Started

Read [AGENTS.md](./AGENTS.md), [DEVELOPMENT.md](./DEVELOPMENT.md),
[BRD.md](./BRD.md) and the [constitution](./.specify/memory/constitution.md)
before starting. Work only from a ticket, and keep work inside the current
Stage in the BRD.

## 🎫 Tickets

- Tickets are `BRNG-<NNN>` using the GitHub issue number padded to at least
  three digits. `BRNG-000` is reserved for the initial repository scaffolding
  and is retired after that PR merges.
- Issue titles use `BRNG-NNN: <simple present phrase>`; PR titles and commit
  subjects use `BRNG-NNN: <gerund phrase>`.
- Dependabot dependency updates use `BRNGDU: ` only.
- Every concrete ticket is a child of exactly one Stage partition epic and
  carries the matching `stage/N` label and `Stage N — <name>` milestone.
- Each ticket records `Spec task: TNNN` (or `none (reason)`),
  `Requirements:` (Stage-scoped IDs such as `FR-101`, `NFR-101`, `SC-101`, or
  `none (reason)`) and `Depends on:`.

## 📏 Pull Request Size and Shape

- One ticket per PR, at most 20 changed files and 800 added lines excluding
  `testdata/`. The `BRNG-000` bootstrap PR is exempt.
- Split larger work into follow-up tickets or stacked pull requests. When
  stacked pull requests are needed, use a native stack; only the current bottom
  open layer runs pull-request checks, and upper layers cancel their own
  workflow run until they become the bottom layer.
- PR descriptions follow the template: a short Summary (≤ 600 characters, at
  most three bullets), `Task:`, `Requirements:`, `Closes`/`Refs`, tick-box
  Testing items and brief Impact/Documentation notes.
- PRs are opened as drafts with all Testing tick boxes already ticked after
  local verification and documentation audit. Pull requests targeting `main`
  run checks while draft, except that GitHub native-stack upper layers cancel
  their own runs: a final cancellation-safe state-sync job marks the PR ready
  after every required job passes and returns a ready PR to draft after a
  failure. Dependabot opens its own updates ready for review and is skipped by
  the state sync; review them and merge only after CI.
- If review requests changes, return the PR to draft before editing, re-audit
  documentation and Testing boxes, then push; the next successful run marks it
  ready again.

## 🏷️ Stage Vocabulary

Delivery increments are **Stages**; Spec Kit's **Phase** vocabulary belongs
only to plan/task documents. Requirements use Stage-scoped IDs: Stage 1 is
`FR-101`…`FR-199`, Stage 2 `FR-201`…`FR-299`, with `001`–`099` reserved for
global requirements. Never renumber or reuse IDs.

## 📝 Style

- British English; Markdown headings at levels 1–3 start with an emoji.
- CLI commands and flags use fluent, descriptive full words rather than
  abbreviations (for example `bering schema format`, not `fmt`).
- `.yaml` for project-authored YAML; keep script and program logic in files.
- Functional Go and scripts ≤ 400 lines; tests ≤ 800 lines.
- Tests are required with behaviour changes, maintaining 100% statement
  coverage per included package.
- No copied third-party source, docs prose, fixtures or branding: independent
  clean-room design only.

## 🤝 Review and Merging

Agents and contributors open a pull request and stop; only the maintainer
merges. Passing checks make a PR ready for review, not complete.
