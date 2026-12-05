#!/usr/bin/env bash
# Small fixture check: lint failures must survive the container-local boundary.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
fixture="$(mktemp -d)"
trap 'rm -rf "$fixture"' EXIT
mkdir -p "$fixture/bin" "$fixture/repo/apiserver"
for tool in git gofmt go staticcheck golangci-lint govulncheck sqlc; do
    # Expand variables when fixture tool runs, not while generating it.
    # shellcheck disable=SC2016
    printf '#!/usr/bin/env bash\nexec bash "$FAKE_TOOL" "${0##*/}" "$@"\n' > "$fixture/bin/$tool"
    chmod +x "$fixture/bin/$tool"
done
printf '%s\n' 'package fixture' > "$fixture/repo/apiserver/check.go"
printf '%s\n' 'module fixture' > "$fixture/repo/apiserver/go.mod"
# Fixture script variables intentionally expand only when invoked.
# shellcheck disable=SC2016
printf '%s\n' \
    'set -eu' \
    'printf "%s\n" "$*" >> "$CALLS"' \
    'if [[ "$1 $2" == "git rev-parse" ]]; then' \
    '  [[ "${BAD_REF:-0}" != 1 ]] || exit 128' \
    '  printf "%s\n" fixture-commit' \
    'elif [[ "$1 $2" == "git diff" ]]; then exit 0' \
    'elif [[ "$1 $2" == "git ls-files" && "${UNTRACKED_GO:-0}" == 1 ]]; then printf "%s\n" new.go' \
    'elif [[ "$1" == "gofmt" && "${BAD_FORMAT:-0}" == 1 ]]; then printf "%s\n" check.go' \
    'elif [[ "$1" == "${FAIL_TOOL:-}" ]]; then exit 42' \
    'fi' > "$fixture/tool.sh"
export FAKE_TOOL="$fixture/tool.sh" CALLS="$fixture/calls"
export PATH="$fixture/bin:$PATH"
cd "$fixture/repo/apiserver"
run_lint() { bash "$ROOT/scripts/_go-lint.sh" "$@" > "$fixture/output" 2>&1; }
expect_failure() {
    local expected="$1"
    shift
    if run_lint "$@"; then printf 'FALSE GREEN: %s\n' "$expected" >&2; exit 1; fi
    grep -Fq "$expected" "$fixture/output"
}
run_lint
for tool in go staticcheck golangci-lint govulncheck; do
    grep -q "^$tool " "$CALLS"
done
export BAD_REF=1
expect_failure 'GATE FAIL: lint base ref not found'
unset BAD_REF
export BAD_FORMAT=1
expect_failure 'GATE FAIL: gofmt listed unformatted files'
unset BAD_FORMAT
for tool in go staticcheck golangci-lint govulncheck; do
    export FAIL_TOOL="$tool"
    case "$tool" in
        go) expect_failure 'GATE FAIL: go vet' ;;
        golangci-lint) expect_failure 'GATE FAIL: golangci-lint report' ;;
        *) expect_failure "GATE FAIL: $tool" ;;
    esac
done
unset FAIL_TOOL
export UNTRACKED_GO=1
run_lint
grep -q '^golangci-lint run ./...$' "$CALLS"
unset UNTRACKED_GO
run_lint --base-ref reviewed-base
grep -q 'git rev-parse --verify reviewed-base^{commit}' "$CALLS"
if grep -q 'gofmt -w' "$CALLS"; then printf 'Unexpected source mutation\n' >&2; exit 1; fi
# shellcheck disable=SC2016
printf '#!/usr/bin/env bash\nprintf "%%s\\n" "$*" >> "$CALLS"\n' > "$fixture/bin/leedevkit"
chmod +x "$fixture/bin/leedevkit"
bash "$ROOT/scripts/_go-gates.sh" --integration
grep -q '^test api --e2e-only$' "$CALLS"
bash "$ROOT/scripts/_go-gates.sh" --lint-only --base-ref reviewed-base
grep -q '^test api --lint-only --base-ref reviewed-base$' "$CALLS"
for option in --test-pattern --format-file --package; do
    before="$(wc -l < "$CALLS")"
    if bash "$ROOT/scripts/_go-gates.sh" "$option" unsupported > "$fixture/output" 2>&1; then
        printf 'Unsupported flag accepted: %s\n' "$option" >&2; exit 1
    fi
    [[ "$(wc -l < "$CALLS")" == "$before" ]]
done
printf '%s\n' 'Go gate contract checks passed (fixture tools; real gates require container verification).'
