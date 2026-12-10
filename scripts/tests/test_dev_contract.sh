#!/usr/bin/env bash
# Read-only Compose integration contract; never start or stop services.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
if command -v podman-compose >/dev/null 2>&1; then
    COMPOSE=(podman-compose)
elif command -v docker-compose >/dev/null 2>&1; then
    COMPOSE=(docker-compose)
else
    COMPOSE=(docker compose)
fi
command -v jq >/dev/null
# A clean render must not depend on production inputs or an operator's .env.
render() {
    env -i PATH="$PATH" HOME="$HOME" COMPOSE_PROJECT_NAME=leeattend-dev \
        "${COMPOSE[@]}" --env-file /dev/null -f docker-compose.yml config --format json
}
render | jq -e --arg root "$ROOT" '
    .services as $s |
    ($s | keys | sort) == (["db", "pgbouncer", "minio", "cloudbeaver", "db-migrate", "apiserver", "webdashboard", "caddy"] | sort) and
    $s.apiserver.environment.APP_ENV == "development" and
    $s.webdashboard.environment.__VITE_ADDITIONAL_SERVER_ALLOWED_HOSTS == "leeattend-dev.vlee.dev" and
    ($s.apiserver.volumes | any(.source == $root and .target == "/app")) and
    ($s["db-migrate"].volumes | any(.source == $root and .target == "/workspace")) and
    $s.webdashboard.build.context == ($root + "/webdashboard") and
    ($s.webdashboard.volumes | any(.source == ($root + "/webdashboard") and .target == "/app")) and
    ($s.webdashboard.volumes | any(.source == ($root + "/logs") and .target == "/var/log/app")) and
    ($s.caddy.volumes | any(.source == ($root + "/Caddyfile-dev") and .target == "/etc/caddy/Caddyfile")) and
    ($s.cloudbeaver.volumes | any(.source == ($root + "/.compose/cloudbeaver-entrypoint.sh"))) and
    ($s.cloudbeaver.volumes | any(.source == ($root + "/.compose/cloudbeaver-initial-data-sources.conf"))) and
    ($s.pgbouncer.volumes // [] | length) == 0 and
    ([ $s[].volumes[]? | select(.target | test("/run/(postgres|pgbouncer|leeattend)")) ] | length) == 0 and
    (.networks.backend.internal // false) == false and (.networks.frontend.internal // false) == false and
    .networks.backend.name == "leeattend-dev_dev_backend" and
    .networks.frontend.name == "leeattend-dev_dev_frontend" and
    .networks.cloudflare_tunnel.name == "cloudflare_tunnel" and
    .networks.cloudflare_tunnel.external == true and
    ($s.caddy.networks | keys | sort) == ["cloudflare_tunnel", "frontend"] and
    ($s.caddy.networks.cloudflare_tunnel.aliases | index("leeattend") != null) and
    ($s.caddy.ports // [] | length) == 0 and
    ([ $s | to_entries[] | select(.key != "caddy") | .value.networks | has("cloudflare_tunnel") ] | any | not) and
    .volumes.postgres_dev_data_v18.name == "leeattend-dev_postgres_dev_data_v18" and
    .volumes.minio_dev_data.name == "leeattend-dev_minio_dev_data" and
    .volumes.cloudbeaver_dev_data.name == "leeattend-dev_cloudbeaver_dev_data" and
    .volumes["go-module-cache"].name == "leeattend-dev_go-module-cache" and
    .volumes["webdashboard-node-modules"].name == "leeattend-dev_webdashboard-node-modules"
' >/dev/null
# An operator-selected hostname must reach the Vite container, not require a code edit.
env -i PATH="$PATH" HOME="$HOME" __VITE_ADDITIONAL_SERVER_ALLOWED_HOSTS=dashboard.example.invalid \
    "${COMPOSE[@]}" --env-file /dev/null -f docker-compose.yml config --format json |
    jq -e '.services.webdashboard.environment.__VITE_ADDITIONAL_SERVER_ALLOWED_HOSTS == "dashboard.example.invalid"' >/dev/null
# LeeDevKit 0.22.0 selects root alone only when its conventional override is absent.
[[ ! -e .compose/docker-compose.dev.yml ]]
# Production remains fail-closed without its operator-supplied configuration.
if env -i PATH="$PATH" HOME="$HOME" "${COMPOSE[@]}" --env-file /dev/null \
    -f docker-compose.production.yml config --quiet >/dev/null 2>&1; then
    printf '%s\n' 'FAIL: production accepted missing required configuration' >&2
    exit 1
fi
"${COMPOSE[@]}" --env-file .env.standalone.example -f docker-compose.production.yml config --format json |
    jq -e '.services.db.command | index("ssl=on") != null' >/dev/null
printf '%s\n' 'PASS: dev config without production inputs, repository paths, volume/network names and fail-closed production'
