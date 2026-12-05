#!/usr/bin/env bash
# Container-local checks; lifecycle and isolation belong to leedevkit.
set -euo pipefail
fail() { printf 'GATE FAIL: %s\n' "$1" >&2; exit 1; }
base_ref="${LINT_BASE_REF:-origin/main}"
fix=false
while (($#)); do
    case "$1" in
        --fix) fix=true; shift ;;
        --base-ref)
            [[ $# -ge 2 && -n "$2" && "$2" != -* ]] || fail '--base-ref requires a value'
            base_ref="$2"; shift 2 ;;
        *) fail "unsupported lint argument: $1" ;;
    esac
done
[[ -f go.mod ]] || fail 'run lint from the Go module directory'
base_commit="$(git rev-parse --verify "${base_ref}^{commit}")" || fail "lint base ref not found: $base_ref"
if "$fix"; then
    find . -name '*.go' -type f -exec gofmt -w {} +
fi
unformatted="$(find . -name '*.go' -type f -exec gofmt -l {} +)" || fail 'gofmt'
[[ -z "$unformatted" ]] || { printf '%s\n' "$unformatted"; fail 'gofmt listed unformatted files'; }
printf '%s\n' '== go vet =='
go vet ./... || fail 'go vet'
printf '%s\n' '== staticcheck =='
staticcheck ./... || fail 'staticcheck'
printf '%s\n' '== golangci-lint (complexity report) =='
golangci-lint run ./... --issues-exit-code=0 || fail 'golangci-lint report'
printf '%s\n' '== golangci-lint (new findings) =='
untracked="$(git ls-files --others --exclude-standard -- '*.go')" || fail 'git untracked source scan'
if [[ -n "$untracked" ]]; then
    # ponytail: untracked files have no baseline diff; check all findings until staged.
    golangci-lint run ./... || fail 'golangci-lint untracked source'
elif git diff --quiet "$base_commit" -- '*.go'; then
    printf 'No Go source changes relative to %s; new-finding scan skipped.\n' "$base_commit"
else
    status=$?
    [[ "$status" == 1 ]] || fail 'git diff baseline'
    golangci-lint run ./... --new-from-rev="$base_commit" || fail 'golangci-lint new findings'
fi
printf '%s\n' '== govulncheck =='
govulncheck ./... || fail 'govulncheck'
printf '%s\n' '== go mod verify =='
go mod verify || fail 'go mod verify'
if [[ -f sqlc.yaml || -f sqlc.json ]]; then
    printf '%s\n' '== sqlc diff =='
    sqlc diff || fail 'sqlc diff'
fi
