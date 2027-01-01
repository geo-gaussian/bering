# 🛠️ Development Guide

## 🧰 Setup

Requires Go 1.26.5, POSIX `sh`, `make` and `awk`. Spec Kit managed assets live
under `.specify/` and are initialised with the `opencode` integration.

Spelling is checked in GitHub CI through the pinned Panini reusable workflow.
To run `make check-spelling` locally, install Bun 1.5.0 and link the Panini CLI
from a Panini checkout. The Forgejo workflow omits spelling because Panini
currently exposes a GitHub Actions reusable workflow.

## 🧱 Repository Layout

- `main.go` composition root registers built-in engines through `pkg/engine`
  and runs `command.Execute`.
- `command/` contains thin Cobra commands (`version`, `schema format`,
  `schema inspect`) that resolve engines and call engine contracts only.
- `pkg/schema/` holds the engine-neutral object graph, addresses and
  diagnostics.
- `pkg/engine/` holds the registry, capabilities, operation contracts,
  validation/render hooks and unsupported-operation errors.
- `pkg/hcl/` implements Bering HCL v1 loading, evaluation, references,
  diagnostics, formatting and canonical relational writing.
- `pkg/relational/` holds shared relational objects, validation and the generic
  type parser.
- `pkg/redact/` redacts URL credentials and secret values from diagnostics.
- `engines/postgres/` owns PostgreSQL dialect blocks, read-only catalog
  inspection, validation and rendering.
- `internal/docgen/` generates the CLI reference and man pages;
  `internal/testdb/` gates integration tests; `scripts/` holds build, install,
  smoke and quality-check programs.
- Golden fixtures live under per-package `testdata/` directories.

## ✅ Checks

```sh
make check-spelling
make check-format
make check-yaml-ext
make check-docs
make check-file-length
make check-inline-programs
make check-line-length
make check-platforms
make vet
make test
make coverage-gate
make check-pr-size
```

- `make docs` regenerates `docs/cli-reference.md` and man pages from the
  Cobra command tree.
- `make coverage-gate` enforces 100% statement coverage per included package
  (main packages and generated code excluded).
- `make check-platforms` cross-compiles FreeBSD (primary), Windows, Linux and
  macOS targets.
- `make check-pr-size` enforces the 20-file and 800-added-line pull request
  limit.

## 🧪 Integration Tests

PostgreSQL and PostGIS integration tests are gated by environment variables and
skip cleanly when unset. Invalid or unsupported configured URLs fail tests.

```sh
BERING_TEST_DATABASE_URL="postgres://user:password@host:5432/test" \
  go test -race -count=1 ./...
BERING_TEST_POSTGIS_URL="postgres://user:password@host:5432/postgis" \
  go test -race -count=1 ./...
```

Normal unit tests never require Docker, Python or a database daemon. GitHub CI
runs both suites against pinned `postgres:16-alpine` and
`postgis/postgis:16-3.4` service containers. Locally, any PostgreSQL 16 and
PostGIS server matching those URLs is sufficient; seed scripts under
`engines/postgres/testdata/integration/` reset fixture schemas between runs.
See [the Stage 1 quickstart](./specs/001-pg-declarative-core/quickstart.md)
for container and validation examples.

## 🖥️ Platform Verification

- `make check-platforms` cross-builds and vets FreeBSD, Windows, Linux and
  macOS targets with `CGO_ENABLED=0` release builds.
- GitHub CI runs `scripts/stage1-smoke.sh` on a FreeBSD 14.5 VM (with seeded
  PostgreSQL inspection) and on Windows after building and testing.
- `scripts/stage1-smoke.sh BINARY [DATABASE_URL]` can be run locally against a
  built binary to check formatting, `--check`, atomic rewrite and optional
  database inspection.

Repository-specific project skills live under `.opencode/skills/`. Portable
skills owned by `geo-gaussian/sdd-template` and `geo-gaussian/joyce` are
installed under `.agents/skills/` with provenance metadata and must not be
edited locally.

## 🧭 Spec-Driven Work

1. Read the Stage in [BRD.md](./BRD.md) and the constitution.
2. Use `/speckit.specify` and review the specification.
3. Use `/speckit.clarify` when requirements are ambiguous.
4. Use `/speckit.plan`, review the plan, then `/speckit.tasks` and review the
   task list.
5. Implement via `/speckit.implement`, one ticket per task.

Spec Kit assets (`.specify/templates/`, `.specify/scripts/`,
`.specify/workflows/`, `.specify/integrations/` and `.opencode/commands/`) are
managed; keep project customisations in project-owned paths. Feature
directories use sequential numbering under `specs/NNN-name/`. Spec Kit
"Phase" labels inside `plan.md`/`tasks.md` are internal and distinct from BRD
Stages.

## 📬 Pull Request Lifecycle

1. Create or cite the ticket; create a branch `brng-<issue>/<short-slug>`.
2. Implement, test and run relevant checks locally.
3. Push and open a draft PR using the template with `Task:`,
   `Requirements:`, `Closes`/`Refs`, Summary, Testing and Impact sections.
4. Audit documentation for relevance, currency and consistency, and tick all
   Testing boxes before opening the PR because the description check requires
   them even in drafts.
5. Pull requests targeting `main` run checks while draft. A final
   cancellation-safe `pull-request-state` job marks the draft ready when every
   required job succeeds and returns a ready PR to draft when any required job
   fails; it skips cancelled runs, non-`main` targets, fork PRs and Dependabot
   updates. On GitHub a leading `stack-gate` job reads native stack metadata
   and lets only the current bottom open layer proceed; upper stack layers
   cancel their own workflow run until they become the bottom layer. Forgejo
   has no native stack metadata and keeps its direct `main` branch filter.
6. If review requests changes, return the PR to draft before editing, re-audit
   documentation and Testing boxes, then push; the next successful run marks
   it ready again.
7. Never merge, squash, rebase or push to `main`.

## 📝 Documentation Style

- British English; emoji headings at levels 1–3.
- Relative links for repository documents; keep generated CLI reference in
  sync with `make docs`.
- Update `README.md`, `ARCHITECTURE.md` as-built notes and `DEVELOPMENT.md`
  whenever verified commands, packages, platform behaviour or limitations
  change.
- Keep `docs/bering-hcl-v1.md` aligned with the implemented language and
  upgrade `THIRD_PARTY_NOTICES.md` whenever `go.mod` dependencies or versions
  change.
- Never state unverified behaviour as supported.

## 🪝 Optional Git Hook

Install the pre-commit hook with `ln -s ../../.githooks/pre-commit
.git/hooks/pre-commit` (or `git config core.hooksPath .githooks`).

## 🧾 Templates

Issue and PR templates live under `.github/`. Keep their sections and
checklists intact; do not manually wrap issue or PR prose to a fixed width.

## 🚀 Releases

Release builds are pure Go (`CGO_ENABLED=0`), FreeBSD first (`amd64`, `arm64`)
with Windows, Linux and macOS targets. Version metadata is injected via
ldflags in `scripts/build.sh`.
