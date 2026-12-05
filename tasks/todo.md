# Employee create page and user-side linking — task list

## Phase 0 — Baseline and contract freeze

- [ ] **T0.1** Capture current employee/member tests, route tree, generated API contract, create/edit call sites, and preserve unrelated worktree changes.
- [ ] **T0.2** Write route × role matrix for `employee`, `team_lead`, `shift_manager`, `hr_manager`, `admin`; include allowed/denied route/actions, expected 403/redirect, console, network, and untested reasons.
- [ ] **T0.3** Freeze `/employees/new` route, allowlisted return context, `enrollment_id` prefill behavior, and no PII/form state in URL.
- [x] **T0.4** Choose `members:employee:link`; reject link conflicts with `409` (no force-transfer v1); reject removed employee mutation fields explicitly; keep create active.

### Checkpoint A

- [ ] Human reviews API ownership, permissions, conflicts, return context, and compatibility before implementation.

## Phase 1 — User-side identity contract

- [x] **T1.1** Add member-scoped link/unlink API and route.
- [x] **T1.2** Add organization/member/employee scope checks and deterministic 401/403/404/409 errors.
- [x] **T1.3** Make link/unlink plus employee-tenure identity update atomic; add audit evidence; preserve existing links.
- [ ] **T1.4** Add API/repository integration tests for success, unlink, idempotency, conflict, cross-scope, rollback, and concurrency (handler coverage added; DB integration pending).
- [x] **T1.5** Update OpenAPI and frontend API wrapper; generated type regeneration blocked by denied `bunx openapi-typescript` permission.

### Checkpoint B

- [ ] User-side link/unlink contract passes API and integration tests.
- [ ] Existing link records remain unchanged.

## Phase 2 — Remove employee-side identity ownership

- [ ] **T2.1** Remove employee mutation `user_id`/`force_transfer` behavior after User-side API exists.
- [ ] **T2.2** Preserve read-only `EmployeeRecord.user_id` for existing consumers.
- [ ] **T2.3** Implement and test chosen stale-client compatibility behavior; no silent dropped identity fields.
- [ ] **T2.4** Regenerate TypeScript API types and update employee API tests.

### Checkpoint C

- [ ] Employee HR create/update cannot link, unlink, or steal accounts.
- [ ] ESS/attendance/read consumers still resolve existing links.

## Phase 3 — Employee create page

- [x] **T3.1** Extract page-level HR form state/mutation from `EmployeeFormModal`; reuse existing form inputs, queries, mutation, toast, and query keys.
- [x] **T3.2** Remove organization-member fetching, user combobox, and `user_id` from employee create payload.
- [x] **T3.3** Add `employees.new.tsx` and `.lazy.tsx` route pair with `employees:create` guard and error boundary.
- [x] **T3.4** Move Add Employee action from modal open to `/employees/new` navigation.
- [x] **T3.5** Add responsive page header/back/cancel/save, validation, loading/error, focus, duplicate-submit prevention, and dirty blocker.
- [x] **T3.6** Preserve safe `enrollment_id` prefill without user linking.
- [ ] **T3.7** Add page, route, navigation, and regression tests (written; wrapper execution blocked by container lifecycle readiness).

### Checkpoint D

- [ ] Authorized direct and header entry reaches `/employees/new`.
- [ ] No create modal opens; submit success/failure behavior verified.
- [ ] Employee list/detail and non-create dialogs regressions pass.

## Phase 4 — User/Member linking UI

- [x] **T4.1** Add Members-side link/unlink control with `members:employee:link` permission gate.
- [x] **T4.2** Add linked/unlinked/loading/empty/error/conflict/pending states and explicit unlink confirmation; no force-transfer in v1.
- [x] **T4.3** Use bounded employee candidate search; invalidate member and employee queries on success.
- [ ] **T4.4** Add member UI/API contract tests and PII-safe artifact checks (existing member regression passes; dedicated link UI tests pending).
- [ ] **T4.5** Add read-only linked-account status on employee detail if absent.

### Checkpoint E

- [ ] Members is sole link/unlink UI entry point.
- [ ] Conflict never silently reassigns; downstream identity behavior verified.

## Phase 5 — Cleanup and release verification

- [ ] **T5.1** Migrate attendance prefill caller and detail/list edit navigation to page route.
- [ ] **T5.2** Remove obsolete create modal state/imports/member lookup after exhaustive call-site search; retain non-create dialogs.
- [ ] **T5.3** Update i18n, tests, generated route tree, and generated API types through wrappers.
- [ ] **T5.4** Run focused web/API tests during iteration.
- [ ] **T5.5** Run `leedevkit test web </dev/null`.
- [ ] **T5.6** Run `leedevkit test api </dev/null` and `leedevkit test all </dev/null` when backend/OpenAPI/DB contract changed.
- [ ] **T5.7** Perform route × role browser audit at 1920×1080, then mobile smoke; record direct URL, refresh, validation, success, failure, dirty, auth, console, and network evidence.
- [ ] **T5.8** Read per-phase `.test_logs/`; report pass/fail/skip/warnings and remaining risks.

