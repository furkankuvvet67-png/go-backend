#!/bin/sh
set -e

echo "Running database migrations..."
./migrate -path ./cmd/migrate/migrations -database "$DATABASE_URL" up || true

echo "Starting Go server..."
/app/server
