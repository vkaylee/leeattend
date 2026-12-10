# Compose Dependency Audit

> Historical gate evidence. Redis topology/dependency references below are superseded by [PostgreSQL runtime state](../docs/decisions/0006-postgres-runtime-state.md). Current Compose has no Redis service; prior timing/results are not verification of this cutover.

## Test impact matrix

- Historical changed behavior (2026-12-05): Compose files and wrappers resolved repo paths, selected profiles and validated manifests. The former test transport configuration is retired by ADR-0006.
- Existing behavior: Development, test, and production service names and networks remain unchanged.
- Inputs/boundaries: Missing production variables must fail validation; absent `PROJECT_ROOT` must not silently produce blank test mounts; stale profile names must not be accepted.
- Failures: Dependency startup ordering, PgBouncer readiness, missing required runtime configuration and invalid Compose interpolation.
- Operations: Validation must cover production, development, test, and merged CI Compose configurations.
- Security: No secrets added; test credentials remain non-production fixtures.

## Rule IDs

- Execution wrappers: use repository Compose/tool wrappers and hermetic commands.
- Configuration management: fail fast on required configuration and detect drift.
- Testing standards: verify changed behavior with focused and full LeeDevKit targets.
- Business continuity: dependency health and accurate readiness checks.

## LDK-5 — Test lifecycle and concurrency

**Status:** Verified locally (2026-12-05).

- Run tests through `leedevkit test`; it assigns `<namespace>-test-<runid>` projects and holds exclusive locks for the fixed-name Go/Bun caches in `.compose/docker-compose.test.yml`.
- Test PostgreSQL storage is tmpfs. Test runs do not mount persistent dev DB volumes. Preserve currently declared dependencies unless focused contract evidence supports a change; the old transport dependency was removed by the separately verified ADR-0006 migration.
- Cache names deliberately remain non-external. Frontend `node_modules`, Vite build output, shared workspace data and Playwright artifacts have shared write paths; making only caches external is not a safe concurrency upgrade.
- A second overlapping test command must exit nonzero with the shared-volume contention diagnostic before starting its test services. This is expected refusal, not a passing test. Retry after the first run completes.
- Verification must observe a successful owning run, expected contention, then a successful sequential run. Do not run `doctor --prune-volumes`, `down -v`, ownership changes, or dev migration/restart as part of this check.
- `leedevkit exec` is a non-test workflow and does not establish full test-session isolation. Do not run dependency installs, code generation, builds or other workspace/cache writers through it concurrently with tests in the same workspace.
- Upgrade condition: isolate all writable mounts/artifacts per run, prove cache concurrent-write safety, then measure throughput before changing the locking policy. No concurrency implementation in LDK-5.

Historical timing baseline (2026-12-05): full regression approximately 411–434 seconds on this workspace with the dependency topology then in use. These timings are not current dependency requirements or verification of the later cutover; retain them only as prior measurements.

### Executed evidence

- Owning `leedevkit test all --json --quiet`: exit 0, `full_regression: true`, all three phases passed, 407.93s.
- Overlapping `leedevkit test api --json --quiet`: expected refusal, exit 2, shared Compose volume `leeattend-test_bun-cache` in use by another active test run. No passing suite claimed for this refusal.
- After owner finished, sequential `leedevkit test api --json --quiet`: exit 0, `full_regression: true`, all three phases passed, 71.30s; 1,073 race unit and 1,184 DB integration tests, zero failures.
- Full-suite frontend retained 59 passed/17 viewport-applicability skips and 317 lint warnings/0 errors; typecheck/i18n passed.
- Full-run logs: `.test_logs/infra-2408966089/go-unit-tests.log`, `infra-3126505978/go-integration-tests.log`, `infra-1306185055/go-linting.log`, `infra-1841946602/web-integration-tests.log`, `infra-3976725313/web-linting.log` under `.test_logs/`. Sequential API logs: `infra-1272079908/go-unit-tests.log`, `infra-631005582/go-integration-tests.log`, `infra-4042054623/go-linting.log` under `.test_logs/`.
- Test Compose parsed JSON before/after comments is identical; production/dev Compose unchanged. No volume deletion, pruning, ownership change, dev DB access, or destructive cleanup performed. Persistent cache content was not byte-compared (normal cache writes expected); evidence establishes successful reuse and release of test locks, not data-content audit.

## LDK-D1 — Dev CLI Compose merge blocker

**Status:** Configuration incompatibility reproduced, runtime not attempted (2026-12-05).

Installed 0.22.0 `cmd/leedevkit/dev.go:48-52` explicitly selects root `docker-compose.yml` followed by `.compose/docker-compose.dev.yml`; no supported per-dev file selector was found in this dispatch. The project dev file is standalone by design. Existing `scripts/_compose-validate.sh:22-29` validates standalone dev, not this merged invocation.

Read-only checks, no container/service/volume operations:

