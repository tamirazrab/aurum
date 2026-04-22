#!/bin/sh
set -e
# Run this service's SQL migrations when PG_URL and MIGRATE_TABLE are set (Docker / k8s).
if [ -n "${PG_URL}" ] && [ -n "${MIGRATE_TABLE}" ] && [ -d /migrations ]; then
	migrate -path /migrations -database "${PG_URL}&x-migrations-table=${MIGRATE_TABLE}" up
fi
exec "$@"
