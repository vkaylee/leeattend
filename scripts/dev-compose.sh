#!/usr/bin/env bash
# ponytail: standalone dev only; remove when DevKit supports this file contract.
set -euo pipefail
fail() { printf '%s\n' "$1" >&2; exit 2; }
[[ "${DEV_COMPOSE_PROJECT:-}" =~ ^[a-z0-9][a-z0-9_-]*-dev$ ]] || fail 'Set DEV_COMPOSE_PROJECT to the confirmed existing dev project (ending -dev)'
case "${1:-}" in
    config|ps|up) [[ $# == 1 ]] || fail 'Command accepts no extra arguments' ;;
    logs|restart)
        [[ $# == 2 && "$2" =~ ^[a-zA-Z0-9][a-zA-Z0-9_.-]*$ ]] || fail 'Command requires one service name, without flags'
        [[ "$1:$2" != restart:db-migrate ]] || fail 'Direct migration restart is not supported' ;;
    *) fail 'Usage: bash scripts/dev-compose.sh config|ps|up|logs SERVICE|restart SERVICE' ;;
esac
ROOT="$(cd "$(dirname "$(readlink -f "$0")")/.." && pwd)"
cd "$ROOT"
if command -v podman-compose >/dev/null 2>&1; then
    COMPOSE=(podman-compose)
elif command -v docker-compose >/dev/null 2>&1; then
    COMPOSE=(docker-compose)
elif command -v docker >/dev/null 2>&1; then
    COMPOSE=(docker compose)
else
    fail 'No supported Compose provider found'
fi
export COMPOSE_PROJECT_NAME="$DEV_COMPOSE_PROJECT"
unset COMPOSE_PROFILES
COMPOSE+=(--env-file /dev/null -p "$DEV_COMPOSE_PROJECT" -f "$ROOT/.compose/docker-compose.dev.yml")
if [[ "$1" == logs || "$1" == restart ]]; then
    services="$("${COMPOSE[@]}" config --services)"
    grep -Fxq -- "$2" <<< "$services" || fail 'Service is not declared in standalone dev Compose'
fi
case "$1" in
    config) exec "${COMPOSE[@]}" config --quiet ;;
    up)
        printf '%s\n' 'Starting dev services can run migrations/seeds and change dev data; operator authorization required.' >&2
        exec "${COMPOSE[@]}" up -d ;;
    *) exec "${COMPOSE[@]}" "$@" ;;
esac
