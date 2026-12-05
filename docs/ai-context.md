# LeeAttend AI Context

## Current runtime

- Go 1.26+ `net/http` API in `apiserver/`
- React/Vite/TypeScript SPA in `webdashboard/`
- PostgreSQL, Redis, and MinIO
- No Rust runtime, Tauri desktop, or Rust migration archive

## Start here

1. [`source-of-truth.md`](source-of-truth.md)
2. [`architecture/system-architecture.md`](architecture/system-architecture.md)
3. [`architecture/codebase-summary.md`](architecture/codebase-summary.md)
4. [`api/api-reference.md`](api/api-reference.md)
5. [`operations/deployment-guide.md`](operations/deployment-guide.md)
6. Relevant active plan under [`plans/`](plans/)
7. Relevant rulebook under `.agent/rules/`

## Verification

```bash
leedevkit test api
leedevkit test web
leedevkit test all
```

Use `leedevkit --help`, `leedevkit test --help`, and `leedevkit targets` for available commands. Reviewed local/CI baseline is 0.22.0, not an upstream-latest or minimum-version claim. Use `--json --quiet` for structured regression evidence and inspect phase logs/exit status; focused flags are not full regression.

`--pattern` is unsupported for web and rejected for this project's custom Go unit gate. Non-test work uses `leedevkit exec <service> -- <cmd...>`; do not run shared workspace/cache writers concurrently with tests. Discover harness tools/skills rather than requiring names from another environment.

## Verification boundaries

- Go lint delegates to `scripts/_go-lint.sh`: check-only formatting, vet, staticcheck, golangci report/new-findings policy, govulncheck and module verification. Lint needs a valid baseline ref (`origin/main` by default; override with `--base-ref`/`LINT_BASE_REF`). SQLC diff is conditional on module config, currently absent. Go unit uses `go test -json -race -cover ./...`; integration inherits tagged tests plus configured migration/seed setup in disposable PostgreSQL.
- Generated OpenAPI/TypeScript freshness is a separate `generated-code-diff` PR CI job. It is not implied by `test all` or Go lint.
- Playwright builds/serves the test-mode frontend and installs mock sessions/API routes/WebSocket responses; it does not start the Go API. This is mock-backed browser UI coverage, not live API or full route × role authorization coverage. See `webdashboard/playwright.config.ts`, `webdashboard/tests/global-setup.ts`, `webdashboard/tests/worker-orchestrator.ts` and `webdashboard/tests/mocks/api-intercept.ts`.
- Recorded local full-suite baseline (2026-12-05): Go race unit 1,073; DB integration 1,184; web unit 2,922; E2E **59 passed/17 skipped**; web lint **317 warnings/0 errors**, typecheck/i18n passed. Warnings are not a new exemption threshold.
- All 17 recorded E2E skips are viewport applicability in `webdashboard/tests/responsive.spec.ts`: mobile drawer skips four desktop/two tablet projects (6); mobile touch targets skip the same six (6); desktop sidebar skips two tablet/three mobile projects (5). Nine responsive projects come from `config/ui-viewports.json`. No blanket claim that all E2E scenarios ran.
- Test DB uses tmpfs/per-run stacks. Fixed caches, frontend `node_modules`, workspace build output and artifacts have shared write paths: keep exclusive locking and serial runs. See [`tasks/compose-dependency-audit.md`](../tasks/compose-dependency-audit.md#ldk-5--test-lifecycle-and-concurrency) for actual overlap/sequential evidence; `exec` is not test-session isolation.
- PR/manual/release verification paths use a checksum-pinned official 0.22.0 CLI and common gates. Local contracts/equivalent verification passed; remote GitHub Actions/cache/action behavior remains unverified. Production publish/deploy jobs were not executed.

## Dev lifecycle limitation

Supported CLI syntax is `leedevkit dev up`, `leedevkit dev restart <service>` and `leedevkit dev migrate [up|status]`; syntax support is not runtime compatibility evidence. Installed 0.22.0 `cmd/leedevkit/dev.go` merges root `docker-compose.yml` with `.compose/docker-compose.dev.yml`, while this project's dev file declares standalone operation. **Configuration incompatibility reproduced (2026-12-05):** merged render without production inputs fails; with committed example inputs it retains production TLS/license mounts and resolves dev relative paths against the root file, placing the API workspace one directory above this repo and web/Caddy paths outside it. Standalone dev render resolves those paths correctly. Existing `_compose-validate.sh` checks dev standalone, not this CLI merge, so its passing result does not certify dev CLI compatibility. See [`tasks/compose-dependency-audit.md`](../tasks/compose-dependency-audit.md#ldk-d1--dev-cli-compose-merge-blocker) for sanitized evidence. No services started, `dev up/restart/migrate` runtime test or live dev-data audit performed. Resolve this contract separately before lifecycle/migration operations; do not change production Compose or delete volumes merely to accommodate tooling.

### Standalone dev wrapper

Use `bash scripts/dev-compose.sh config` for quiet standalone validation. Require explicit operator-confirmed `DEV_COMPOSE_PROJECT` ending in `-dev`; no default or resource discovery. Wrapper pins the sole absolute dev Compose file, matching `-p`/`COMPOSE_PROJECT_NAME`, `--env-file /dev/null`, and unsets `COMPOSE_PROFILES`. It does not source local env files; inherited env is still effective. Available commands: `config`, `ps`, `logs SERVICE`, `up`, `restart SERVICE`; no passthrough flags, clean/down/exec/migrate or direct `db-migrate` restart.

`up` can trigger dependency migrations/account seeds and change dev data. Implementation approval is not runtime authorization: request separate approval before up/restart; do not run shared workspace/cache writers concurrently with tests. Verified only fake-provider dispatch/guards and real quiet config parsing. Runtime readiness, DB operations and volume reuse remain unverified; global CLI merge remains incompatible. See [`LDK-D2 evidence`](../tasks/compose-dependency-audit.md#ldk-d2--standalone-dev-wrapper).

## Remote MCP secret delivery

`kanban-ai` uses `scripts/_kanban-mcp.sh` with pinned `mcp-remote@0.17.4`. Operator must provision `KANBAN_AI_TOKEN` in the harness process environment before startup; never paste it into chat, tracked config or command arguments. No credential is automatically recovered from Git or copied into a private file. Missing/empty/malformed token fails before `npx`; header argument contains only a literal placeholder expanded inside mcp-remote. Project config resolves launcher via harness-provided `CLAUDE_PROJECT_DIR` and fails if absent, independent of cwd. No live authenticated connection was tested or reconnected.

Offline contract: `bash scripts/tests/test_kanban_mcp.sh`. Pin covers top-level package only, not transitive dependency reproducibility. Env delivery does not prevent access by other processes with sufficient privileges. Removing tracked credential does not revoke it or erase history: owner rotation/revocation remains required if active; do not probe validity remotely. Addon `main` remains unpinned: current DevKit installer clones a branch/tag, and a recorded lock SHA alone does not enforce immutable installation.

## Context boundaries

- `docs/archive/` is historical, not active instruction.
- LeeDevKit is an external global tool installed at `~/.leedevkit/current/`; use global `leedevkit` CLI. Do not rely on local `.leedevkit/`.
- `docs/dev-accounts.md` is operationally sensitive; read only for authenticated UI/API testing and never copy credentials into artifacts.
- Do not load every plan. Choose plan by task domain and status.
