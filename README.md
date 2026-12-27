# 🧭 Bering

Declarative and migration-friendly database schemas. Bering is named after
Vitus Bering and one of the most famous migrations in human history.

## ✨ Intended Features

- Declarative schemas written in Bering HCL for relational engines, including
  extension-provided types such as PostGIS spatial columns.
- Inspection of live databases into canonical HCL.
- Safe diff, plan and apply workflows with explicit destructive-change
  handling.
- Versioned migrations with linting.
- A modular engine boundary for community and additional database engines.
- Native FreeBSD-first distribution, with Windows, Linux and macOS support.

See the [Bering HCL v1 language specification](./docs/bering-hcl-v1.md) for the schema language design.

## 🗺️ Roadmap

Delivery uses **Stages** recorded in [BRD.md](./BRD.md):

1. PostgreSQL declarative core, sequences/extensions and HCL
2. Declarative diff, plan and apply
3. Advanced PostgreSQL objects (views, functions, triggers, roles, RLS, data)
4. Versioned migrations and linting
5. CI integrations
6. Engine SDK and more relational engines
7. Non-relational engines (ScyllaDB, Redis)

The repository is currently at **Stage 0 — bootstrap**. The CLI skeleton only
provides `bering version`; schema features are not implemented yet.

## 🛠️ Development

See [DEVELOPMENT.md](./DEVELOPMENT.md) and [CONTRIBUTING.md](./CONTRIBUTING.md).
Run `make test` and `make coverage-gate` before opening a draft pull request.

## 📜 License

BSD 3-Clause. See [LICENSE](./LICENSE).
