# Compose Dependency Audit

> Historical gate evidence. Redis topology/dependency references below are superseded by [PostgreSQL runtime state](../docs/decisions/0006-postgres-runtime-state.md). Current Compose has no Redis service; prior timing/results are not verification of this cutover.

## Test impact matrix

- Changed behavior: Compose files and wrappers now resolve repo paths, select declared profiles, validate production/CI manifests, and provide test Redis configuration.
- Existing behavior: Development, test, and production service names and networks remain unchanged.
- Inputs/boundaries: Missing production variables must fail validation; absent `PROJECT_ROOT` must not silently produce blank test mounts; stale profile names must not be accepted.
- Failures: Dependency startup ordering, PgBouncer readiness, missing Redis configuration, invalid Compose interpolation.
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
- Test PostgreSQL storage is tmpfs. Test runs do not mount persistent dev DB volumes. Keep PgBouncer/Redis dependencies until focused contract evidence supports removal.
- Cache names deliberately remain non-external. Frontend `node_modules`, Vite build output, shared workspace data and Playwright artifacts have shared write paths; making only caches external is not a safe concurrency upgrade.
- A second overlapping test command must exit nonzero with the shared-volume contention diagnostic before starting its test services. This is expected refusal, not a passing test. Retry after the first run completes.
- Verification must observe a successful owning run, expected contention, then a successful sequential run. Do not run `doctor --prune-volumes`, `down -v`, ownership changes, or dev migration/restart as part of this check.
- `leedevkit exec` is a non-test workflow and does not establish full test-session isolation. Do not run dependency installs, code generation, builds or other workspace/cache writers through it concurrently with tests in the same workspace.
- Upgrade condition: isolate all writable mounts/artifacts per run, prove cache concurrent-write safety, then measure throughput before changing the locking policy. No concurrency implementation in LDK-5.

Prior timing baseline: full regression approximately 411–434 seconds on this workspace. Extra dependency startup exists for Go unit/lint because current runner depends on healthy PgBouncer/Redis; no dependency removed on assumption.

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
