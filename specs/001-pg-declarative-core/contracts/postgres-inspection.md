# 🐘 Contract: PostgreSQL Inspection

**Feature**: `001-pg-declarative-core` |
**Requirements**: `FR-104`, `FR-105`, `FR-108`, `FR-109`, `SC-101`,
`SC-102`, `SC-103`

## 🎯 Scope

Defines what the PostgreSQL inspector reads, how it maps catalog state to the
shared relational model and canonical Bering HCL v1, and how it fails closed.

## 🔒 Connection and Safety

- Accepts `postgres://` or `postgresql://` URLs through `pgx/v5` (pure Go).
- Performs read-only catalog queries only (`SELECT` against `pg_catalog`);
  never executes DDL/DML, never creates objects and never mutates session
  state beyond read-only query settings.
- Redacts URL credentials and secret query parameters from diagnostics,
  including connection failures.
- Excludes system schemas (`pg_catalog`, `information_schema`, `pg_toast`,
  temporary schemas) from managed state.

## 📋 Inspected Object Coverage

| Object | Required attributes |
|---|---|
| Schema | Name, comment |
| Table | Schema, name, comment, ordered columns, primary key, foreign keys, unique constraints, checks, indexes |
| Column | Name, generic type (qualification/modifiers/array dimensions), nullability, default expression, identity or serial state, comment |
| Enum type | Schema, name, ordered values |
| Constraint | Name, type, ordered columns/references, FK actions, check expression |
| Index | Name, uniqueness, access method, columns/expressions, operator classes, sort/null ordering, include columns, predicate, comment where PostgreSQL exposes them |
| Sequence | Schema, name, data type, start/increment/min/max/cache/cycle, ownership, comment |
| Extension | Name, schema, version where exposed; member objects excluded |

## 🧬 Types and PostGIS

- Use `format_type(atttypid, atttypmod)` under a fixed `search_path` as the
  authoritative display, then parse with the generic type grammar preserving
  qualification, multi-word built-ins, quoted identifiers, typmods and array
  dimensions.
- Support `geometry(PointZ, 4326)`, `geography(Point, 4326)`,
  `geography[]`, `geometry(Point, 4326)[]` and other extension types without
  hard-coding PostGIS names.
- Index inspection preserves access methods (for example `gist`, `gin`,
  `btree`, `hash`, `brin`) and operator classes so spatial indexes round-trip.

## 🧷 Sequences, Serial and Extensions

- Serial-origin columns (owned sequence plus `nextval` default) render
  canonically as `serial`/`smallserial`/`bigserial`; implicit serial sequences
  are omitted from managed sequence output.
- Explicit sequences render as `sequence` blocks with ownership when present.
- Extension-owned members are excluded via dependency records (`pg_depend`
  with extension dependency), while columns referencing extension types are
  inspected normally.
- Extensions appear as `extension` declarations; Stage 1 does not create,
  upgrade or drop them on the target.

## 🛑 Fail-Closed Unsupported Objects

Managed user objects outside Stage 1 support cause inspection to fail with a
non-zero status, an actionable list naming the objects and no HCL output.
Detection covers at least:

- views and materialised views;
- foreign tables and partitioned tables/partitions;
- triggers and event triggers;
- row-level security enabled/forced tables and policies;
- non-extension-owned functions and procedures;
- standalone domains, composite types and range types;
- other unsupported relation kinds in user schemas.

## 🔁 Canonical Rendering and Round-Trip

- Render schemas and objects in deterministic sorted order with canonical
  attributes and no comments/timestamps/build metadata.
- Canonical type rendering is stable and reloadable; loading rendered HCL
  produces the same semantic model.
- Repeated inspections of an unchanged database produce byte-identical HCL.

## 🧪 Acceptance Checks

- Golden inspection tests with fixture catalogs cover all supported objects
  and attributes.
- Round-trip tests cover inspect → HCL → inspect equivalence for core objects,
  sequences/extensions and PostGIS spatial examples.
- Fail-closed tests cover each unsupported object class and credential
  redaction.
- Integration tests run against pinned PostgreSQL and PostGIS service
  containers; unit tests cover mapping logic with fixture data.