### Final checkpoint

- [ ] Employee create is dedicated page, one page, no user selector.
- [ ] User linking is User/Member-owned, explicit, permissioned, atomic, and audited.
- [ ] Existing links and employee non-create flows preserved.
- [ ] Full applicable test and UI evidence recorded.

---

# Duplicate employee detection after employee_tenures

## Phase D0 — Policy and baseline

- [x] **D0.1** Human approved normalization, hard/soft match, global employee-code, permission, privacy, audit, 30/actor/60s rate limit, and feature-flag default/shadow/pilot policy on 2026-11-24. Flag owner/removal date remains required before rollout.
- [x] **D0.2** Run aggregate duplicate report on isolated disposable schema; all ten counters zero on empty-schema baseline. No PII output/artifact. Populated-fixture/target prevalence not measured.

### Checkpoint D-A

- [x] Human approved identity and code policy before schema/API work.
- [ ] Decide/provision populated disposable fixture if data-prevalence report is required; current schema-only baseline is not prevalence evidence.

## Phase D1 — Lookup foundation

- [x] **D1.1** Add reversible nullable phone/national-ID HMAC lookup columns and non-unique partial indexes (`20261125000000_employee_identity_matching`, `phases/hr_core/up.sql`, schema contracts).
- [x] **D1.2** Add bounded idempotent backfill/reconciliation (`internal/domain/identity`, `config.IdentityLookupHMACSecret`, `repository/employee_identity_backfill.go`); fail closed without secret; block unique indexes on unresolved collisions.

### Checkpoint D-B

- [x] Migration forward/down (numeric + fresh phased) and backfill dry-run/first-run/rerun/collision/secret-missing integration tests pass.
- [x] No raw PII, secret, or lookup hash in reports/logs/artifacts.

## Phase D2 — Match API

- [x] **D2.1** Add `POST /api/v1/employees/match` with `employees:identity:match`, exact hard matching, soft candidates, redacted response, audit, and rate limit.
- [x] **D2.2** Add API/repository/OpenAPI tests for auth, validation, hard/soft/none, redaction, and rate limit.

## Phase D3 — Atomic write paths

- [x] **D3.1** Harden create-new: employee + profile + first tenure + employment in one transaction; recheck identity/code under lock.
- [x] **D3.2** Add `POST /api/v1/employees/{employee_id}/tenures`; lock/revalidate, keep employee identity/code, insert tenure only.
- [x] **D3.3** Add integration tests for rollback, duplicate/race, stale candidate, overlap, terminated reuse, and active rejection.

### Checkpoint D-C

- [x] New person creates one employee and first tenure.
- [x] Existing person creates tenure only.
- [x] ESS/attendance/reports resolve correct identity.

## Phase D4 — UX integration

- [x] **D4.1** Add phone/DOB/national-ID fields and debounced preflight to `/employees/new`.
- [x] **D4.2** Implement explicit hard reuse/create and soft review states; never auto-reuse; keep PII out of URL/artifacts; localize/a11y.
- [x] **D4.3** Route attendance staging through same preflight; raw user ID is not identity proof.
- [x] **D4.4** Add page/component/staging tests for match states, stale/error, reuse/create, keyboard/focus, and duplicate submit.

### Checkpoint D-D

- [x] Search-before-create works from employee page and attendance staging.
- [x] Hard match cannot accidentally duplicate; soft match never auto-reuses.

## Phase D5 — Rollout and final verification

- [x] **D5.1** Feature flag `ff_employee_identity_match` defaults off (`owner: platform`, `removal_target: 2026-12-25`); pilot admin/HR only; aggregate metrics only (`employee_identity_metric`); non-destructive rollback documented and verified.
- [x] **D5.2** Validated OpenAPI/TS types, ran full `leedevkit test all </dev/null` + explicit Go DB integration gate (`scripts/_go-gates.sh --integration`), inspected `.test_logs/` per phase, and audited all five roles at `1920x1080` plus mobile `390x844` smoke.

### Final duplicate-detection checkpoint

- [x] Search existing → explicit reuse/create works.
- [x] New employee has profile + first tenure atomically.
- [x] Reuse adds tenure only.
- [x] Concurrent identity/code races are safe.
- [x] No PII leaks; rollback evidence recorded.

---

# Typed UserID Internal Boundary — task list

## Phase 1 — Foundation and authentication

