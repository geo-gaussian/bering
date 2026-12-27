# 🧪 Test Fixtures

Golden fixtures live under the owning package's `testdata/` directory. Each
fixture records its provenance: source database or tool version, the command
used to capture it and the date. Fixture captures and refreshes are separate
reviewed changes from behaviour changes.

Planned fixture sets for Stage 1 and later:

- Bering HCL schema fixtures (source files and canonical output).
- PostgreSQL catalog snapshots per major version for inspection tests.
- Rendered SQL golden plans.
