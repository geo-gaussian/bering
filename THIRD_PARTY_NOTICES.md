# 📜 Third-Party Notices

Bering is licensed under the BSD 3-Clause License (see `LICENSE`). This file
records the third-party Go modules required by the current `go.mod` revision,
their versions and licences. Full licence texts are distributed with each
upstream module and must be included in release artefacts that bundle their
code.

## 🧩 Direct dependencies

| Module | Version | Licence | Copyright / upstream notice |
|---|---|---|---|
| `github.com/hashicorp/hcl/v2` | v2.26.0 | MPL-2.0 | Copyright IBM Corp. 2014, 2026; Mozilla Public License 2.0 |
| `github.com/jackc/pgx/v5` | v5.14.1 | MIT | Copyright 2013–2021 Jack Christensen |
| `github.com/spf13/cobra` | v1.10.2 | Apache-2.0 | Apache License 2.0 |
| `github.com/zclconf/go-cty` | v1.20.1 | MIT | Copyright 2017–2026 Martin Atkins and contributors |

## 🔗 Indirect dependencies

| Module | Version | Licence |
|---|---|---|
| `github.com/agext/levenshtein` | v1.2.1 | Apache-2.0 |
| `github.com/apparentlymart/go-textseg/v15` | v15.0.0 | MIT |
| `github.com/apparentlymart/go-textseg/v17` | v17.0.1 | MIT |
| `github.com/cpuguy83/go-md2man/v2` | v2.0.6 | MIT |
| `github.com/google/go-cmp` | v0.6.0 | BSD-3-Clause |
| `github.com/inconshreveable/mousetrap` | v1.1.0 | Apache-2.0 |
| `github.com/jackc/pgpassfile` | v1.0.0 | MIT |
| `github.com/jackc/pgservicefile` | v0.0.0-20240606120523-5a60cdf6a761 | MIT |
| `github.com/mitchellh/go-wordwrap` | v1.0.1 | MIT |
| `github.com/russross/blackfriday/v2` | v2.1.0 | BSD-2-Clause |
| `github.com/spf13/pflag` | v1.0.9 | BSD-3-Clause |
| `go.yaml.in/yaml/v3` | v3.0.4 | MIT OR Apache-2.0 |
| `golang.org/x/mod` | v0.38.0 | BSD-3-Clause |
| `golang.org/x/sync` | v0.22.0 | BSD-3-Clause |
| `golang.org/x/text` | v0.41.0 | BSD-3-Clause |
| `golang.org/x/tools` | v0.48.0 | BSD-3-Clause |

## 🔄 Maintenance

Refresh this file whenever `go.mod` dependencies or versions change. The
licence identifiers above were verified against each module's `LICENSE` file
using the module cache at the recorded versions.
