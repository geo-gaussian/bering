# 🧾 Stage 1 Exit Evidence

**Feature**: `001-pg-declarative-core` |
**Spec**: [spec.md](./spec.md) |
**Plan**: [plan.md](./plan.md) |
**Validated revision**: `532b1b27ea25723b3187ce74c02feadfdaf82cd1`
(2026-12-31 UTC)

## 🎯 Scope

This document records end-to-end verification of Stage 1 requirements
`FR-101`–`FR-111` and success criteria `SC-101`–`SC-104`. Code under test
matches the validated revision; follow-up changes on the validation branch
are evidence, documentation and task-checkbox updates only.

## 🧪 Local Quality Gates

| Gate | Result |
|---|---|
| Formatting, YAML extensions, docs links, file lengths, inline programs and line lengths | Passed |
| `make check-platforms` | Passed for FreeBSD, Windows, Linux and macOS targets |
| `make vet` | Passed |
| `make test` | Passed with `-race` |
| `make coverage-gate` | 100.0% statement coverage in every included package |
| Panini spelling check | 0 issues across 269 files |
| `go mod verify` | All modules verified |
| `make docs` | Regenerated `docs/cli-reference.md` and man pages with no unexpected diff |

Local checks covered `command`, `engines/postgres`, `internal/docgen`,
`internal/testdb`, `pkg/engine`, `pkg/hcl`, `pkg/redact`, `pkg/relational` and
`pkg/schema`.

## 🐘 Database Integration Validation

Local disposable containers matched the pinned CI tags:

| Service | Image | Observed server | Local port |
|---|---|---|---|
| PostgreSQL | `postgres:16-alpine` | PostgreSQL 16.16 | 55432 |
| PostgreSQL with PostGIS | `postgis/postgis:16-3.4` | PostgreSQL 16.4, PostGIS 3.4.3 | 55433 |

With `BERING_TEST_DATABASE_URL` and `BERING_TEST_POSTGIS_URL` pointing at
those containers, the following passed:

- `go test -race -count=1 -v ./engines/postgres -run Integration`
  - `TestExtensionsAndSequencesInspectionIntegration` — PASS
  - `TestUnsupportedObjectsInspectionIntegration` — PASS
  - `TestPostGISInspectionIntegration` — PASS
  - `TestCoreSchemaInspectionIntegration` — PASS
- Full `go test -race -count=1 ./...` with both integration variables set.

The integration tests verify PostgreSQL and PostGIS inspection match the
golden HCL fixtures, repeated inspection is byte-identical, canonical output is
formatter-stable and reloading golden HCL reproduces the inspected semantic
model.

## 🪄 CLI Quickstart Validation

The binary built from the validated revision passed the quickstart scenarios:

- `bering version` printed build metadata; `bering schema --help` listed
  `format` and `inspect` and rejected the abbreviation `fmt`.
- `schema format --check` reported an unformatted fixture with non-zero exit;
  `schema format` produced canonical output matching `canonical.hcl`; a second
  `--check` exited zero.
- Invalid syntax produced a source-located `file:line:column` diagnostic,
  exited non-zero and left the input file byte-identical.
- LF and CRLF fixtures both formatted to byte-identical output matching
  `valid.expected.hcl`.
- `schema format --var label=production --var enabled=false` validated
  variables, `locals` and `for_each`, formatted the fixture and passed a
  follow-up `--check`.
- PostgreSQL inspection via stdout and `--output` produced identical bytes
  matching `core.golden.hcl`; repeated inspection matched; `schema format
  --check` passed on the inspected output.
- PostGIS inspection matched `postgis.golden.hcl`, repeated identically,
  passed `schema format --check`, and preserved `geometry(PointZ, 4326)`,
  `geography(Polygon, 4326)`, GiST access methods and spatial operator
  classes.
- `scripts/stage1-smoke.sh BINARY DATABASE_URL` passed against seeded
  PostgreSQL.
- Inspecting a database with unsupported objects exited non-zero, listed the
  unsupported objects and wrote no stdout or `--output` file.
- Inspecting an unreachable URL containing userinfo and query credentials
  exited non-zero with neither secret present in stdout or stderr.

## 🖥️ Platform CI Evidence

