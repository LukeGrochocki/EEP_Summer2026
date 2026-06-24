#!/usr/bin/env sh
set -e

# Wait for Postgres to become available.
host=${DATABASE_HOST:-postgres}
port=${DATABASE_PORT:-5432}

retry=0
until pg_isready -h "$host" -p "$port" -U "$POSTGRES_USER" >/dev/null 2>&1; do
  retry=$((retry + 1))
  if [ "$retry" -gt 20 ]; then
    echo "Postgres did not become ready in time"
    exit 1
  fi
  echo "Waiting for Postgres... ($retry)"
  sleep 2
done

echo "Postgres ready, starting server"

/app/eep-server
