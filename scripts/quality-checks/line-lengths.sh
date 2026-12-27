#!/bin/sh

# Enforce the .editorconfig line-length limit for project-authored files.
#
# Usage: scripts/quality-checks/line-lengths.sh
#
# Markdown and JSON have max_line_length disabled in .editorconfig. Managed
# Spec Kit assets, generated dependency files and vendored or build output are
# excluded.

set -eu

root=$(git rev-parse --show-toplevel 2>/dev/null) || {
	printf 'line-lengths: not inside a Git repository\n' >&2
	exit 2
}
cd "$root"

tmp=$(mktemp -d "${TMPDIR:-/tmp}/bering-line-lengths.XXXXXX")
trap 'rm -rf "$tmp"' EXIT INT TERM

git ls-files --cached --others --exclude-standard |
	grep -v -E '^(\.specify/|node_modules/|bin/|coverage\.out$)' |
	grep -v -E '\.(md|json)$|(^|/)go\.sum$|(^|/)pnpm-lock\.yaml$' |
	sort >"$tmp/files"

awk -v limit=120 -f scripts/quality-checks/awk/line-lengths.awk <"$tmp/files"
