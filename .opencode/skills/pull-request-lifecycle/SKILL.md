---
name: pull-request-lifecycle
description: Follow the Bering pull-request lifecycle for ticket preparation, local verification, draft pull requests, CI checks, review feedback and promotion.
license: BSD-3-Clause
compatibility: Requires a Bering checkout with Git, GitHub CLI access and the repository verification tools.
---

# 🔄 Bering Pull-Request Lifecycle

Use this skill for every pull request. Read [AGENTS.md](../../../AGENTS.md),
[CONTRIBUTING.md](../../../CONTRIBUTING.md), [DEVELOPMENT.md](../../../DEVELOPMENT.md)
and [.github/pull_request_template.md](../../../.github/pull_request_template.md)
first.

## 🎫 Ticket and Branch Readiness

1. Work only from a concrete issue. Use `BRNG-<NNN>` based on the GitHub issue
   number (three digits minimum). `BRNG-000` is reserved for initial
   scaffolding only.
2. Issue titles use `BRNG-NNN: <simple present phrase>`. Record the Stage
   milestone, Stage label (`stage/N`), parent epic, `Spec task`,
   `Requirements` and `Depends on` fields.
3. Create the branch as `brng-<issue>/<short-slug>` from updated `main`.

## 🛠️ Implement and Verify Locally

1. Keep the change scoped to the ticket and preserve unrelated work.
2. Functional Go files and `scripts/*.sh` stay at or below 400 lines;
   `*_test.go` files at or below 800 lines.
3. Keep PRs within 20 changed files and 800 added lines excluding `testdata/`
   (the `BRNG-000` bootstrap PR is exempt). Split or stack larger work.
4. Add focused tests including failure cases. Included packages must reach
   100% statement coverage.
5. Put scripts and programs in files under `scripts/`; keep Makefile and
   workflow commands single-line.
6. Run relevant checks: spelling, formatting, YAML extensions, documentation
   links, file lengths, inline programs, platform builds, vet, tests and the
   coverage gate.

## 📝 Draft Pull Requests

1. Push the branch and open a **draft** PR using the template.
2. Title: `BRNG-<NNN>: <gerund phrase>`.
3. Include `Task:`, `Requirements:` (for example `FR-101` or
   `Requirements: none (bootstrap)`), `Closes`/`Refs`/`Part of #<issue>`, a
   concise Summary (≤ 600 characters, at most three bullets) and tick-box
   Testing items.
4. Never merge, squash, rebase or push to `main`. Stop once ready for
   maintainer review.

## ✅ Promote to Ready

Before marking ready: verify local checks for the current commit, audit
documentation for relevance, currency and consistency, tick every Testing box
truthfully, and read back the remote state. If review requests changes, return
the PR to draft before editing, then re-audit before marking ready again.
