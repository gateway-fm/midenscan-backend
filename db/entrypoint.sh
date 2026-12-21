#!/usr/bin/env sh
set -e

if [ -z "$POSTGRES_URL" ]; then
  echo "ERROR: POSTGRES_URL environment variable is not set"
  exit 1
fi

migrate -path /migrations -database "$POSTGRES_URL" up