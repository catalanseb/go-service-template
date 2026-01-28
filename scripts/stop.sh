#!/usr/bin/env sh
set -e

MODE=${1:-prod}

if [ "$MODE" = "dev" ]; then
  docker compose -f docker-compose.dev.yml down
  exit 0
fi

docker compose down
