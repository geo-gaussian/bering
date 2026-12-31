# 🧭 Bering

Declarative and migration-friendly database schemas, written in Go and
distributed as a single native binary.

## 🚀 Status

Stage 1 — PostgreSQL declarative core and HCL. The CLI provides
`bering schema format` for validation and canonical formatting of Bering HCL
v1 files, and `bering schema inspect` for read-only PostgreSQL inspection into
canonical HCL, including sequences, extensions and PostGIS spatial types.
Diff, plan, apply and later Stage capabilities are planned in
[BRD.md](https://github.com/geo-gaussian/bering/blob/main/BRD.md).

## 🔗 Links

- [Repository](https://github.com/geo-gaussian/bering)
- [Development guide](https://github.com/geo-gaussian/bering/blob/main/DEVELOPMENT.md)
- [Architecture](https://github.com/geo-gaussian/bering/blob/main/ARCHITECTURE.md)
- [Stage 1 quickstart](https://github.com/geo-gaussian/bering/blob/main/specs/001-pg-declarative-core/quickstart.md)
- [CLI reference](https://github.com/geo-gaussian/bering/blob/main/docs/cli-reference.md)
- [Bering HCL v1 language specification](bering-hcl-v1.md)
- [Third-party notices](https://github.com/geo-gaussian/bering/blob/main/THIRD_PARTY_NOTICES.md)
