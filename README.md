# LeeAttend - Attendance Management System

A comprehensive attendance management system with central API server and web dashboard.

## 📂 Project Structure

```
leeattend/
├── apiserver/        # Go API Server
│   └── REST API and database layer
├── webdashboard/     # React/Vite/TypeScript SPA
└── docs/             # System Documentation
```

## Project Components

1. **`apiserver`**: Go 1.26+ (`net/http`, `pgx/v5`, `sqlc`) API for attendance, payroll, files, monitoring, and dashboard access.
2. **`webdashboard`**: React, Vite, and TypeScript web interface for system management and monitoring.
3. **`docs`**: Detailed guidance and operational documentation. LeeAttend runtime uses Go plus React/Vite/TypeScript; retired implementation archives are not part of active project context.


## 🤖 For AI Agents & Developers

> **Current project context:** The active application runtime is Go plus React/Vite/TypeScript. Follow `AGENTS.md` and `.agent/rules/`; use `leedevkit test` for verification.

### Development commands and compatibility

Use global `leedevkit` from PATH; CI pins reviewed **0.22.0**. Discover commands with `leedevkit --help`, `leedevkit targets`, and `leedevkit dev --help`.

Global CLI supports `leedevkit dev up`, but its 0.22.0 root+dev merge is incompatible with this project's standalone dev file (wrong relative paths and inherited production mounts). Do not use its `dev up/restart/migrate` path for this checkout.

Project workaround: `bash scripts/dev-compose.sh config`, with `DEV_COMPOSE_PROJECT` set by the operator to the confirmed existing dev project name, ending in `-dev`. No default: choosing a new name can select different volumes/networks. Wrapper uses only standalone dev Compose, ignores automatic `.env` files (`--env-file /dev/null`) and `COMPOSE_PROFILES`; exported environment values still apply. `config` validates quietly without printing resolved secrets.

Supported wrapper commands: `config`, `ps`, `logs SERVICE` (no follow), `up`, `restart SERVICE`; no arbitrary flags, `down`, `clean`, `exec`, direct migration or restart of `db-migrate`. **Do not run `up` or `restart` without separate operator authorization. `up` can run dependency migrations/seeds and change dev data.** Only offline dispatch and real config parsing were verified; service readiness, migrations and volume reuse remain untested. See [`Compose audit`](tasks/compose-dependency-audit.md#ldk-d2--standalone-dev-wrapper).

For hermetic non-test work, use the configured runner, for example:

```bash
leedevkit exec apiserver -- go build -o /tmp/leeattend-gate-build .
```

Do not run workspace/cache writers through `exec` concurrently with tests. Test lifecycle and locking details: [`tasks/compose-dependency-audit.md`](tasks/compose-dependency-audit.md#ldk-5--test-lifecycle-and-concurrency).


## 📖 Documentation
- [AI Context](docs/ai-context.md)
- [Documentation Map](docs/README.md)
- [Source of Truth](docs/source-of-truth.md)
- [System Architecture](docs/architecture/system-architecture.md)
- [API Reference](docs/api/api-reference.md)
- [Deployment Guide](docs/operations/deployment-guide.md)


## Standalone On-Prem Deployment

Use [`docker-compose.yml`](./docker-compose.yml) for the approved one-company Linux appliance deployment. Installation is documented in [`docs/operations/standalone-deployment.md`](docs/operations/standalone-deployment.md); encrypted backup and restore are documented in [`docs/operations/standalone-backup-restore.md`](docs/operations/standalone-backup-restore.md).
## 🧪 Testing

### Prerequisites
- Global LeeDevKit; reviewed local/CI baseline: **0.22.0**.
- A supported container engine and Compose provider. Dependency tools run inside configured test images; host Go/Bun installation is not required.
- Git history containing lint baseline (`origin/main` by default; PR CI passes the base SHA).

### Running Tests

```bash
leedevkit test all --json --quiet # Full configured Go + web regression
leedevkit test api               # Go race unit, DB integration and lint
leedevkit test web               # Web unit, mock-backed browser E2E and lint
```

Focused flags such as `--lint-only`, `--unit-only`, and `--e2e-only` are iteration tools, not proof of full regression. `--pattern` is unsupported for web and rejected for this project's custom Go unit gate. For focused Go iteration, use `leedevkit exec apiserver -- go test -run TestName ./...`, then run the full configured target before claiming regression coverage. Manual CI rejects non-empty filters instead of ignoring them.

### Gate coverage and isolation

- **Go:** check-only gofmt, vet, staticcheck, golangci report/new-findings policy, govulncheck and module verification. SQLC diff runs only when module SQLC config exists (currently absent). Unit tests use `-race -cover`; tagged integration applies migrations/seeds to disposable PostgreSQL. OpenAPI/generated TypeScript freshness remains a separate PR CI job, not part of Go lint or `test all`.
- **Web:** Bun unit tests, lint, TypeScript, i18n and Playwright. Browser E2E uses mocked API/session/WebSocket responses, not a live Go API; it does not replace DB integration or authenticated route × role audits.
- **Isolation:** test DB uses tmpfs/per-run Compose projects. Fixed-name caches and shared frontend writable paths intentionally serialize runs; do not bypass locks by making caches external or prune/delete volumes to clear contention.
- **Recorded local baseline (2026-12-05):** Go race unit 1,073; Go DB integration 1,184; web unit 2,922; browser E2E **59 passed/17 viewport-applicability skips**; web lint **317 warnings/0 errors**, typecheck/i18n passed. These are observed results, not warning allowances or proof every E2E scenario ran. Skip breakdown and evidence: [`docs/ai-context.md`](docs/ai-context.md#verification-boundaries).

Read phase logs under `.test_logs/` plus structured JSON and exit status. Required failed/blocked/unexpectedly skipped gates are not success. Remote GitHub Actions execution remains unverified; local workflow contracts and equivalent commands do not certify remote CI or production deployment.

## 📝 Changelog
See [CHANGELOG.md](./CHANGELOG.md) for version history.