# 🧭 Bering

Declarative and migration-friendly database schemas. Bering is named after
Vitus Bering and one of the most famous migrations in human history.

## ✨ Stage 1 Capabilities

- Author PostgreSQL schemas in **Bering HCL v1** with variables, `locals`,
  `for_each`, references and source-located diagnostics.
- Validate and canonically format `.hcl` and `.pg.hcl` schema files with
  `bering schema format`, including `--check` and `--var` overrides.
- Inspect live PostgreSQL databases read-only with `bering schema inspect`,
  rendering deterministic canonical HCL for schemas, tables, columns, types,
  constraints, indexes, sequences and extensions.
- Preserve PostgreSQL built-in, array and extension-provided types generically,
  including PostGIS spatial types, modifiers and GiST operator-class indexes.
- Fail closed on unsupported managed objects and redact credentials from
  diagnostics.
- Register engines through a tested boundary so the CLI stays free of SQL and
  PostgreSQL implementation imports.
- Build as a pure-Go binary for FreeBSD (`amd64`, `arm64`) first, with Windows,
  Linux and macOS support.

See the [Bering HCL v1 language specification](./docs/bering-hcl-v1.md) and
[CLI reference](./docs/cli-reference.md) for the schema language and commands.

## 🗺️ Roadmap

Delivery uses **Stages** recorded in [BRD.md](./BRD.md):

1. PostgreSQL declarative core, sequences/extensions and HCL
2. Declarative diff, plan and apply
3. Advanced PostgreSQL objects (views, functions, triggers, roles, RLS, data)
4. Versioned migrations and linting
5. CI integrations
6. Engine SDK and more relational engines
7. Non-relational engines (ScyllaDB, Redis)

The repository is currently in **Stage 1 — PostgreSQL declarative core and
HCL**. The binary provides `bering version`, `bering schema format` and
`bering schema inspect`; diff, plan, apply and later capabilities remain on
the roadmap.

## 🚀 Quick Start

Requires Go 1.26.5 to build from source. No database driver dependency or
runtime daemon is needed beyond the binary itself.

```sh
make build
./bin/bering version
./bin/bering schema format --check path/to/schema.pg.hcl
./bin/bering schema inspect --url "$DATABASE_URL" --output schema.pg.hcl
```

See the [Stage 1 quickstart](./specs/001-pg-declarative-core/quickstart.md)
for PostgreSQL, PostGIS, FreeBSD and Windows validation workflows.

## 🛠️ Development

See [DEVELOPMENT.md](./DEVELOPMENT.md) and [CONTRIBUTING.md](./CONTRIBUTING.md).
Run `make test` and `make coverage-gate` before opening a draft pull request.

## 📜 License and Third-Party Notices

Bering is licensed under BSD 3-Clause; see [LICENSE](./LICENSE). Dependency
versions, licences and upstream notices are recorded in
[THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md).
