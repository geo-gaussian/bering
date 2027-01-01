# 🚀 Quickstart and Validation: Stage 1 — PostgreSQL Declarative Core and HCL

**Feature**: `001-pg-declarative-core` |
**Spec**: [spec.md](./spec.md) |
**Plan**: [plan.md](./plan.md)

## 🎯 Purpose

A runnable guide for validating Stage 1 end to end once implemented. It is
not an implementation guide; contracts and data model hold detailed
expectations.

## 🧰 Prerequisites

- Go 1.26.5, Node.js 24 and pnpm for repository checks.
- A PostgreSQL server for inspection (`postgres://` URL).
- A PostgreSQL server with the PostGIS extension for spatial validation.
- FreeBSD (`amd64`/`arm64`) and Windows (`amd64`/`arm64`) machines or CI
  runners for platform validation.
- No Docker or PostGIS installation is required on the machine running Bering;
  containers below are only one convenient way to obtain test databases.

## 🧪 Local Checks

```sh
make check-spelling
make check-format
make check-yaml-ext
make check-docs
make check-file-length
make check-inline-programs
make check-platforms
make vet
make test
make coverage-gate
```

All checks must pass with 100% per-package statement coverage.

## 🛠️ Build and Smoke Test

The examples below assume `bering` is on `PATH`. After building from source,
either install it with `make install` or add the repository `bin/` directory
to `PATH` (`export PATH="$PWD/bin:$PATH"` on Unix shells; on Windows
PowerShell use `$env:Path = "$PWD\bin;$env:Path"` after the build produces
`bin\bering.exe`).

```sh
make build
export PATH="$PWD/bin:$PATH"
bering version
bering schema --help
```

Expected: version metadata is printed; `schema` lists the fluent command names
`format` and `inspect` (never `fmt`).

## 🪄 Validate Bering HCL v1 Formatting

Create a fixture directory with a valid schema (and invalid examples for
negative checks), then run:

```sh
bering schema format --check path/to/fixture
bering schema format path/to/fixture
bering schema format --check path/to/fixture
```

Expected: the first `--check` reports differences if the fixture is not
canonical; the format command rewrites files atomically; the second `--check`
exits 0 with no changes. An invalid fixture exits non-zero with file, line,
column and message diagnostics and leaves files untouched. Formatting with
LF and CRLF line endings produces byte-identical output.

Validate variables and `for_each` with a fixture using variables, `locals`
and a repeated block:

```sh
bering schema format --check --var environment=production path/to/fixture
```

## 🐘 Validate PostgreSQL Inspection

Start a disposable PostgreSQL server (for example a pinned official
PostgreSQL container) and seed a database with multiple schemas, tables,
columns, defaults, identity/serial columns, comments, primary keys, foreign
keys, unique/check constraints, indexes, an enum type, a sequence and an
installed extension. Then inspect:

```sh
bering schema inspect --url "postgres://user:password@host:5432/db" > schema.pg.hcl
bering schema inspect --url "postgres://user:password@host:5432/db" --output schema.pg.hcl
```

Expected: deterministic canonical Bering HCL v1 is emitted; repeating the
command produces byte-identical output; `schema format --check schema.pg.hcl`
passes; loading the file yields the same semantic model. Extension-owned
functions/types do not appear as managed objects.

## 🌉 Validate PostGIS Spatial Inspection

Use a PostgreSQL server with PostGIS installed, create columns
`geometry(PointZ, 4326)`, `geography(Point, 4326)`, an array of an extension
type and a GiST spatial index, then run `bering schema inspect`. Expected:
schema-qualified/typed modifiers, array dimensions, `gist` access method and
operator classes round-trip; extension-owned PostGIS objects are omitted;
inspection fails closed with a clear error when the database also contains a
view, trigger, function or policy (unsupported Stage 1 objects).

## 🧭 Automated Integration Tests

Set the integration environment variables (skipped cleanly when unset):

```sh
BERING_TEST_DATABASE_URL="postgres://user:password@host:5432/test" go test ./...
BERING_TEST_POSTGIS_URL="postgres://user:password@host:5432/postgis" go test ./...
```

CI runs these against pinned PostgreSQL and PostGIS service containers and
also runs unit/fixture checks on FreeBSD VM and Windows runners.

## 🛡️ Negative and Safety Checks

- Inspect with a bad URL containing a password and confirm the password never
  appears in stderr or stdout.
- Inspect a database containing a view, trigger or function and confirm the
  command fails closed with an actionable list and emits no HCL.
- Run `bering schema format --check` on an invalid fixture and confirm
  non-zero exit and no file changes.
- Run formatting on FreeBSD and Windows with LF and CRLF fixtures and compare
  outputs byte-for-byte.

## 🚪 Stage 1 Exit Evidence

Stage 1 validation results are recorded in [evidence.md](./evidence.md),
including the PostgreSQL/PostGIS integration results, local quickstart
checks, FreeBSD VM smoke output, Windows job output, byte-identical fixture
checks, documentation/CLI reference currency (`make docs`) and requirement
traceability for `FR-101`–`FR-111` and `SC-101`–`SC-104`.