- [x] **U1.1** Add minimal `ids.UserID` parse/string/UUID conversion behavior only where needed; test valid, malformed, zero, and round-trip values.
- [x] **U1.2** Migrate JWT generation and verification to `ids.UserID`; preserve UUID subject text, errors, lifetimes, and revocation key behavior.
- [x] **U1.3** Store HTTP auth context as `ids.UserID` while keeping `UserIDFromContext` UUID compatibility until handler boundaries migrate; preserve 401, actor tracing, and revocation behavior.

### Checkpoint A

- [ ] Auth and middleware focused tests pass.
- [ ] No handler receives raw UUID from `UserIDFromContext`.

## Phase 2 — Complete work-policy/payroll actor path

- [x] **U2.1** Update work-policy and payroll handler actor values to use typed context values.
- [ ] **U2.2** Update authorization interfaces/mocks and work-policy/payroll domain/repository actor parameters. `MemberContext.UserID` now uses `ids.UserID`; API `Authorizer` interface remains UUID-compatible pending full mock/caller migration.
- [x] **U2.3** Keep actor IDs typed through work-policy/payroll repository calls; existing SQL adapters retain explicit UUID boundaries.
- [x] **U2.4** Existing API/repository tests compile and focused API tests pass; full repository run remains blocked by pre-existing `work policy is missing` failures.

### Checkpoint B

- [ ] HTTP-to-SQL work-policy/payroll actor path compiles and tests pass.
- [ ] JSON and DB UUID contracts remain unchanged.

## Phase 3 — Remaining authenticated-user consumers

- [x] **U3.1** Migrate bounded authenticated actor path for attendance adjustments; full Authorizer caller migration remains pending.
- [ ] **U3.2** Leave DTOs, path IDs, unrelated IDs, map keys, SQL locals, and infrastructure storage fields unchanged unless boundary analysis proves otherwise.
- [ ] **U3.3** Classify remaining raw user UUID uses and remove accidental semantic mixing.

### Checkpoint C

- [ ] Remaining raw user UUIDs have documented transport/SQL/infrastructure reasons.
- [ ] No broad UUID replacement or unrelated worktree change appears.

## Phase 4 — Verification

- [ ] **U4.1** Run `leedevkit test api --unit-only` for focused iteration.
- [ ] **U4.2** Run `leedevkit test api` with integration checks.
- [ ] **U4.3** Run `leedevkit test all` when shared backend/API behavior is affected.
- [ ] **U4.4** Inspect `.test_logs/` per phase; report pass/fail/skip/warnings and remaining risks.
- [ ] **U4.5** Confirm unrelated worktree paths remain preserved and unstaged.

### Final checkpoint

- [ ] `ids.UserID` protects internal authenticated-user boundaries.
- [ ] JWT, HTTP, JSON, PostgreSQL, authorization, audit, and revocation contracts remain compatible.
- [ ] Negative, validation, persistence, and regression evidence recorded.

---

# `/shifts/new` HR UX — actionable checklist

## Phase 0 — Baseline

- [ ] Capture `git status --short`; preserve unrelated worktree changes.
- [ ] Run `leedevkit --help` and `leedevkit test --help`.
- [ ] Confirm inline interval payload and frontend-only scope.

## Phase 1 — Metrics

- [ ] Reuse `getShiftCardMetrics` for all-period aggregation.
- [ ] Add expected-punch summary without duplicating existing arithmetic.
- [ ] Test normal, split, duration/fixed break, overnight, midnight break, empty/incomplete drafts.

## Phase 2 — Hook contract

- [ ] Preserve default/add/remove/edit hydration/overnight behavior.
- [ ] Test all intervals serialize with HH:MM:SS.
- [ ] Test duration mode sends null clock fields.
- [ ] Test fixed mode sends both clock fields and rejects incomplete values.
- [ ] Checkpoint: focused hook tests + typecheck.

## Phase 3 — Editor UX

- [ ] Rename visible interval copy to `Khoảng làm việc` and locale equivalents.
- [ ] Hide optional interval name in normal flow; expose accessible advanced control.
- [ ] Explain one normal period and when to add split period.
- [ ] Replace ambiguous fixed-break toggle with duration/fixed-time choice.
- [ ] Add labels, helper text, inline validation, keyboard/a11y coverage.

## Phase 4 — Preview

- [ ] Remove first-period-only preview calculation.
- [ ] Show presence, break, net work, expected punches.
- [ ] Test split/overnight/empty summaries and preserve timeline behavior.
- [ ] Checkpoint: component tests + 1920×1080 visual verification.

## Phase 5 — i18n and page regression

