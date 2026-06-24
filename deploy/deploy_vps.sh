#!/usr/bin/env sh
set -e

# Simple deploy helper for VPS using Docker Compose
# Usage: copy this repo to the VPS, edit .env, then run this script

COMPOSE_FILE=docker-compose.prod.yml

echo "Building and starting services using ${COMPOSE_FILE}"
docker compose -f "${COMPOSE_FILE}" pull || true
docker compose -f "${COMPOSE_FILE}" build --pull --no-cache
docker compose -f "${COMPOSE_FILE}" up -d

echo "Services started"
docker compose -f "${COMPOSE_FILE}" ps
