---
name: docs-compatibility
description: Use when updating README, architecture, CLI reference, compatibility tables or badges, or auditing documentation links, British English, heading styles and generated documentation checks.
license: BSD-3-Clause
compatibility: Requires a Bering checkout with Go, the repository documentation checks and Panini for spelling checks.
---

# 📚 Documentation and Compatibility Workflow

Read [AGENTS.md](../../../AGENTS.md), [CONTRIBUTING.md](../../../CONTRIBUTING.md),
[DEVELOPMENT.md](../../../DEVELOPMENT.md), [README.md](../../../README.md) and
[ARCHITECTURE.md](../../../ARCHITECTURE.md) first.

## 🔄 Currency and Evidence

- Update documentation whenever verified behaviour changes. Never claim a
  feature is complete or supported without unit, fixture and integration
  evidence. Keep planned, partial and out-of-scope rows explicit.
- Compatibility claims use independent clean-room evidence only: no copied
  third-party source, prose, fixtures or branding. Do not describe unverified
  HCL blocks as supported.
- `docs/cli-reference.md` and man pages are generated from the Cobra command
  tree. Run `make docs` after command, flag or help changes and inspect the
  generated diff; do not hand-edit generated content.

## 📝 Style and Checks

- British English; every heading at levels 1–3 starts with a relevant emoji.
- Relative links for repository documents; use itemised lists for references.
- Run `make check-docs check-spelling check-yaml-ext` and the relevant link
  checks. Documentation-only changes must still pass all non-runtime checks.