- `docker compose --env-file .env.standalone.example -f docker-compose.yml -f .compose/docker-compose.dev.yml config --format json` piped directly to a whitelist of non-secret fields. Only sanitized mount/build fields persisted in `/tmp/ldk-dev-merged-safe.json`; no resolved environment or credentials saved.
- Root-file-relative resolution turns dev API `..:/app` into the parent of this repository, web build/bind into a sibling `webdashboard`, and Caddy bind into a parent-directory file. These do not match standalone dev paths. Production license/storage mounts remain on API; PgBouncer TLS bind survives dev `volumes: []` under merge semantics.
- Standalone dev render with the same committed example env resolves API workspace to repo root, web context to repo `webdashboard/`, Caddyfile to repo `Caddyfile-dev`, PgBouncer mounts empty. Sanitized `/tmp/ldk-dev-standalone-safe.json` confirms differences.
- Clean-process renders used `env -i PATH="$PATH" HOME="$HOME"` plus `--env-file /dev/null` (no local `.env` read): merged config exit 1 for required production variables; standalone dev config exit 0. Persisted output contains variable names only, no real secrets.
- Existing Compose validator still exits 0 for its configured independent manifests (`/tmp/ldk-dev-validate.log:1`); this is not evidence the CLI merge works.

**Disposition:** Do not run `leedevkit dev up/restart/migrate` on this configuration. Keep standalone dev and production Compose unchanged. Resolve through a separately reviewed DevKit file-selection feature or project-owned standalone dev wrapper/contract; do not repurpose production Compose, bypass interpolation with real secrets, or use unverified `COMPOSE_FILE` overrides when CLI passes explicit `-f` files. No selected runtime workaround or compatibility pass claimed. Scope rules: ai-agent-governance §4/§6/§7, configuration-management §Configuration Safety, testing-standards §Verification report. No application tests rerun: only configuration render evidence and documentation changed.

## LDK-D2 — Standalone dev wrapper

**Status:** Wrapper/config verified; runtime not attempted (2026-12-05).

`bash scripts/dev-compose.sh` is the project-owned workaround, not a patch to external DevKit. Provider selection follows existing validator (podman-compose, docker-compose, docker compose); sole absolute `-f` dev file prevents root merge/path errors. Required `DEV_COMPOSE_PROJECT` matches a safe name ending `-dev` and sets both project flag and interpolation namespace. No default avoids silently selecting a new persistent volume namespace; suffix alone does not prove selected resources are safe.

Commands are strictly `config` (quiet), `ps`, `logs SERVICE` (no follow), `up` (detached), `restart SERVICE`. Unknown/extra args, direct migration restart and destructive commands rejected. Service lookup uses `config --services`. Explicit `/dev/null` env file prevents automatic local env loading; inherited variables remain effective. `COMPOSE_PROFILES` unset to avoid implicit manual-profile activation. No arbitrary flags or env-file selection.

**Operational warning:** `up` starts dependencies including `db-migrate`, which can apply schema/seeds and write dev accounts. Operator must confirm intended existing project/volumes and authorize actual up/restart separately. No lifecycle runtime action was performed here.

Evidence: one offline `scripts/tests/test_dev_contract.sh` was RED before wrapper and passed after implementation, covering project/input rejection before provider, complete ordered dispatch argv, sole file/cwd/env, declared services, three provider forms and exit propagation. ShellCheck/bash syntax passed after correcting one fixture assertion warning. Clean-process real `config` with `DEV_COMPOSE_PROJECT=leeattend-contract-dev` exit 0, empty stdout/stderr (`/tmp/ldk-d2-config.stdout`, `/tmp/ldk-d2-config.stderr`); config creates no services/volumes. Production/dev Compose unchanged. No claim of runtime readiness, migration or volume reuse. Removal condition: replace wrapper only after DevKit supports this standalone contract and equivalent checks pass. No Go/web suite rerun: application unchanged; wrapper/provider fixture plus real config parser cover changed boundary.

## LDK-D3 — Native LeeDevKit dev layout

**Status:** Configuration fix verified; runtime start not performed (2026-12-10).

