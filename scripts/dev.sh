#!/usr/bin/env bash
# Starts the Go API and the AI service locally with the settings from ./.env.
# Usage: scripts/dev.sh [api|ai|all]   (logs in var/log/)
set -euo pipefail
cd "$(dirname "$0")/.."
set -a
# shellcheck disable=SC1091
source ./.env
set +a
mkdir -p var/log var/bin

start_api() {
  (cd api && go build -o ../var/bin/kp-api ./cmd/api)
  nohup ./var/bin/kp-api >var/log/api.log 2>&1 &
  echo "api  pid $! on $HTTP_ADDR"
}

start_ai() {
  (cd ai && nohup uv run uvicorn app.main:app --host 127.0.0.1 --port 8090 >../var/log/ai.log 2>&1 &
    echo "ai   pid $! on 127.0.0.1:8090")
}

case "${1:-all}" in
  api) start_api ;;
  ai) start_ai ;;
  all) start_api; start_ai ;;
  *) echo "usage: $0 [api|ai|all]" >&2; exit 2 ;;
esac
