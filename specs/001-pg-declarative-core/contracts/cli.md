# 🧰 Contract: CLI Commands and Output

**Feature**: `001-pg-declarative-core` |
**Requirements**: `FR-101`, `FR-102`, `FR-105`, `FR-106`, `FR-107`, `FR-111`,
`SC-102`

## 🎯 Scope

Defines the user-facing command surface, arguments, streams, exit status and
redaction rules for Stage 1. Commands use fluent full words; abbreviations
such as `fmt` are not accepted.

## 🧭 Command Tree

```text
bering schema inspect --url <postgres-url> [--output <path>]
bering schema format [--check] [--var name=value]... [paths...]
```

- `bering version` remains available from Stage 0.
- Unknown commands, flags or arguments fail with an actionable error naming
  the unknown element.

### 🔎 `bering schema inspect`

- **`--url <url>`** (required): a PostgreSQL connection URL using the
  `postgres://` or `postgresql://` scheme. Missing or unsupported scheme fails
  with an actionable error before connecting.
- **`--output <path>`** (optional): write canonical HCL to a file atomically;
  when omitted, write to stdout. Parent directory must exist; write errors
  are reported without partial files left behind.
- **Behaviour**: connects read-only, inspects all non-system schemas,
  validates and renders canonical Bering HCL v1. Unsupported managed objects
  fail the command with a non-zero status and a message listing them; no HCL
  is written to stdout or `--output`.
- **Credentials**: the URL and any error text are redacted before writing to
  stdout, stderr or a file. Userinfo and secret-like query values never
  appear.

### 🪄 `bering schema format`

- **`paths...`** (optional): one or more files or directories; when omitted,
  `.` is used. A directory yields its immediate `.hcl` and `.pg.hcl` files in
  lexical order; duplicate files resolved through multiple arguments are
  processed once. Explicit non-schema files are errors.
- **`--check`**: do not write files; exit 0 when all files are valid and
  already canonical, exit 1 when files are unformatted or invalid, and print
  the files that differ.
- **`--var name=value`** (repeatable): override declared input variables;
  unknown names, duplicate overrides or type conversion failures are errors.
- **Behaviour**: load-evaluate-validate-format all inputs; if any input has
  errors, write no files and exit non-zero with sorted diagnostics. When
  valid and not `--check`, write changed files atomically and leave unchanged
  files untouched. Formatting preserves comments and is idempotent.
- **Strings and values**: values are converted to the declared variable type
  when present; without a declared type, a value that parses as an HCL
  literal uses that type and a bare value is a string.

## 📤 Streams, Exit Status and Diagnostics

- Normal output goes to stdout; diagnostics and errors go to stderr.
- Exit status: `0` success; non-zero on validation, usage, connection,
  inspection or write failure. `--check` uses non-zero for differences.
- Diagnostics are rendered in a stable format including severity, file path,
  line, column, message and optional hint. Ordering is deterministic across
  platforms and LF/CRLF inputs.
- Secrets and credentials are never printed; redaction is applied to every
  error path before rendering.

## 🧪 Acceptance Checks

- Missing `--url`, unsupported URL scheme and unknown flags fail before any
  database connection.
- Valid fixtures format to byte-identical output across repeated runs and
  platforms; a second run changes nothing; `--check` reports dirty files.
- Invalid fixtures produce no file rewrites and include file/line/column.
- Inspection of a supported database writes canonical HCL to stdout or
  `--output`; unsupported objects fail closed with no partial output.
- A failure message never contains a password from the URL.
