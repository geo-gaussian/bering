---
name: cli-command
description: Use when adding or changing Bering Cobra commands, flags, argument validation, output, tests or generated CLI documentation.
license: BSD-3-Clause
compatibility: Requires a Bering checkout with Go and the repository check tools.
---

# 🧰 Bering CLI Command Workflow

Read [AGENTS.md](../../../AGENTS.md), [CONTRIBUTING.md](../../../CONTRIBUTING.md),
[DEVELOPMENT.md](../../../DEVELOPMENT.md) and the relevant specification first.
Load the `pull-request-lifecycle` skill for ticket, branch and PR rules.

## 📁 File Placement and Registration

1. Keep command handlers thin in `command/`; validate arguments, delegate to a
   package behind a narrow interface, and render to command streams.
2. Build commands in factories (`NewRootCommand`) so tests and docgen can
   construct the tree without global state.
3. Domain logic lives in domain packages (`pkg/...`, `engines/...`,
   `internal/...`), never in `command/`. No SQL table concepts belong in the
   command layer; engine contracts live under `pkg/engine`.
4. Put test seams in package variables, and test handlers with fakes that
   never touch a live database or network.

## ✅ Validation and Error Handling

1. Declare Cobra argument constraints and guard handlers called directly in
   tests.
2. Validate flags and flag combinations before doing any work; errors must
   name the offending flag or argument.
3. Return errors with `%w` so callers can use `errors.Is`; do not print
   diagnostics and return errors. Normal output goes to
   `cmd.OutOrStdout()`, diagnostics to `cmd.ErrOrStderr()`.
4. Redact credentials, connection URLs and tokens from diagnostics and logs.
5. Never interpolate user input into SQL or shell strings; engines quote
   identifiers safely and return structured errors.

## 🧪 Tests and Docs

1. Test command registration, flags, success, validation failures, dependency
   failures and exact output; reset global state between tests.
2. Maintain 100% statement coverage for `command/` and any new package, and
   keep files within length limits.
3. `make docs` regenerates `docs/cli-reference.md` and man pages from command
   metadata. Never hand-edit generated reference content; update
   documentation when command behaviour changes.
4. Run `make vet check-format check-docs check-yaml-ext check-inline-programs
   check-file-length check-platforms test coverage-gate` as applicable.