- [ ] Add matching keys to en/vi/zh `attendance.json`.
- [ ] Remove new hardcoded labels/placeholders.
- [ ] Preserve save/cancel, dirty blocker, edit, history, loading/error behavior.
- [ ] Run locale parity, translation usage, typecheck, lint, and build.

## Phase 6 — E2E and full verification

- [ ] Extend `/shifts/new` E2E: basic, split, duration break, fixed break, overnight, payload, cancel/dirty.
- [ ] Read `docs/dev-accounts.md`; use least-privileged documented account.
- [ ] Create route × role acceptance matrix before browser testing.
- [ ] Announce/use 1920×1080 viewport; capture console/network evidence without PII/secrets.
- [ ] Run focused E2E through project wrapper.
- [ ] Run applicable full web/integration suite.
- [ ] Inspect `.test_logs/`; record pass/fail/skip/warnings and remaining risks.
- [ ] Final checkpoint: unrelated worktree changes preserved; no backend/schema changes.

---

# HRM break capture and credit lifecycle — task list

## Phase 0 — Contract and baseline

- [ ] Verify actual latest migration, schema markers, UUID/FK conventions, current generated contracts, and all time-entry scan sites.
- [ ] Freeze explicit `break_punch_mode` and `break_credit_mode`; remove ambiguous legacy semantics in same cutover.
- [ ] Record required-mode rule: fixed break boundaries only; required + automatic deduction rejected.

## Phase 1 — Schema and resolved policy

- [x] Add `break_punch_mode` and `break_credit_mode` to shift intervals and future `work_segments.breaks_snapshot` values.
- [x] Add child `time_entry_breaks`, action idempotency storage, unique/open-state indexes, and rollback migration.
- [x] Add scheduled/actual/deducted/net/provisional/exception fields to daily summaries and closure snapshots.
- [ ] Add API/generated type round-trip and migration invariant tests.

## Phase 2 — Transactional actions

- [x] Add explicit ESS action/state endpoints: `work_in`, `work_out`, `break_start`, `break_end`.
- [x] Replace implicit toggle behavior; malformed/missing action returns validation error.
- [x] Implement employment/open-entry locking, request hash replay/conflict, duplicate protection, and audit evidence.
- [x] Implement state machine, system-implied work-out break close, and blocking missing-break exception.

## Phase 3 — Calculation and summaries

- [ ] Implement one pure calculation path for scheduled overlap, paid break, and actual required break.
- [ ] Keep time-entry duration gross; recompute daily summary deterministically without double deduction.
- [ ] Handle overnight business date/timezone and split interval ownership.

## Phase 4 — Reports, payroll, closure

- [ ] Make reports/payroll read daily summary net fields only.
- [ ] Pre-aggregate punch display data; guarantee one report row per employment/business date.
- [ ] Extend closure locking/snapshot and block open/provisional break exceptions.
- [ ] Update Go/TS/docs report contracts and consumer tests.

## Phase 5 — Frontend rollout

- [x] Add explicit capture/credit controls to shift editor and payload.
- [x] Add ESS state/action UI, timers, invalid-action disabling, idempotency key, and exception state.
- [ ] Update en/vi/zh translations and accessibility tests.
- [ ] Enable `required` per shift after shadow comparison; default new policies to `none`.

## Verification

- [ ] Run focused API/web tests through wrappers.
- [ ] Run migration up/down and invariant queries on disposable DB.
- [ ] Run `leedevkit test api </dev/null`, `leedevkit test web </dev/null`, then `leedevkit test all </dev/null`.
- [ ] Inspect `.test_logs/`; preserve unrelated worktree changes and avoid `.leedevkit/`.

---

# LeeDevKit compatibility optimization — LDK

**Status:** Local LDK-1..7 verification complete, including full Go/web suite and uncached API regression. LDK-3.3, Checkpoint B and final overall checkpoint remain pending authorized remote CI evidence; S-1 remains separate/unresolved.

**Date:** 2026-12-05

**Plan:** matching LDK section in `tasks/plan.md`.

## Baseline and planning

- [x] **LDK-0.1** Record audit evidence: LeeDevKit 0.22.0; full suite exit 0; Go unit 1,073 / integration 1,184; web unit 2,922; E2E 59 pass / 17 skip; lint 317 warnings / 0 errors.
- [x] **LDK-0.2** Append namespaced plan/checklist, preserve unrelated unfinished work and existing checkbox states.
- [x] **LDK-0.3** Define dependencies, acceptance, verification, rule IDs, no-deploy/no-devkit-edit/no-volume-delete boundaries.

## Go gate path

