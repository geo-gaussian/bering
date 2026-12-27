# 🛡️ Security Policy

## 🧭 Supported Versions

Bering is pre-1.0; only the latest main branch and latest release receive
security fixes.

## 🧱 Security Model

- Bering requires no root privileges; it connects only to configured database
  URLs.
- Destructive schema changes must be reported and confirmed before apply.
- Credentials, connection strings and tokens must be redacted from logs,
  errors, plans, fixtures and generated files.
- Database identifiers are quoted and never interpolated as raw SQL.
- Dependency licences are reviewed; code is clean-room and must not copy
  third-party source.

## ⚠️ Limitations and Safe Use

Always review generated plans before applying them to production databases.
Use dedicated least-privilege database roles for migrations. Do not commit
passwords or connection URLs containing secrets; use environment injection.

## 📣 Reporting a Vulnerability

Do not open a public issue for suspected vulnerabilities. Contact the
maintainers privately via the repository security advisory channel with steps
to reproduce and affected versions.

## 🤝 Development Practices

Follow [CONTRIBUTING.md](./CONTRIBUTING.md) and the constitution. Run
`scripts/quality-checks/sensitive-assets.sh` before attaching evidence or
fixtures.
