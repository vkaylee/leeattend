#!/usr/bin/env bash
# Offline contract: never connects to MCP or reads a real credential.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
fixture="$(mktemp -d)"
trap 'rm -rf "$fixture"' EXIT
mkdir "$fixture/bin"
export CALLS="$fixture/calls"
# shellcheck disable=SC2016
printf '%s\n' '#!/usr/bin/env bash' 'set -eu' \
    '[[ "${KANBAN_AI_TOKEN:-}" == fixture-token_123 ]] || exit 9' \
    'printf "%s\n" "$@" > "$CALLS"' > "$fixture/bin/npx"
chmod +x "$fixture/bin/npx"
export PATH="$fixture/bin:$PATH"
reject() {
    rm -f "$CALLS"
    local status=0
    bash "$ROOT/scripts/_kanban-mcp.sh" "$@" > "$fixture/output" 2>&1 || status=$?
    [[ "$status" == 2 && ! -e "$CALLS" ]]
    ! grep -Fq 'fixture-token_123' "$fixture/output"
}
unset KANBAN_AI_TOKEN
reject https://example.invalid/mcp
# shellcheck disable=SC2016 # Unresolved placeholders must fail validation.
for token in '' 'fixture-token_123 with-space' $'fixture-token_123\r\n' 'bad=padding=x' '${UNRESOLVED_TOKEN}'; do
    export KANBAN_AI_TOKEN="$token"
    reject https://example.invalid/mcp
done
export KANBAN_AI_TOKEN=fixture-token_123
reject
reject https://example.invalid/mcp extra
reject http://example.invalid/mcp
reject https://
bash "$ROOT/scripts/_kanban-mcp.sh" https://example.invalid/mcp > "$fixture/output" 2>&1
# Header stays literal in argv; mcp-remote expands inherited env internally.
# shellcheck disable=SC2016
printf '%s\n' --yes mcp-remote@0.17.4 https://example.invalid/mcp --header \
    'Authorization: Bearer ${KANBAN_AI_TOKEN}' > "$fixture/expected"
cmp "$CALLS" "$fixture/expected"
if grep -Fq fixture-token_123 "$CALLS" "$fixture/output"; then
    printf 'Fixture token leaked into argv/output\n' >&2
    exit 1
fi
printf '%s\n' 'PASS: MCP launcher rejects invalid input before npx; pinned argv excludes token; child inherits fixture token'
