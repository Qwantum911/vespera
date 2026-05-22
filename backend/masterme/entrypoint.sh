#!/bin/sh
set -e

echo "Running database migrations..."
./goose -dir ./migrations postgres "$DB_DSN" up

echo "Starting server on :${PORT:-8080}..."
exec ./server
