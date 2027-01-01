# 🤖 Agent Guidance

Read [CONTRIBUTING.md](./CONTRIBUTING.md), [DEVELOPMENT.md](./DEVELOPMENT.md),
[BRD.md](./BRD.md), [ARCHITECTURE.md](./ARCHITECTURE.md) and
[.specify/memory/constitution.md](./.specify/memory/constitution.md) before
making relevant changes.

## 🧭 Working Approach

- Work only from a ticket. Create or cite the issue before branching. Ticket
  identifiers are `BRNG-<NNN>` where `NNN` is the GitHub issue number padded to
  at least three digits. `BRNG-000` is reserved only for the initial
  repository scaffolding and must not be reused afterwards.
- Work stays within the current **Stage** in [BRD.md](./BRD.md). Delivery
  increments are Stages; "Phase" is reserved for Spec Kit plan/task structure.
- Use `/speckit-specify`, `/speckit-plan`, `/speckit-tasks` and
  `/speckit-implement` for substantial features, with review after the
  specification and plan. Keep changes focused and preserve unrelated work.
- One ticket maps to one spec task (`TNNN`). Keep pull requests to one
  ticket's work, at most 20 changed files and 800 added lines excluding
  `testdata/` (the `BRNG-000` bootstrap PR is exempt). Run
  `make check-pr-size`; split larger work into tickets or stacked pull
  requests.
- Open a pull request and stop there. Never merge, squash, rebase, or push to
  `main`. Open every human- or agent-authored PR as a draft with all Testing
  tick boxes already ticked, and complete the documentation audit before
  opening or updating it. Pull requests targeting `main` run checks while
  draft, except that GitHub native-stack upper layers cancel their own runs so
  only the current bottom open layer proceeds; the final workflow state-sync
  job marks a draft ready after every required job passes and returns a ready
  PR to draft after a failure.
- Commit subjects and PR titles start with `BRNG-<NNN>: <gerund phrase>`.
  Issue titles use `<BRNG-NNN>: <simple present/imperative phrase>`.
  Dependabot dependency updates use the `BRNGDU: ` prefix only.

## 🛠️ Implementation and Verification

- Keep command handlers thin; domain logic belongs in packages behind narrow
  interfaces. Never interpolate user input into SQL or shell strings.
- Run `gofmt`; add focused tests including failure cases. Every included
  package must pass the 100% statement coverage gate (main packages and
  generated code excluded).
- Keep functional Go files and `scripts/*.sh` at or below 400 lines and
  `*_test.go` files at or below 800 lines. Do not extend the baseline for new
  code.
- Put scripts and multi-line programs in standalone files under `scripts/` or
  `testdata/`; workflow and Makefile `run`/recipe lines must be single
  commands. Run `make check-inline-programs`.
- Use British English, emoji headings at levels 1–3 in Markdown, and `.yaml`
  for project-authored YAML files (managed/tool-required exceptions apply).
- Update documentation when verified behaviour changes. Never claim a feature
  is complete without evidence; keep planned, partial and verified states
  explicit.
- Never interpolate secrets or connection strings into logs, errors, fixtures
  or generated files. Redact userinfo and query secrets in diagnostics.

## 🔀 Pull Request Lifecycle

- Read [.agents/skills/sdd-template-pull-request-lifecycle/SKILL.md](./.agents/skills/sdd-template-pull-request-lifecycle/SKILL.md).
- Open draft PRs using the template; include `Task:`, `Requirements:` (Stage
  scoped IDs such as `FR-101`), `Closes`/`Refs` and ticked high-level Testing
  boxes before opening.
- Pull requests targeting `main` run checks while draft; the final
  cancellation-safe state-sync job marks the draft ready after all required
  jobs pass and converts a ready PR to draft after a failure. GitHub
  native-stack upper layers cancel their own runs until they become the bottom
  open layer.
- If review requests changes, return the PR to draft before editing, re-audit
  and keep Testing boxes truthful, then push; the next successful run marks it
  ready again. Dependabot PRs are skipped by the state sync.
