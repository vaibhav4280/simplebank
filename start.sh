#!/bin/sh

set -e

echo "run db migration"
DB_SOURCE="${DB_SOURCE:-$(grep '^DB_SOURCE=' /app/app.env | cut -d= -f2-)}"
/app/migrate -path /app/migration -database "$DB_SOURCE" -verbose up

echo "start the app"
exec "$@"