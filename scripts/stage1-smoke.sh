#!/bin/sh

# Run Stage 1 CLI formatting and inspection smoke checks.
#
# Usage: scripts/stage1-smoke.sh BINARY [DATABASE_URL]

set -eu

if [ "$#" -lt 1 ] || [ -z "$1" ]; then
	printf 'usage: %s BINARY [DATABASE_URL]\n' "$0" >&2
	exit 2
fi

binary=$1
database_url=${2:-}

"$binary" version

tmp=$(mktemp -d "${TMPDIR:-/tmp}/bering-stage1-smoke.XXXXXX")
trap 'rm -rf "$tmp"' EXIT INT TERM

tr -d '\r' <command/testdata/format/canonical.hcl >"$tmp/canonical.hcl"
tr -d '\r' <pkg/hcl/testdata/line-endings/valid.expected.hcl >"$tmp/expected.hcl"
"$binary" schema format --check "$tmp/canonical.hcl"
"$binary" schema format --check "$tmp/expected.hcl"

cp command/testdata/format/unformatted.hcl "$tmp/schema.hcl"
"$binary" schema format "$tmp/schema.hcl"
cmp "$tmp/schema.hcl" "$tmp/canonical.hcl"

if [ -n "$database_url" ]; then
	"$binary" schema inspect --url "$database_url" --output "$tmp/inspected.hcl"
	tr -d '\r' <engines/postgres/testdata/integration/core.golden.hcl >"$tmp/golden.hcl"
	cmp "$tmp/inspected.hcl" "$tmp/golden.hcl"
else
	"$binary" schema inspect --help >/dev/null
	if "$binary" schema inspect --url "mysql://user:secret@localhost/db" >/dev/null 2>&1; then
		printf 'schema inspect accepted an unsupported URL scheme\n' >&2
		exit 1
	fi
fi
