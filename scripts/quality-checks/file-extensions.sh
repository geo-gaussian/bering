#!/bin/sh

set -eu

# Project-authored YAML uses the .yaml extension. Managed Spec Kit assets,
# tool-required filenames such as Jekyll's docs/_config.yml, GitHub discussion
# forms under .github/DISCUSSION_TEMPLATE/, .github/dependabot.yml, and archived
# evidence keep the filenames their upstream tools or commit expect.
violations=$(git ls-files --cached --others --exclude-standard '*.yml' |
  grep -v -E -e '^\.specify/workflows/[^/]+/workflow\.yml$' -e '^docs/_config\.yml$' \
    -e '^\.github/DISCUSSION_TEMPLATE/[^/]+\.yml$' -e '^\.github/dependabot\.yml$' || true)

if [ -n "$violations" ]; then
  printf 'Project-authored YAML must use the .yaml extension:\n%s\n' "$violations" >&2
  exit 1
fi
