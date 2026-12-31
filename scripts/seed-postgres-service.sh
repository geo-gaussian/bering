#!/bin/sh

# Seed a PostgreSQL service container for platform inspection smoke tests.
#
# Usage: scripts/seed-postgres-service.sh CONTAINER [SQL_FILE]

set -eu

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ] || [ -z "$1" ]; then
	printf 'usage: %s CONTAINER [SQL_FILE]\n' "$0" >&2
	exit 2
fi

sql_file=${2:-engines/postgres/testdata/integration/core.sql}
docker exec -i "$1" psql -U postgres -d bering -v ON_ERROR_STOP=1 <"$sql_file"