- [x] **LDK-1.1** Reuse container-local lint chain through scoped manifest gate; no nested Compose or `[quality.go]` default replacement.
- [x] **LDK-1.2** Enable race unit verification with accurate JSON/counts/exit status; preserve supported flags or reject explicitly.
- [x] **LDK-1.3** Preserve disposable `int-api` migration setup and coverage; remove unsafe integration wrapper side effects when superseded.
- [x] **LDK-2.1** Move seeded violations into disposable fixtures; never seed user checkout.
- [x] **LDK-2.2** Assert correct diagnostic and exit per violation; infrastructure/tool/ref failures must not count as detection.
- [x] **Checkpoint A** Review gate parity, structured output, integration safety, and regression evidence. U1000 blocker removed after user requested continuation; all checks below passed.

## CI paths

- [x] **LDK-3.1** Provision reviewed CLI 0.22.0 on ephemeral runner PATH with verified official artifact/integrity; isolated installation and corrupted-download rejection verified locally.
- [x] **LDK-3.2** Replace absent launcher and nonexistent Go test stage in PR/manual CI; use `.compose/go/Dockerfile`. Workflow/config changes verified locally; remote Actions execution remains pending.
- [ ] **LDK-3.3** Apply common gates, proper Git base/history, input/filter/timeout validation, integration execution, and failure logs.
- [x] **LDK-4.1** Reuse verified CLI/image/check contract in release workflow; replace stale infra target with Compose validation. Equivalent release verification executed locally and passed; remote Actions remains pending.
- [x] **LDK-4.2** Verify release dependency graph without dispatching push/deploy jobs; parsed production jobs exactly match HEAD, preserving dependencies, environments and secret references.

## Isolation and documentation

- [x] **LDK-5.1** Keep/document exclusive cache lock and shared frontend writable paths; no external-cache-only concurrency change. Parsed Compose unchanged; no-test-exec concurrency limitation documented.
- [x] **LDK-5.2** Validate Compose, expected overlap blocking and successful sequential run. Dev volume configuration unchanged/no dev access; no destructive cleanup. Cache contents not byte-compared.
- [ ] **Checkpoint B** Pin/CI contract and serial isolation verified; production jobs not triggered.
- [x] **LDK-6.1** Align AGENTS/README/AI context with supported CLI and harness discovery; privacy/account/five-role audit block byte-identical to HEAD; separate policy review approved.
- [x] **LDK-6.2** Document actual gate coverage, mock-backed browser boundary, 6+6+5 viewport skips/317 warnings, and unresolved dev Compose merge limitation; no runtime compatibility claim.

## Final verification

- [x] **LDK-7.1** Run focused checks and isolated seeded-negative regression; fixture, seven CI contracts, actual format/vet/staticcheck/race seeds, shell checks, Compose/OpenAPI and generated TypeScript comparison passed.
- [x] **LDK-7.2** Run `leedevkit test all --json --quiet` without skip flags; exit 0/full_regression true/three phases pass, 410.60s. Go cache reuse disclosed; separate uncached complete API suite also passed, 85.93s.
- [x] **LDK-7.3** Report actual race/security/generated/integration evidence, 6+6+5 viewport E2E skips, warnings and timing; 1,073 unit/1,184 integration fresh passes across 31 uncached packages per phase.
- [x] **LDK-7.4** Verify scoped diff and bounded secret-pattern/artifact checks; list unexecuted CI/deploy/dev checks and unresolved S-1. No whole-repository secret audit or remote-CI pass claimed.
- [ ] **Final checkpoint** Required verification complete; no false-green, secret exposure, unauthorized publication, external devkit edit, or volume deletion.

## Separately controlled follow-up

- [ ] **S-1.1** Owner-controlled credential rotation/revocation if active; no remote validity probe, token disclosure, or Git history rewrite.
- [x] **S-1.2** Removed tracked credential literal via fail-closed environment launcher; supported native substitution and missing/empty/malformed-secret refusal verified offline. No real credential migration or live connection; owner rotation remains S-1.1.
- [ ] **S-1.3** Verify installer-supported immutable addon ref before pinning; lock SHA alone is not reproducibility evidence.

No implementation task is complete merely because planning or prior baseline verification passed.

### LDK-1 initial checkpoint evidence — 2026-12-05

Historical blocked run; continuation below supersedes its unresolved-blocker status.

- Scoped lint/unit commands and safe compatibility delegation implemented; acceptance remains unchecked pending regression and baseline disposition.
- `bash scripts/tests/test_go_gate_contract.sh`, ShellCheck, and diff whitespace checks passed. Fixture verifies command/ref/format/staticcheck failure propagation, untracked-source scan, delegation, and early unsupported-flag rejection; real seeded LDK-2 checks remain pending.
- Focused container lint failed as required: `primaryShiftInterval` unused (U1000), `apiserver/internal/repository/schedules.go:74`; log `.test_logs/infra-1822397823/go-linting.log:35`.
- Full regression finished **failed**, exit 1, `full_regression: false`: Unit/Integration passed; Go lint failed on same U1000 (`.test_logs/infra-1175604665/go-linting.log:35`). Race unit 1,073; DB integration 1,184; web unit 2,922; E2E 59 pass/17 skip. Web lint/typecheck/i18n did not rerun because Go lint short-circuited that phase.
- No application source changed; no suppression added. Later gates/tasks remain blocked. CLI custom-unit `--pattern` rejection verified, exit 2. Full gate chain is not yet green; LDK-1 remains incomplete.

