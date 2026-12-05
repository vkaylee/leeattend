#!/usr/bin/env bash
# Offline only: providers record argv, never operate containers.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
fixture="$(mktemp -d)"
trap 'rm -rf "$fixture"' EXIT
mkdir "$fixture/bin"
export CALLS="$fixture/calls" DEV_COMPOSE_PROJECT=fixture-dev
export COMPOSE_PROJECT_NAME=wrong COMPOSE_PROFILES=manual
cat > "$fixture/bin/podman-compose" <<'PROVIDER'
#!/usr/bin/env bash
set -eu
[[ "$COMPOSE_PROJECT_NAME" == fixture-dev && ! -v COMPOSE_PROFILES ]]
printf '%s\n' "$PWD" "$0" "$@" >> "$CALLS"
if [[ "$*" == *'config --services' ]]; then
    printf 'apiserver\nwebdashboard\ndb-migrate\n'
fi
exit "${PROVIDER_EXIT:-0}"
PROVIDER
chmod +x "$fixture/bin/podman-compose"
cp "$fixture/bin/podman-compose" "$fixture/bin/docker-compose"
# Exclude host providers even during fallback checks.
for tool in bash dirname readlink grep rm cp mv chmod cmp; do
    ln -s "$(command -v "$tool")" "$fixture/bin/$tool"
done
export PATH="$fixture/bin"
run() { bash "$ROOT/scripts/dev-compose.sh" "$@" > "$fixture/output" 2>&1; }
reject() {
    rm -f "$CALLS"
    local status=0
    run "$@" || status=$?
    [[ "$status" == 2 && ! -e "$CALLS" ]]
}
reject
reject down
reject clean
reject exec apiserver sh
reject migrate
reject config --environment
reject up --build
reject logs
reject logs --follow
reject restart db-migrate
reject restart --help
for project in '' production fixture-test -dev '../unsafe-dev'; do
    DEV_COMPOSE_PROJECT="$project" reject config
done
cd /tmp
run config
[[ ! -s "$fixture/output" ]]
printf '%s\n' "$ROOT" "$fixture/bin/podman-compose" --env-file /dev/null \
    -p fixture-dev -f "$ROOT/.compose/docker-compose.dev.yml" config --quiet > "$fixture/expected"
cmp "$CALLS" "$fixture/expected"
expected_call() {
    printf '%s\n' "$ROOT" "$fixture/bin/podman-compose" --env-file /dev/null \
        -p fixture-dev -f "$ROOT/.compose/docker-compose.dev.yml" "$@"
}
for operation in ps up; do
    rm -f "$CALLS"
    run "$operation"
    if [[ "$operation" == up ]]; then expected_call up -d; else expected_call ps; fi > "$fixture/expected"
    cmp "$CALLS" "$fixture/expected"
done
for operation in logs restart; do
    rm -f "$CALLS"
    run "$operation" apiserver
    { expected_call config --services; expected_call "$operation" apiserver; } > "$fixture/expected"
    cmp "$CALLS" "$fixture/expected"
    rm -f "$CALLS"
    status=0
    run "$operation" missing || status=$?
    [[ "$status" == 2 ]]
    if grep -Fxq "$operation" "$CALLS"; then
        printf 'Undeclared service reached operation\n' >&2
        exit 1
    fi
done
export PROVIDER_EXIT=17
status=0
run config || status=$?
[[ "$status" == 17 ]]
status=0
run restart apiserver || status=$?
[[ "$status" == 17 ]]
unset PROVIDER_EXIT
# Higher-priority provider wins; fallback is selected only when absent.
cp "$fixture/bin/podman-compose" "$fixture/bin/docker-compose"
rm "$fixture/bin/podman-compose"
rm -f "$CALLS"
run config
grep -Fxq "$fixture/bin/docker-compose" "$CALLS"
mv "$fixture/bin/docker-compose" "$fixture/provider"
# shellcheck disable=SC2016 # Fixture expands its own arguments when executed.
printf '%s\n' '#!/usr/bin/env bash' '[[ "$1" == compose ]] || exit 8' 'shift' \
    'exec "$PROVIDER_IMPL" "$@"' > "$fixture/bin/docker"
chmod +x "$fixture/bin/docker"
export PROVIDER_IMPL="$fixture/provider"
rm -f "$CALLS"
run config
grep -Fxq "$fixture/provider" "$CALLS"
export PROVIDER_EXIT=17
status=0
run config || status=$?
[[ "$status" == 17 ]]
printf '%s\n' 'PASS: standalone dev argv, project/env guards, service validation and provider failure propagation (fake providers only)'