GitHub Actions run
[`53052767858`](https://github.com/geo-gaussian/bering/actions/runs/53052767858)
on validated revision `532b1b27ea25723b3187ce74c02feadfdaf82cd1` completed
successfully:

| Job | Result | Evidence |
|---|---|---|
| Test | Success | [Job 164278930155](https://github.com/geo-gaussian/bering/actions/runs/53052767858/job/164278930155) ran PostgreSQL 16 and PostGIS 16 services with `make coverage-gate` |
| FreeBSD smoke (amd64) | Success | [Job 164279362075](https://github.com/geo-gaussian/bering/actions/runs/53052767858/job/164279362075) ran `scripts/stage1-smoke.sh` in a FreeBSD 14.5 VM against seeded PostgreSQL |
| Windows build and test | Success | [Job 164279362085](https://github.com/geo-gaussian/bering/actions/runs/53052767858/job/164279362085) ran `go build`, `go test`, CLI build and `scripts/stage1-smoke.sh` fixture checks |
| Lint | Success | [Job 164278930110](https://github.com/geo-gaussian/bering/actions/runs/53052767858/job/164278930110) checked formatting, docs links, line/file limits, inline programs, platforms and vet |
| Spelling | Success | [Job 164278930258](https://github.com/geo-gaussian/bering/actions/runs/53052767858/job/164278930258) checked spelling |

The FreeBSD and Windows jobs verify runtime behaviour on `amd64` runners;
`make check-platforms` verifies cross-builds for FreeBSD and Windows `arm64`
alongside Linux and macOS targets.

## 📋 Requirement and Success Criteria Traceability

| ID | Evidence | Tickets |
|---|---|---|
| FR-101 | HCL loading/decoder tests in `pkg/hcl` and `engines/postgres`, plus CLI format validation | [#28], [#31], [#32], [#34] |
| FR-102 | Variable, expression, `for_each` and reference tests; quickstart variable scenario | [#29], [#30], [#31] |
| FR-103 | Engine registry/contracts, fake-engine dispatch and CLI import-boundary tests | [#25], [#43], [#50] |
| FR-104 | PostgreSQL catalog inspection unit tests and core schema integration test | [#36], [#37], [#38], [#39], [#45] |
| FR-105 | Canonical writer tests, inspect command tests and core/extension/PostGIS golden round-trips | [#35], [#43], [#45], [#46], [#47] |
| FR-106 | Full-word CLI tests, formatter fixtures, invalid-input diagnostics and CRLF/LF parity | [#12], [#33], [#34], [#48] |
| FR-107 | FreeBSD VM and Windows CI jobs, cross-platform builds and LF/CRLF fixture tests | [#48], [#49], [#52] |
| FR-108 | Sequence/extension inspection unit tests, extension integration test and extension-owned exclusion | [#40], [#46] |
| FR-109 | Type parser fixtures, canonical type tests and PostGIS spatial type/index integration | [#24], [#41], [#47] |
| FR-110 | Independently authored and reviewed [Bering HCL v1 specification](../../docs/bering-hcl-v1.md) | [#27] |
| FR-111 | Fluent command naming, comment-preserving formatter, actionable diagnostics and CLI docs | [#12], [#26], [#33], [#34] |
| SC-101 | `TestCoreSchemaInspectionIntegration` and quickstart PostgreSQL inspection | [#45] |
| SC-102 | Repeated inspection, LF/CRLF parity, fixture determinism and FreeBSD/Windows smoke jobs | [#48], [#49] |
| SC-103 | `TestPostGISInspectionIntegration` and quickstart spatial inspection | [#47] |
| SC-104 | Reviewed language specification, golden fixtures and formatter/diagnostic test corpus | [#27], [#33], [#48] |

[#12]: https://github.com/geo-gaussian/bering/issues/12
[#24]: https://github.com/geo-gaussian/bering/issues/24
[#25]: https://github.com/geo-gaussian/bering/issues/25
[#26]: https://github.com/geo-gaussian/bering/issues/26
[#27]: https://github.com/geo-gaussian/bering/issues/27
[#28]: https://github.com/geo-gaussian/bering/issues/28
[#29]: https://github.com/geo-gaussian/bering/issues/29
[#30]: https://github.com/geo-gaussian/bering/issues/30
[#31]: https://github.com/geo-gaussian/bering/issues/31
[#32]: https://github.com/geo-gaussian/bering/issues/32
[#33]: https://github.com/geo-gaussian/bering/issues/33
[#34]: https://github.com/geo-gaussian/bering/issues/34
[#35]: https://github.com/geo-gaussian/bering/issues/35
[#36]: https://github.com/geo-gaussian/bering/issues/36
[#37]: https://github.com/geo-gaussian/bering/issues/37
[#38]: https://github.com/geo-gaussian/bering/issues/38
[#39]: https://github.com/geo-gaussian/bering/issues/39
[#40]: https://github.com/geo-gaussian/bering/issues/40
[#41]: https://github.com/geo-gaussian/bering/issues/41
[#43]: https://github.com/geo-gaussian/bering/issues/43
[#45]: https://github.com/geo-gaussian/bering/issues/45
[#46]: https://github.com/geo-gaussian/bering/issues/46
[#47]: https://github.com/geo-gaussian/bering/issues/47
[#48]: https://github.com/geo-gaussian/bering/issues/48
[#49]: https://github.com/geo-gaussian/bering/issues/49
[#50]: https://github.com/geo-gaussian/bering/issues/50
[#52]: https://github.com/geo-gaussian/bering/issues/52