### LDK-1/LDK-2 continuation — 2026-12-05

- Removed seven-line unused helper after definition-only search, following user continuation request. Focused complete Go lint passed exit 0; `.test_logs/infra-3753503298/go-linting.log`. No vulnerabilities reported. SQLC gate not applicable without module config.
- Latest isolated real-tool verifier passed clean TestValue before/after all format/vet/staticcheck/race seeds. Unexpected-argument rejection passed. ShellCheck and fixture contract passed; read-only review found no verified issue.
- Full `leedevkit test all --json --quiet` passed exit 0, `full_regression: true`, three phases passed in 433.65s. Race unit 1,073; DB integration 1,184; web unit 2,922; E2E 59 pass/17 viewport-applicability skips. Web lint: 317 warnings/0 errors; typecheck and i18n passed.
- Evidence: `.test_logs/infra-3895501542/go-unit-tests.log`, `infra-3953970655/go-integration-tests.log`, `infra-3508498604/web-integration-tests.log`, `infra-883210019/go-linting.log`, `infra-1355185701/web-linting.log` under `.test_logs/`.
- API `leedevkit exec apiserver -- go build -o /tmp/leeattend-gate-build .` passed. Compose validation and diff whitespace checks passed. Checkpoint A complete. CI/token/devkit sources unchanged at that checkpoint; no commit/push/deploy.

### LDK-3 local execution — 2026-12-05

- PR/manual workflows use new pinned installer action. Official archive digest verified; actual isolated install reports 0.22.0 and expected targets. Global CLI unchanged.
- Manual runs one job with locally loaded/cacheable correct test images; target/timeout validated; unsupported filter rejected. PR uses common lint/race/integration and seeded checks; logs uploaded with `always()`.
- Five hermetic CI-contract tests pass: workflow structure/shell syntax, input mapping/rejection, failure and timeout propagation, integration args, corrupt-archive fail-closed behavior. Installer ShellCheck, YAML parse, Compose validation and diff whitespace pass. Read-only review found no verified issue.
- Actual pinned-release `leedevkit test all --build --json --quiet` passed exit 0, `full_regression: true`, all 3 phases passed in 421.60s. Race unit 1,073; DB integration 1,184; web unit 2,922; E2E 59 pass/17 skips. Go lint/vulnerability/module checks passed; web lint 317 warnings/0 errors, typecheck and locale parity passed. Final five CI contract tests and installer/manual ShellCheck passed.
- Remote Actions/cache/image-action behavior not verified; actionlint unavailable; no push/dispatch/deploy. LDK-3.3 acceptance remains unchecked pending authorized remote run; release workflow was untouched at that checkpoint.

### LDK-4 local execution — 2026-12-05

- Release verification uses pinned setup, correct test images, Compose validation and one full-suite run with report/log capture. Removed stale prebuild/infra/duplicate lint paths; full suite still runs i18n.
- Production job definitions compared as parsed JSON against HEAD: no changes to publish/deploy jobs, dependencies, environment approvals or secret references.
- Seven CI contract tests passed, including failure propagation through tee and dependency invariants. ShellCheck, YAML parse, Compose validation, diff checks and read-only review passed.
- Exact release verification shell executed locally with pinned CLI: exit 0, `full_regression: true`, 411.09s. Race unit 1,073; DB integration 1,184; web unit 2,922; E2E 59 pass/17 viewport skips; web lint 317 warnings/0 errors; typecheck/i18n/security/module checks passed. Report `.test_logs/release-report.json`.
- No release dispatch, image publication, deploy, token change, commit or push. Remote Actions remains unverified; LDK-5 next.

### LDK-5 isolation verification — 2026-12-05

- Added comments and operating guidance only; parsed test Compose exactly matches HEAD. Production/dev configuration and persistent volume definitions unchanged.
- Compose validation passed. Owning full suite started; overlapping API contender refused with exit 2 and shared Bun-cache lock diagnostic. Expected refusal is not suite success.
- Owning full suite passed exit 0, `full_regression: true`, 407.93s; sequential full API suite then passed exit 0, `full_regression: true`, 71.30s (1,073 race unit/1,184 integration). Lock released and caches successfully reused. Details/log paths in `tasks/compose-dependency-audit.md`.
- No pruning/down -v, ownership changes, dev commands or external-cache bypass. Cache contents not byte-compared; no live dev-data audit claimed. LDK-5 verified locally; Checkpoint B still waits for remote CI evidence.

