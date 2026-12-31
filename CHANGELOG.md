# 📜 Changelog

## 🚀 Unreleased — Stage 1 PostgreSQL Declarative Core and HCL

### ✨ Added

- Independently specified Bering HCL v1 language with loading, variables,
  `locals`, `for_each`, expressions, references, source-located diagnostics
  and comment-preserving canonical formatting.
- `bering schema format` with validation, `--check`, `--var`, directory
  discovery, atomic writes and deterministic LF/CRLF handling.
- `bering schema inspect` for read-only PostgreSQL inspection into canonical
  HCL, covering schemas, tables, columns, constraints, indexes, enums,
  sequences, extensions and PostGIS spatial types and indexes.
- Generic PostgreSQL type model with built-in, array, schema-qualified,
  typmod and extension-provided type round-tripping.
- Fail-closed detection of unsupported managed objects and shared credential
  redaction for URLs and diagnostics.
- Engine registry, capability traits, operation contracts and optional
  validation/rendering hooks with fake-engine and import-boundary tests.
- Environment-gated PostgreSQL/PostGIS integration harness, golden fixtures,
  FreeBSD VM and Windows smoke tests, and Stage 1 quality checks.
- Stage 1 exit validation evidence covering local PostgreSQL/PostGIS
  round-trips and FreeBSD/Windows CI runs.

## 🏁 Stage 0 — Bootstrap

### ✨ Added

- Spec Kit project configuration and Bering constitution.
- Stage-based BRD, architecture, glossary and contributor documentation.
- Minimal `bering` CLI with `version`, docgen for CLI reference and man pages.
- Quality checks for coverage, formatting, docs, YAML extensions, file
  lengths, inline programs, cross-platform builds and pull requests.
- Issue/PR templates, OpenCode skills and CI skeletons for GitHub and Forgejo.
