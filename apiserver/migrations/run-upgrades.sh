#!/bin/sh
# Additive upgrades for databases already carrying the five fresh-install phases.
set -eu
MIGRATIONS_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
run_psql() {
  if [ -n "${DB_PRIMARY_URL:-}" ]; then
    psql --dbname="$DB_PRIMARY_URL" -v ON_ERROR_STOP=1 "$@"
  else
    psql -v ON_ERROR_STOP=1 "$@"
  fi
}
for upgrade in 20261205_postgres_security 20261205_postgres_jobs; do
  applied=$(run_psql --tuples-only --no-align --command="SELECT EXISTS (SELECT 1 FROM public.schema_migrations WHERE version = '$upgrade');")
  if [ "$applied" != t ]; then
    run_psql -f "$MIGRATIONS_DIR/upgrades/$upgrade.sql"
  fi
done