### LDK-6 context verification — 2026-12-05

- Updated only AGENTS/README/AI context plus these LDK task records. Harness discovery replaces unavailable tool names and fixed-question/persona rituals; scoped cleanup and authorization remain explicit. No global rulebook sync or external DevKit edit.
- Separate policy review approved proposed safeguards before AGENTS edits and approved final wording. Hermetic Python assertions confirmed development-account/privacy/five-role/matrix/role-reset block byte-identical to HEAD, required role names present, stale tool mandates removed and local Markdown link paths valid. Evidence: `/tmp/ldk6-doc-check.log:27`; command exit 0. CLI help/targets and installed dev/pattern source read; diff whitespace passed.
- Documented actual race/lint/integration/generated coverage, mock-backed browser/API/WebSocket boundary, 17 viewport-applicability skips (6+6+5), and observed 317 warnings without exemption. Source/log review did not run new tests; prior baseline explicitly dated.
- Dev CLI root+standalone merge mismatch remains unverified; no dev up/restart/migrate, browser audit, remote Actions, publish/deploy, credential change, commit or push. Docs-only slice changes no runtime behavior, so no new application suite run here; LDK-7 full regression and seeded checks remain pending. Checkpoint B still requires authorized remote CI evidence.

### LDK-7 final verification — 2026-12-05

- `bash scripts/tests/test_go_gate_contract.sh` passed; actual `bash scripts/verify-go-gates.sh` passed clean fixture before/after diagnostic-matched format/vet/staticcheck/race seeds (`/tmp/ldk7-seeded.log:28-33`). No fixture created in checkout.
- Seven CI contracts passed (`/tmp/ldk7-ci-contract.log:29-31`); ShellCheck/bash syntax on gate scripts, installer/manual shell blocks, Compose validation (`/tmp/ldk7-compose.log:1`) and whitespace checks passed. Production publish/deploy parsed jobs match HEAD; original pre-LDK task content preserved byte-for-byte.
- OpenAPI runtime-route contract passed, 419 routes/308 paths (`/tmp/ldk7-openapi.log:27`). Installed openapi-typescript 7.13.0 generated into an owned temporary directory inside the web runner; byte comparison to tracked generated TypeScript passed (`/tmp/ldk7-generated.log:16`). SQLC config absent, no SQLC freshness claim.
- Final independent read-only gate/CI review found no actionable verified defect. Bounded credential-pattern scan covered added diff and four new files without displaying values; no match. Not a whole-repository secret/PII audit; S-1 unresolved. Production/dev Compose, dependency manifests and generated source remain unchanged; no seeds/reports/credentials added to Git.
- Final `leedevkit test all --json --quiet` passed exit 0, full_regression true, all three required phases passed/zero blocked or skipped in 410.60s; report `/tmp/ldk7-full.json`, empty stderr `/tmp/ldk7-full.stderr`. Go events: 1,073 unit/1,184 integration passed with no fail/skip, but all 31 package summaries per Go phase were cached. Web 2,922 unit pass, E2E 59 pass/17 viewport skips; web lint 317 warnings/0 errors, tsc/i18n passed. Go lint reports 286 existing complexity findings (218 cyclop/28 funlen/40 gocognit), required new-findings scan 0 issues; govulncheck none, modules verified.
- Full logs: `.test_logs/infra-1392658769/go-unit-tests.log`, `infra-64087337/go-integration-tests.log`, `infra-3036409960/web-unit-tests.log`, `infra-1765478809/web-integration-tests.log`, `infra-3116822028/go-linting.log`, `infra-653766114/web-linting.log` under `.test_logs/`. Go cache reuse is not represented as fresh execution: after full run finished, `leedevkit exec apiserver -- go clean -testcache` invalidated test-result cache only (no module/build cache or volume deletion), followed by serial complete `leedevkit test api --json --quiet`; passed exit 0/full_regression true/all 3 phases passed in 85.93s, `/tmp/ldk7-fresh-api.json`, empty stderr. Fresh logs `.test_logs/infra-521204285/go-unit-tests.log` and `.test_logs/infra-3217174560/go-integration-tests.log`: 1,073/1,184 pass, no fail/skip, all 31 packages per phase uncached. Fresh lint `.test_logs/infra-1566506721/go-linting.log`: new findings 0, vulnerability none, modules verified.
- Final scope/whitespace checks passed: 14 modified tracked files and four new files, all approved paths; no staged files. Runtime reports ignored/untracked by Git. No concurrent workspace/cache writer, remote Actions, dev lifecycle, release dispatch, publish/deploy, credential rotation, commit or push. Local verification complete; remote CI/action/cache behavior, dev root+standalone merge compatibility and S-1 still unresolved. Actionlint unavailable; no browser role audit because UI unchanged. Overall final checkpoint remains unchecked, not fully certified.

