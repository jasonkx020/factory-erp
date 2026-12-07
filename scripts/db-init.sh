#!/usr/bin/env bash
# Create the factory-erp role and database. See scripts/db-init.ps1.
set -euo pipefail

SCOPE=""
CONFIG_FILE="${POSTGRES_CONFIG_FILE:-}"
WITH_SCHEMA=0

while [[ $# -gt 0 ]]; do
    case "$1" in
        tenant|platform|all) SCOPE="$1"; shift ;;
        --config) CONFIG_FILE="${2:-}"; shift 2 ;;
        --schema) WITH_SCHEMA=1; shift ;;
        *) echo "unknown argument: $1" >&2; exit 1 ;;
    esac
done

if [[ -z "$CONFIG_FILE" || ! -f "$CONFIG_FILE" ]]; then
    echo "config file not found: ${CONFIG_FILE:-<empty>}" >&2
    exit 1
fi

# shellcheck disable=SC1090
set -a
source "$CONFIG_FILE"
set +a

: "${POSTGRES_PSQL:?}"
: "${POSTGRES_HOST:?}"
: "${POSTGRES_HOST_PORT:?}"
: "${POSTGRES_SUPERUSER:?}"
: "${POSTGRES_USER:?}"
: "${POSTGRES_PASSWORD:?}"

APP_DB="${POSTGRES_DB:-${POSTGRES_DB_EDGE:-erp_factory}}"
export PGPASSWORD="${POSTGRES_SUPERUSER_PASSWORD:-}"
PSQL=( "$POSTGRES_PSQL" -h "$POSTGRES_HOST" -p "$POSTGRES_HOST_PORT" -U "$POSTGRES_SUPERUSER" -d postgres -v ON_ERROR_STOP=1 -X -q )

echo "db-init scope=${SCOPE:-all} user=$POSTGRES_USER database=$APP_DB"

"$PSQL[@]" <<SQL
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '${POSTGRES_USER}') THEN
    CREATE ROLE ${POSTGRES_USER} WITH LOGIN PASSWORD '${POSTGRES_PASSWORD}' NOSUPERUSER NOCREATEDB NOCREATEROLE;
  ELSE
    ALTER ROLE ${POSTGRES_USER} WITH LOGIN PASSWORD '${POSTGRES_PASSWORD}';
  END IF;
END
\$\$;
SQL

if [[ "$("${PSQL[@]}" -tAc "SELECT 1 FROM pg_database WHERE datname = '${APP_DB}'" | tr -d '[:space:]')" != "1" ]]; then
    echo "creating database $APP_DB"
    "${PSQL[@]}" -c "CREATE DATABASE ${APP_DB} OWNER ${POSTGRES_USER} ENCODING 'UTF8' TEMPLATE template0;"
else
    echo "database $APP_DB already exists"
fi
"${PSQL[@]}" -c "GRANT ALL ON DATABASE ${APP_DB} TO ${POSTGRES_USER};"

export PGPASSWORD="$POSTGRES_PASSWORD"
PSQL=( "$POSTGRES_PSQL" -h "$POSTGRES_HOST" -p "$POSTGRES_HOST_PORT" -U "$POSTGRES_USER" -d "$APP_DB" -v ON_ERROR_STOP=1 -X -q )
"${PSQL[@]}" -c "GRANT ALL ON SCHEMA public TO ${POSTGRES_USER}; ALTER SCHEMA public OWNER TO ${POSTGRES_USER};"

if [[ "$WITH_SCHEMA" -ne 1 ]]; then
    echo "role and database ready. Re-run with --schema to apply ERP and MES structures."
    exit 0
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export ERP_DATABASE_DSN="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_HOST_PORT}/${APP_DB}?sslmode=disable"
if [[ "$("${PSQL[@]}" -tAc "SELECT to_regclass('public.erp_schema_migration') IS NOT NULL" | tr -d '[:space:]')" == "t" ]]; then
    echo "ERP baseline already applied; running upgrades"
else
    echo "applying ERP baseline"
    bash "$ROOT/scripts/db-migrate.sh" baseline
fi
bash "$ROOT/scripts/db-migrate.sh" upgrade --all

if [[ "$("${PSQL[@]}" -tAc "SELECT to_regclass('mes.pd_process') IS NOT NULL" | tr -d '[:space:]')" == "t" ]]; then
    echo "schema mes already present"
    exit 0
fi

echo "creating schema mes and copying execution tables"
MES_DSN="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_HOST_PORT}/erp_mes?sslmode=disable"
bash "$ROOT/scripts/db-migrate.sh" split-mes --dsn "$MES_DSN" --source-dsn "$ERP_DATABASE_DSN" --schema "$ROOT/migrations/mes/schema.sql"
echo "MES schema ready on $APP_DB (search_path=mes,public)"