- Scope: temporary LeeAttend-only compatibility with global LeeDevKit 0.22.0. No external DevKit edits or replacement lifecycle wrappers. Owner: LeeAttend maintainers; review by 2027-01-10. Removal condition: released DevKit supports explicit standalone dev selection and equivalent path/production-isolation checks pass; reassess the root layout through a reviewed change, not automatic file churn.
- Plan: move unchanged production manifest to root `docker-compose.production.yml`; move standalone dev to root `docker-compose.yml` and rebase its relative paths; remove conventional dev override and obsolete wrapper; update active consumers and verification.
- Rule IDs: `ai-agent-governance §4/§7` (scope and truthful completion), `development-workflow §Behavior-verification loop` (RED/GREEN regression), `configuration-management §Configuration Safety` (production fail-closed, no secret disclosure), `testing-standards §Select and run checks/§Verification report` (integration and accurate limits).
- Contract: `devComposeFiles` selects only root when conventional override is absent. Production image/TLS/license/secret requirements remain unchanged. Existing dev volume keys and relative resource paths are preserved; no container/volume deletion or dev DB mutation authorized by implementation approval.
- Regression: rewritten `bash scripts/tests/test_dev_contract.sh` failed before layout fix on required production inputs (2026-12-10 13:43 +07:00, exit 4), then passed after moving manifests/rebasing paths. Assertions cover clean-environment render, root-relative mounts/build, no inherited production mounts, volume/network names and required production inputs. The test only renders configuration; no lifecycle operations.
- Verified: `bash scripts/_compose-validate.sh` passed development, production, test and CI renders; `leedevkit dev ps` exit 0 without previous missing-variable warnings; `shellcheck scripts/_compose-validate.sh scripts/tests/test_dev_contract.sh`, `bash -n` for changed shell files, and `git diff --check` passed. SHA-256 of production content matches original root manifest: `e26002258d61201b1b409bb9ffab70ce32620e41bce050123c75ac39990c38b6`.
- Full regression: `leedevkit test all --json --quiet` exit 0, `status: passed`, `full_regression: true`, all three phases passed (411.83s). Go: 1,085 race unit and 1,207 DB integration test passes, no failed events. Web: 2,929 unit passes; E2E 59 passed/17 skipped (viewport applicability). Web lint: 318 warnings/0 errors; TypeScript and locale reconciliation passed. Go lint reports 283 existing complexity findings; no Go changes relative to baseline, new-findings scan skipped by configured gate. No called-code vulnerabilities; govulncheck reports one unused module-level vulnerability. No dependency changes in this task.
- Logs: `.test_logs/infra-2570693574/go-unit-tests.log`, `.test_logs/infra-1582808239/go-integration-tests.log`, `.test_logs/infra-2335382504/web-unit-tests.log`, `.test_logs/infra-784798407/web-integration-tests.log`, `.test_logs/infra-2679794588/go-linting.log`, `.test_logs/infra-809234955/web-linting.log`. Source/config reviewed directly; graph freshness metadata changed and is not the basis for compatibility claims.
- Operator-impact note: production automation must now specify `-f docker-compose.production.yml`; unqualified Compose selects development. Historical production commands in changelog/audit evidence are not current deployment instructions.
- Runtime start/restart/migration and live volume-reuse checks remain unexecuted pending separate authorization; do not equate config parsing or `dev ps` with readiness.

### Tunnel host follow-up (2026-12-10)

- Added only development Caddy to existing external `cloudflare_tunnel` with network alias `leeattend`; removed its host port publishing. Compose regression checks alias, external network ownership, no host ports and no other service on shared tunnel network. RED before change, GREEN afterward; Compose validation/ShellCheck passed. No public Cloudflare hostname/Access configuration changed.
- User reported Vite rejection for `leeattend-dev.vlee.dev`. Reproduced through `leedevkit dev exec caddy -- wget` against dev frontend: HTTP 403. Added the exact hostname to `server.allowedHosts`, preserving the existing list and rejection of unknown hosts.
- Runtime observation: Vite config reload called `findAvailablePort` while the old server still owned 5173, selecting 5174; port 5173 then refused requests. Restricted port discovery to test mode/workers; dev remains at strict 5173 for Caddy. Hot reload restored service without explicit restart/up or migrations.
- Live regression: allowed hostname returned HTTP 200 from frontend on 5173 and through local Caddy port 80; `unapproved.invalid` returned HTTP 403. Commands used global `leedevkit dev exec caddy`; no remote domain requests or credentials involved.
- Follow-up: operator rejected deployment domains hardcoded in TypeScript. Removed domain literals from `vite.config.ts`, retaining only internal `caddy`; dev Compose now injects native `__VITE_ADDITIONAL_SERVER_ALLOWED_HOSTS` with overrideable dev-domain default. Verified installed Vite 7.3.2 treats this variable as one hostname, despite current upstream docs supporting comma-separated values. Compose default/override assertions and installed Vite `resolveConfig` probe passed. Environment delivery to an existing running container requires authorized recreation through `leedevkit dev up`; no such action performed. Full web regression rerun after the environment change passed: `leedevkit test web --json --quiet`, exit 0, `full_regression: true` (351.40s), 2,929 unit passes, E2E 59 passed/17 skips, lint 318 warnings/0 errors, TypeScript/i18n passed. Logs: `.test_logs/infra-1648339498/web-unit-tests.log`, `.test_logs/infra-3121344567/web-integration-tests.log`, `.test_logs/infra-2026544023/web-linting.log`.
- Full `leedevkit test web --json --quiet` passed, exit 0, `full_regression: true` (330.96s): 2,929 unit passes, E2E 59 passed/17 viewport-applicability skips, lint 318 warnings/0 errors, TypeScript and locale checks passed. Logs: `.test_logs/infra-381470663/web-unit-tests.log`, `.test_logs/infra-1799939975/web-integration-tests.log`, `.test_logs/infra-3481709344/web-linting.log`.
