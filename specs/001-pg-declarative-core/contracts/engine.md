# 🔌 Contract: Engine Boundary

**Feature**: `001-pg-declarative-core` |
**Requirements**: `FR-101`, `FR-103`, `FR-109`, `FR-110`, `SC-101`, `SC-102`

## 🎯 Purpose

The engine boundary connects the engine-neutral core and CLI to
database-specific dialects and future engines without leaking SQL, table or
PostgreSQL concepts into `pkg/schema`, `pkg/hcl` or `command/`.

## 🧱 Registration

- An engine registers a unique lowercase identifier, URL schemes, file
  suffixes, dialect metadata, HCL block decoders and optional operation
  implementations.
- Registration rejects empty/invalid identifiers, duplicate identifiers and
  duplicate URL schemes or file suffix claims with clear errors.
- The CLI resolves an engine from a URL scheme (inspection) or file suffix
  (schema loading) and fails actionably for unknown engines or suffixes.
- Built-in engines (PostgreSQL in Stage 1) register through the same public
  boundary used by fakes and future external engines.

## 🧩 Operation Contracts

Optional interfaces keep Stage 1 focused while fixing extension points:

| Contract | Stage 1 | Purpose |
|---|---|---|
| `Inspector` | PostgreSQL implements | Read live state into the engine's schema model and render canonical HCL |
| `Differ` | Contract only | Compare desired and inspected state into reviewable changes (Stage 2) |
| `Planner` | Contract only | Turn changes into ordered operations/SQL with capability awareness (Stage 2) |
| `Applier` | Contract only | Execute plans safely with confirmation metadata (Stage 2) |

Calling an unimplemented operation returns an actionable
unsupported-operation error; it must not panic or silently succeed.

## 🏷️ Capabilities and Metadata

- Capabilities declared by an engine: `transactional`,
  `asynchronous`, `eventually_consistent`, `retry_safe`, `inspect_complete`,
  `destructive_changes`.
- Stage 1 PostgreSQL declares `transactional = true` and
  `inspect_complete = true` for its supported object set; other capabilities
  reflect truthful limitations of the engine.
- Capability flags are metadata and validation inputs; they do not replace
  runtime checks in future Stage 2 plans.

## 🪢 HCL Integration

- Engines own their block vocabulary, attribute schemas, type syntax and
  validation hooks; the HCL loader owns parsing, evaluation, `for_each`,
  references, diagnostics and formatting.
- Block names and attributes are registered with the dialect, not hard-coded
  in `pkg/hcl`.
- Engine diagnostics use the shared diagnostic type and must include source
  locations when tied to input.

## 🚫 Boundary Rules

- `command/` accepts flags/arguments, resolves an engine, invokes a contract
  and renders output; it must not contain SQL strings, catalog queries or
  table/column logic.
- PostgreSQL identifiers, pgx types and SQL expressions stay inside
  `engines/postgres` (and generic relational fields in `pkg/relational`).
- Engine implementations do not read environment secrets directly; credential
  handling comes from the user-facing configuration/URL and passes through the
  shared redactor.

## 🧪 Acceptance Checks

- Fake engine registered in tests can be resolved and invoked through the
  CLI contract without modifying `command/`.
- Duplicate registration and unknown engine lookups produce typed/actionable
  errors.
- Static boundary tests or package imports assert the core packages do not
  import `engines/postgres` or `pgx`.
- Capability metadata and unimplemented-operation errors are unit-tested.
