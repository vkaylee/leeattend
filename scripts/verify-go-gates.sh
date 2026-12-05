#!/usr/bin/env bash
# Real-tool seeded checks in disposable fixtures, never in the source checkout.
set -euo pipefail
if [[ "${1:-}" != --container ]]; then
    [[ $# == 0 ]] || { printf 'Unexpected verification arguments\n' >&2; exit 2; }
    exec leedevkit exec apiserver -- bash /workspace/scripts/verify-go-gates.sh --container
fi
[[ $# == 1 ]] || { printf 'Unexpected verification arguments\n' >&2; exit 2; }
for tool in go gofmt staticcheck; do
    command -v "$tool" >/dev/null || { printf 'Required tool missing: %s\n' "$tool" >&2; exit 2; }
done
fixture="$(mktemp -d)"
trap 'rm -rf "$fixture"' EXIT
cd "$fixture"
printf 'module gatefixture\n\ngo 1.26\n' > go.mod
printf 'package gatefixture\n\nfunc Value() int { return 1 }\n' > value.go
printf 'package gatefixture\n\nimport "testing"\n\nfunc TestValue(t *testing.T) {\n\tif Value() != 1 {\n\t\tt.Fatal("unexpected value")\n\t}\n}\n' > value_test.go
export GOWORK=off

go vet ./...
staticcheck ./...
go test -race ./...

expect_failure() {
    local diagnostic="$1"
    shift
    local status=0
    "$@" > "$fixture/output.log" 2>&1 || status=$?
    if [[ "$status" == 0 ]]; then
        printf 'FALSE GREEN: expected %s\n' "$diagnostic" >&2
        exit 1
    fi
    if ! grep -Fq "$diagnostic" "$fixture/output.log"; then
        printf 'Unexpected failure (exit %s), expected %s\n' "$status" "$diagnostic" >&2
        exit 1
    fi
    printf 'PASS: detected %s\n' "$diagnostic"
}

printf 'package gatefixture\nfunc BadFormat( ) int {return 1}\n' > bad_fmt.go
gofmt -l bad_fmt.go > format.log
grep -Fxq bad_fmt.go format.log
rm bad_fmt.go
printf '%s\n' 'PASS: detected unformatted fixture'

printf 'package gatefixture\nimport "fmt"\nfunc BadVet() { fmt.Printf("%%d", "text") }\n' > bad_vet.go
expect_failure 'fmt.Printf format %d has arg "text" of wrong type string' go vet ./...
rm bad_vet.go

printf 'package gatefixture\nfunc unusedFixture() {}\n' > bad_staticcheck.go
expect_failure 'func unusedFixture is unused (U1000)' staticcheck ./...
rm bad_staticcheck.go

printf '%s\n' \
    'package gatefixture' \
    'import ("sync"; "testing")' \
    'func TestSeededRace(t *testing.T) {' \
    '  var count int' \
    '  var wg sync.WaitGroup' \
    '  for i := 0; i < 8; i++ {' \
    '    wg.Add(1)' \
    '    go func() { defer wg.Done(); for j := 0; j < 1000; j++ { count++ } }()' \
    '  }' \
    '  wg.Wait()' \
    '}' > bad_race_test.go
expect_failure 'WARNING: DATA RACE' go test -race -count=1 ./...
rm bad_race_test.go

[[ -z "$(gofmt -l value.go)" ]]
go vet ./...
staticcheck ./...
go test -race ./...
printf '%s\n' 'ALL SEEDED GATE CHECKS PASSED (disposable fixtures)'
