#!/usr/bin/env bash
# Secret remains inherited env; mcp-remote expands its literal header placeholder.
set -euo pipefail
if [[ $# != 1 || "$1" != https://?* ]]; then
    printf 'MCP launcher requires one HTTPS endpoint\n' >&2
    exit 2
fi
if [[ ! "${KANBAN_AI_TOKEN:-}" =~ ^[A-Za-z0-9._~+/-]+=*$ ]]; then
    printf 'KANBAN_AI_TOKEN must contain a nonempty Bearer token\n' >&2
    exit 2
fi
# shellcheck disable=SC2016 # Expansion belongs to mcp-remote, not the shell.
exec npx --yes mcp-remote@0.17.4 "$1" --header 'Authorization: Bearer ${KANBAN_AI_TOKEN}'