### S-1.2 secret delivery — 2026-12-05

- Approved separate launcher/config plan before edits. Read rules: configuration safety, privacy/data handling, scoped governance, supply-chain inputs. Removed only kanban-ai credential-bearing header argv from `.mcp.json`; other MCP entries and endpoint compared in memory against HEAD, unchanged. No raw config diff/old credential output, private credential copy, settings/permissions change or token validity probe.
- Added `scripts/_kanban-mcp.sh`: validates exactly one HTTPS endpoint and nonempty Bearer-token grammar before npx, uses inherited `KANBAN_AI_TOKEN` and literal header placeholder, pins top-level mcp-remote 0.17.4. Config uses harness-provided `CLAUDE_PROJECT_DIR`; missing project directory fails closed, non-root cwd works. No claim of transitive reproducibility or process-level env secrecy.
- Added offline fake-npx contract, RED before wrapper then PASS: missing/empty/whitespace/CRLF/malformed/unresolved token, bad argument count and HTTP rejected before launcher; dummy token inherited, exact argv pinned/placeholder-only, stdout/stderr token-free. ShellCheck and bash syntax passed after narrow intentional-expansion annotations. One initial validation command displayed ShellCheck findings before corrections; final checks clean.
- Config dispatch contract passed in hermetic Python (`/tmp/s1-config-contract.log:27`), including non-root cwd and missing secret. Exact installed 0.17.4 substitution function copied only into isolated Node vm (no module import/transport), dummy missing/empty/present behavior and function-log secrecy passed (`/tmp/s1-interpolation.log:14`). Native missing-variable behavior is fail-open; wrapper enforces refusal first.
- No application runtime changed, so no repeat Go/web suite: offline launcher contract is relevant behavior check, not live MCP transport/auth evidence. No reconnect, remote CI, dev lifecycle, deploy, rotation/revocation, Git history rewrite, commit/push or volume cleanup. Operator must supply new token through harness environment; removing config literal neither revokes old credential nor erases Git history. S-1.1 remains owner-pending; S-1.3 remains blocked by unverified immutable ref and installer branch/tag-only clone semantics. Final independent read-only security review found no actionable introduced defect; final offline contract/ShellCheck/bash syntax/whitespace checks passed. No full transport secrecy claim.

### LDK-D1 dev configuration investigation — 2026-12-05

- [x] Reproduce CLI root+dev Compose merge safely with committed example env and whitelist-only sanitized output. Wrong workspace/build/Caddy roots and inherited production TLS/license mounts confirmed; clean-env merged config exit 1 while standalone exit 0.
- [x] Document that existing Compose validator checks standalone dev only and still passes; do not represent that as CLI compatibility. Evidence/commands in `tasks/compose-dependency-audit.md` LDK-D1; updated `docs/ai-context.md`.
- [x] Choose and approve separately scoped standalone dev wrapper (LDK-D2 below). No production/dev Compose/global tool edit, service start/restart, migration or data access performed.
- Remote CI publication/dispatch, owner token rotation and immutable addon ref remain open. Current MCP connection diagnostic is not used as proof of missing token or successful fail-closed behavior; no reconnection/probe attempted. Docs-only investigation: no new application regression run, no commit/push/deploy.

### LDK-D2 standalone dev wrapper — 2026-12-05

- [x] Approved minimal wrapper plan; added `scripts/dev-compose.sh`, explicit confirmed dev project, sole absolute dev file, no automatic env file/manual profile, strict commands/services/arguments, provider failure propagation. No lifecycle operation automatically invoked.
- [x] Offline `scripts/tests/test_dev_contract.sh` RED before wrapper then GREEN; ShellCheck/bash syntax/whitespace pass. Review identified fixture assertion gaps; strengthened complete ordered argv, actual unset-profile assertion and Docker plugin fallback/exit propagation. Isolated fixture PATH to exclude real host providers during fallback checks; final follow-up review found no remaining actionable defect.
- [x] Real quiet config parser exit 0 with clean env and fixture project, no stdout/stderr; production/dev Compose unchanged. Evidence and migration/volume warning in Compose audit LDK-D2, README and AI context.
- [ ] Runtime service readiness, migration and existing volume reuse: not executed, requires separate operator authorization/project confirmation. Wrapper `up` can trigger migration/account seed. No Go/web suite repeated: only wrapper/provider contract changed. Remote CI, rotation and addon ref remain pending; no commit/push/deploy or volume deletion.
