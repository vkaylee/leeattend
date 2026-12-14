# LeeAttend AI Context

## Current runtime

- Go 1.26+ `net/http` API in `apiserver/`
- React/Vite/TypeScript SPA in `webdashboard/`
- PostgreSQL and MinIO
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

## Dev lifecycle

Use global `leedevkit dev up`, `leedevkit dev ps`, `leedevkit dev logs <service>` and `leedevkit dev restart <service>`. Root `docker-compose.yml` is now standalone development; `.compose/docker-compose.dev.yml` is intentionally absent so LeeDevKit 0.22.0 selects root alone. Production moved without behavioral changes to `docker-compose.production.yml`; deployment commands must select it explicitly with `-f`. This avoids production interpolation, inherited TLS/license mounts and root-relative dev path errors without modifying external DevKit or adding a wrapper.

Project defaults to `leeattend-dev` from the namespace; `LEEDEVKIT_DEV_PROJECT` and `COMPOSE_PROJECT_NAME` can override it. Confirm the intended existing project before mutations. Dev volume keys are unchanged; selecting another project can select other volumes. Normal Compose environment loading applies; do not load production configuration for dev.

`up` can run migrations/account seeds and change dev data. Request operator authorization before up/restart/migrate; never delete volumes to fix configuration. Configuration/CLI inspection does not certify runtime readiness, migration correctness or live volume reuse. `leedevkit dev migrate` is not newly certified by this layout change. Run `bash scripts/_compose-validate.sh` for read-only configuration regression checks. See [`LDK-D3`](../tasks/compose-dependency-audit.md#ldk-d3--native-leedevkit-dev-layout); earlier merge-blocker/wrapper sections are historical and superseded. No project-local lifecycle wrapper remains.

## Remote MCP secret delivery

`kanban-ai` uses `scripts/_kanban-mcp.sh` with pinned `mcp-remote@0.17.4`. Operator must provision `KANBAN_AI_TOKEN` in the harness process environment before startup; never paste it into chat, tracked config or command arguments. No credential is automatically recovered from Git or copied into a private file. Missing/empty/malformed token fails before `npx`; header argument contains only a literal placeholder expanded inside mcp-remote. Project config resolves launcher via harness-provided `CLAUDE_PROJECT_DIR` and fails if absent, independent of cwd. No live authenticated connection was tested or reconnected.

Offline contract: `bash scripts/tests/test_kanban_mcp.sh`. Pin covers top-level package only, not transitive dependency reproducibility. Env delivery does not prevent access by other processes with sufficient privileges. Removing tracked credential does not revoke it or erase history: owner rotation/revocation remains required if active; do not probe validity remotely. Addon `main` remains unpinned: current DevKit installer clones a branch/tag, and a recorded lock SHA alone does not enforce immutable installation.

## Context boundaries

- `docs/archive/` is historical, not active instruction; consult it only when historical evidence is relevant. It remains available to Git and security searches.
- LeeDevKit is an external global tool installed at `~/.leedevkit/current/`; use global `leedevkit` CLI. Do not rely on local `.leedevkit/`.
- `docs/dev-accounts.md` is operationally sensitive; read only for authenticated UI/API testing and never copy credentials into artifacts.
- Do not load every plan or task. Choose by domain and stated status; verify its claims and unchecked work against current code, configuration and applicable rules before relying on it. A completed or superseded plan is historical even if still outside the archive.
