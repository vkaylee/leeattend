#!/usr/bin/env bash
# Compatibility entry point; DevKit owns disposable test lifecycle and gates.
set -euo pipefail
ROOT="$(cd "$(dirname "$(readlink -f "$0")")/.." && pwd)"
cd "$ROOT"
args=()
mode=all
while (($#)); do
    case "$1" in
        --lint-only|--unit-only)
            [[ "$mode" == all ]] || { printf 'Conflicting test modes\n' >&2; exit 2; }
            mode="$1"; args+=("$1"); shift ;;
        --integration)
            [[ "$mode" == all ]] || { printf 'Conflicting test modes\n' >&2; exit 2; }
            mode=integration; args+=(--e2e-only); shift ;;
        --base-ref)
            [[ $# -ge 2 && -n "$2" && "$2" != -* ]] || { printf '%s\n' '--base-ref requires a value' >&2; exit 2; }
            args+=("$1" "$2"); shift 2 ;;
        --fix) args+=(--fix); shift ;;
        --package)
            [[ $# -ge 2 && "$2" == './...' ]] || { printf '%s\n' 'Scoped packages are unsupported; run leedevkit exec apiserver -- go test <package> for focused iteration.' >&2; exit 2; }
            shift 2 ;;
        --format-file|--test-pattern)
            printf '%s\n' "$1 is unsupported by the shared custom gates; no command was run." >&2; exit 2 ;;
        *) printf 'Unknown argument: %s\n' "$1" >&2; exit 2 ;;
    esac
done
exec leedevkit test api "${args[@]}"
