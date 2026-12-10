# Remove obsolete SaaS workspace surfaces

> Historical workspace-cleanup scope. Redis preservation/transport descriptions below are superseded by [PostgreSQL runtime state](../docs/decisions/0006-postgres-runtime-state.md); they do not require Redis in the current runtime.

## Context

LeeAttend now uses one implicit organization, not SaaS workspaces. Active schema/runtime already preserve `organization_settings` and valid employer/department/employment scopes. Cleanup must remove stale workspace/tenant selectors, docs, tooling, and contradictory contracts without deleting required async infrastructure.

## Scope

Remove:

- Active workspace/tenant selectors, routes, claims, headers, browser state, SQL predicates, and compatibility aliases.
- Stale tenant migration/tooling/config references.
- Contradictory workspace language in infrastructure job contracts.
- Stale Rust/distributed-worker documentation that does not describe current Go runtime.
- Misleading UI/docs wording such as workspace selection and old `/api/v1/workspaces/:id/...` routes.

Preserve:

- Singleton `organization_settings` and organization/employer/department/employment authorization/config scopes.
- PostgreSQL `outbox_jobs`, lease/fencing, retry/dead-letter behavior, and `ScheduleOfficeWorker`.
- PostgreSQL auth versions, session revocation and atomic security buckets, fenced import producers/consumers, and synchronous report exports.
- Worker monitor, heartbeats, durable job ledger, idempotency, and negative tests proving workspace rejection/non-exposure.
- Historical ADRs, migration evidence, fixtures, and tracked backups unless separately approved for deletion.

## Dependency graph

```text
ADR-013 / ADR-0005 + schema contract
  -> single-org schema/bootstrap truth
  -> active API, RBAC, repository SQL, frontend

schedule lifecycle
  -> PostgreSQL outbox_jobs
  -> ScheduleOfficeWorker
  -> schedule publication/evidence

report APIs
  -> synchronous XLSX response

import APIs
  -> encrypted replay reference + PostgreSQL outbox/ledger
  -> fenced import worker + committed checkpoints

PostgreSQL typed runtime state
  -> auth versions/reset verifiers/security buckets
  -> durable jobs and expiring worker heartbeats
```

## Vertical tasks

### T0 — Inventory and baseline

- Capture current git status; preserve existing user changes.
- Run `leedevkit --help` and `leedevkit test --help`.
- Inventory tracked active, historical, generated, and untracked workspace references.
- Classify each match: remove, rewrite, preserve valid scope, preserve historical, or ignore technical `/workspace` mounts/WebSocket `ws`.

Acceptance: inventory complete; durable async infrastructure is not marked removable merely because workspaces are gone. Retired transport is governed by ADR-0006, not this preservation rule.

Checkpoint: review classification before edits.

### T1 — Contract and schema truth

- Verify `apiserver/migrations/testdata/schema_contract.sql` and baseline catalog already reject workspace objects.
- Verify `infra_job_records`/`infra_job_events` are workspace-free.
- Update `docs/decisions/ADR-018-infrastructure-job-truth-and-reconciliation.md` to remove workspace ID and tenant-scoped requirements while preserving durable PostgreSQL ledger, leases, retries, reconciliation, idempotency, and fencing.
- Do not alter schema or queue behavior in this slice.

Acceptance: schema catalog unchanged; docs match singleton organization architecture.

### T2 — Active runtime/API cleanup

- Search Go routes, DTOs, auth claims, middleware, browser state, and repository SQL.
- Remove confirmed client-selectable workspace scope only.
- Preserve flat `/api/v1/...` routes, organization bootstrap, valid business scopes, fail-closed authorization, and old-route rejection tests.
- Re-check report worker path before touching it; graph data may be stale.

Acceptance: no active client workspace selector/header/query/JWT/storage contract; canonical routes and authorization remain intact.

### T3 — Queue boundary decision

- Prove call sites for `apiserver/internal/queue.Worker`.
- Remove it only if repository/build/CI checks prove no runtime or external contract depends on it; update tests/docs together.
- Preserve current `outbox.go`, `ScheduleOfficeWorker`, import workers and monitor contracts.
- The old transport preservation requirement was superseded by ADR-0006; do not restore removed clients, keys or report workers.

Acceptance: no dead generic queue code, or explicit evidence explains why it remains.

### T4 — Documentation and config cleanup

- Rewrite `docs/operations/background-worker-runner.md` to current Go/PostgreSQL behavior, or clearly mark obsolete material historical.
- Update `docs/features/ot-claim-workflow.md` to flat routes.
- Replace workspace-configured timezone wording in `docs/features/time-tracking-refactor-phase-1.md` with organization settings.
- Remove obsolete `.coveragerc` path only after proving migration script is absent/unused.
- Update `scripts/security_audit.sh` only after active-path inventory; retain auth, revocation, sensitive-log, and forbidden-selector checks.
- Keep historical migration Rust/workspace fixtures and tracked tenant backups unless separately approved.

Acceptance: active docs/tooling do not instruct workspace or obsolete Rust architecture; historical records remain clearly historical.

### T5 — Generated artifacts and frontend wording

- Remove misleading selectable/create workspace UI copy while preserving organization-wide semantics.
- Do not hand-edit generated route cache; remove/regenerate tracked `.tanstack/tmp` only after reference/build proof.
- Preserve negative tests and accessibility/i18n behavior.

Acceptance: no active UI workspace selector flow; generated output matches source.

### T6 — Verification

Run focused checks, then full gates:

- Schema/migration contract and disposable DB checks.
- Outbox claim/lease/retry/dead-letter/fencing tests.
- Schedule worker tests.
- Synchronous report, PostgreSQL import recovery, auth revocation, login limiter and rate-limit tests.
- Monitor tests and security audit.
- Active-source grep with documented allowlist.
- `leedevkit test api`
- `leedevkit test all`

Inspect per-phase logs. Do not rely on trailing green summary.

## Test impact matrix

| Dimension | Required protection |
|---|---|
| Changed behavior | Workspace selectors/routes disappear; flat routes and singleton organization remain usable. |
| Existing behavior | RBAC, organization config, schedule publication, report export, PostgreSQL auth services remain. |
| Boundaries | Old route, forged selector, stale DB, duplicate org row, valid scoped config. |
| State | Fresh DB, stale/partial markers, active/expired lease, completed/dead-letter job. |
| Failures | PostgreSQL unavailability, worker failure, lease loss, retry exhaustion, migration failure. |
| Security | No client scope selection; fail-closed; no PII/secrets in job docs/payloads/logs. |
| Compatibility | Historical evidence preserved; active consumers updated together; no old-schema upgrade assumed. |
| Operations | Heartbeats, monitor freshness, queue recovery, migration recovery messages. |

## Non-goals

- Do not remove current PostgreSQL outbox, schedule/import worker semantics, retries, leases, heartbeats or dead-letter handling. This does not preserve retired report delivery.
- Do not remove organization/employer/department/employment scope.
- Do not rewrite Git history or silently delete backups/historical fixtures.
- Do not modify `.leedevkit/`.

---

# Implementation Plan: Employee Create Page and User-Side Linking

## Context

Current employee creation opens `EmployeeFormModal` from `/employees`. Form also loads organization members and sends `user_id`, mixing HR master data with account identity. Current backend create contract does not support `user_id`; update supports link/unlink from employee API. This creates a misleading UI and contract drift.

Target: dedicated `/employees/new` page for HR employee creation, one page without wizard or user selector. Account linking becomes User/Member-side lifecycle. Existing employee links remain intact; no mass unlink. Non-create dialogs remain dialogs.

Existing `modal-forms-to-pages-plan.md` excludes employee work. This plan adds employee scope only; do not silently expand to contracts, leave, or attendance-adjustment migrations.

## Locked architecture decisions

- **Create UX:** `/employees/new`, one responsive page, no modal, no wizard, no draft persistence in first slice.
- **Employee form data:** name, employee number, hire date, employer, location, department where supported, active state. No organization-member query or `user_id` field.
- **Account lifecycle:** Employee page shows linked-account status read-only. Link/unlink starts from Users/Members UI.
- **Server boundary:** Remove identity-link mutation from employee create/update contract. Add member-scoped link/unlink API with explicit `members:employee:link` permission, organization-scope validation, conflict handling, transaction, and audit evidence.
- **Conflict policy:** No force-transfer endpoint in first release. If employee or user already has another link, return `409`; operator explicitly unlinks old association, then links new one. This prevents silent account theft and keeps audit history clear.
- **Compatibility:** Preserve existing `employees.user_id` values and read responses. Never unlink existing accounts during migration. Existing clients sending removed mutation fields receive validation failure; current frontend is migrated in same release. Keep terminate, rehire, transfer, import, and detail-drawer dialogs unchanged.
- **Authorization:** Client route guards improve UX only. API remains authoritative; fail closed. Add route × role evidence for `employee`, `team_lead`, `shift_manager`, `hr_manager`, and `admin`.
- **Lifecycle:** Employee create remains immediately `active` under current backend behavior. Do not introduce draft/pending status in this change.

## Dependency graph

```text
API contract + permission decision
  ├── employee create/update server contract and tests
  │     └── /employees/new page + form + route tests
  └── member link/unlink contract + transaction + tests
        └── Users/Members link UI + cache invalidation

Existing employee list/detail
  └── navigation to /employees/new and read-only account status

Generated OpenAPI/types + TanStack route tree
  └── frontend typecheck/build/tests
```

## Vertical task slices

### Phase 0: Baseline and contract freeze

#### Task 0 — Capture baseline and route/role matrix

**Description:** Record current tree, focused test baseline, create/edit modal call sites, generated API contract, existing member permissions, and direct-route behavior. Freeze return context and authorization expectations before code changes.

**Acceptance criteria:**
- [ ] Matrix covers `/employees`, `/employees/new`, employee detail, Members page, allowed/denied actions for all five documented roles.
- [ ] Matrix distinguishes expected redirect/403 from unexpected 404/5xx/crash/wrong navigation.
- [ ] Return context is allowlisted (`/employees` or employee detail), never arbitrary URL or PII-bearing form state.
- [ ] Decision recorded: no user selector on employee create; member-side link/unlink is separate contract.

**Verification:**
- [ ] Inspect current diff and preserve unrelated worktree changes.
- [ ] Run focused existing web employee/member tests and record result.
- [ ] Run `leedevkit --help` and `leedevkit test --help` if baseline not already recorded.

**Dependencies:** None

**Files likely touched:**
- `tasks/employee-create-route-role-matrix.md`
- Existing employee/member test files only for baseline notes

**Estimated scope:** Small

### Checkpoint A — Contract approval

- [ ] Human reviews route names, permission names, link conflict behavior, and return-context contract.
- [ ] No UI implementation starts while `user_id` ownership remains ambiguous.

#### Task 1 — Close employee identity boundary in API

**Description:** Make employee create/update HR-only. Remove `user_id` and `force_transfer` from employee mutation DTOs and generated contract, reject or safely handle stale clients according to API compatibility policy, and extract identity reassignment into the member-side service boundary. Preserve nullable `user_id` in read responses.

**Acceptance criteria:**
- [ ] Employee create payload contains no `user_id`; employee update cannot link, unlink, or force-transfer an account.
- [ ] Existing employee records and read endpoints still expose account-link status without raw email/PII leakage.
- [ ] Stale/unknown identity mutation behavior is explicit and tested; no silent dropped field.
- [ ] OpenAPI, Go DTOs, generated TypeScript types, and frontend request aliases agree.

**Verification:**
- [ ] API tests cover create/update authorization, payload decoding, and absence of identity side effects.
- [ ] Contract generation/parity and frontend typecheck pass.
- [ ] Repository tests prove existing `user_id` is unchanged by employee HR updates.

**Dependencies:** Task 0

**Files likely touched:**
- `apiserver/internal/api/employees.go`
- `apiserver/internal/repository/employees.go`
- `apiserver/internal/api/employees_test.go`
- `apiserver/openapi.yaml`
- `webdashboard/src/types/api-generated.ts` (regenerated, never hand-edited)

**Estimated scope:** Medium

### Phase 1: Employee create page

#### Task 2 — Ship `/employees/new` complete create path

**Description:** Extract create form state/mutation from `EmployeeFormModal` into a page-level form using existing `EmployeeFormInputs` or a smaller shared form component. Add TanStack route/lazy pair, back/cancel actions, loading/error states, dirty navigation blocker, inline validation, and success redirect. Remove member lookup and `user_id` payload from create.

**Acceptance criteria:**
- [ ] Add button navigates to `/employees/new`; no create modal opens.
- [ ] Direct open and refresh work for authorized users; unauthorized users fail closed.
- [ ] Required fields, duplicate-submit prevention, pending state, API error preservation, and accessible labels/focus states work.
- [ ] Successful create invalidates employee queries and returns to `/employees` with supported list context preserved.
- [ ] `enrollment_id` prefill remains supported without putting full form data or PII in URL.

**Verification:**
- [ ] Page tests cover render, validation, submit success, submit failure, pending, cancel, direct route, and dirty Stay/Leave.
- [ ] Employee list test asserts navigation rather than modal visibility.
- [ ] Run `leedevkit test web --unit-only --pattern 'employee|Employees'` during iteration.

**Dependencies:** Task 1

**Files likely touched:**
- `webdashboard/src/routes/_authenticated/_organization/employees.new.tsx`
- `webdashboard/src/routes/_authenticated/_organization/employees.new.lazy.tsx`
- `webdashboard/src/pages/employees/employee-create-page.tsx`
- `webdashboard/src/components/features/employees/employee-form-inputs.tsx`
- `webdashboard/src/pages/employees/components/employees-page-header.tsx`
- `webdashboard/src/pages/__tests__/employees-page.test.tsx`
- New page/form tests

**Estimated scope:** Large; split implementation if form extraction exceeds one focused session.

#### Task 3 — Preserve employee detail account status without mutation

**Description:** Remove account selector from employee edit/create presentation and show linked-account state read-only in employee detail. Keep current edit behavior for HR fields unless separately approved; no employee screen may call member-link mutation.

**Acceptance criteria:**
- [ ] Employee create/edit UI has no user/member combobox or link/unlink action.
- [ ] Linked/unlinked status is visible, accessible, and does not expose unauthorized email/PII.
- [ ] Existing detail drawer, terminate, rehire, transfer, and import actions remain unchanged.

**Verification:**
- [ ] Update form/detail tests to assert selector absence and read-only status.
- [ ] Search confirms no employee UI calls organization-member mutation for linking.
- [ ] Run focused employee tests.

**Dependencies:** Task 2

**Files likely touched:**
- `webdashboard/src/components/features/employees/employee-form-modal.tsx` (only if edit remains temporarily modal-backed)
- `webdashboard/src/components/features/employees/employee-form-inputs.tsx`
- `webdashboard/src/pages/employees/employee-detail-page.tsx`
- Employee overlay/form tests

**Estimated scope:** Medium

### Checkpoint B — Employee path

- [ ] `/employees/new` works by direct URL and from Add button.
- [ ] Employee create has no account-link controls or side effects.
- [ ] Existing list/detail and non-create dialogs regressions pass.
- [ ] Human reviews page UX before member-link work.

### Phase 2: User-side account linking

#### Task 4 — Add member-scoped link/unlink API

**Description:** Add explicit User/Member lifecycle endpoints: `PUT /api/v1/members/{user_id}/employee` with `{ employee_id }`, and `DELETE /api/v1/members/{user_id}/employee`. Use dedicated `members:employee:link` permission. No force-transfer in first release: any existing link returns `409`, requiring explicit unlink before relink. Candidate search/list stays bounded and organization-scoped.

**Acceptance criteria:**
- [ ] Server verifies actor, member, employee, and organization scope.
- [ ] Link, unlink, already-linked conflict, missing employee, deleted user, and cross-organization IDs have deterministic error shapes.
- [ ] Link/unlink and tenure identity update are atomic; no ignored transaction errors; concurrent reassignment cannot create two active links.
- [ ] Audit records identify actor/action without raw PII. Existing links remain untouched until explicit mutation.

**Verification:**
- [ ] API/repository integration tests cover success, 401/403, 404, 409, rollback, idempotent repeat, concurrent conflict, and cross-scope rejection.
- [ ] Database constraint/transaction evidence proves one active employee link per user and one user per employee.
- [ ] Run `leedevkit test api --unit-only` then `leedevkit test api`.

**Dependencies:** Task 1

**Files likely touched:**
- `apiserver/internal/api/organization_rbac.go` or dedicated member-link handler
- `apiserver/internal/repository/organization_rbac.go` or dedicated employee-link repository
- `apiserver/routes_organization.go`
- `apiserver/openapi.yaml`
- API/repository integration tests
- Additive migration only if current constraints cannot enforce invariant

**Estimated scope:** Large; keep contract and transaction implementation in one cohesive slice.

#### Task 5 — Add link/unlink UI on Members page

**Description:** Add member-side action to search/select an eligible employee, link, unlink, and explicitly confirm force transfer. Do not use employee page state or member mutation endpoints for hidden side effects.

**Acceptance criteria:**
- [ ] Users/Members is the only UI entry point for link/unlink.
- [ ] Current employee association, unlinked state, candidate loading/empty/error, conflict, and pending states are visible and accessible.
- [ ] Success invalidates member and employee queries; failure preserves selection and never silently steals a link.
- [ ] `members:employee:link` gates link/unlink action; unauthorized roles cannot use UI or API.

**Verification:**
- [ ] Member table/page tests cover link, unlink, conflict confirmation, API failure, and unauthorized UI.
- [ ] Contract tests assert exact endpoint/method/payload and no raw PII in logs/artifacts.
- [ ] Browser smoke checks Members page at 1920x1080 and mobile viewport after reading dev-account rules.

**Dependencies:** Task 4

**Files likely touched:**
- `webdashboard/src/pages/members-page.tsx`
- `webdashboard/src/components/members/member-table.tsx`
- `webdashboard/src/components/members/employee-link-control.tsx`
- `webdashboard/src/lib/api/organization.ts`
- `webdashboard/src/lib/api/employees.ts`
- `webdashboard/src/types/organization.ts`
- Member tests and i18n locale files

**Estimated scope:** Medium

### Checkpoint C — Identity path

- [ ] Link/unlink works only from Members UI.
- [ ] Conflict requires explicit user action; no silent reassignment.
- [ ] Self-service/attendance identity consumers still resolve linked employee correctly.
- [ ] All API negative/security tests pass.

### Phase 3: Cleanup and release verification

#### Task 6 — Remove obsolete create/link wiring

**Description:** Delete create-modal state/imports and member lookup code after exhaustive call-site search. Keep only dialogs still used for non-create actions. Update translations, tests, route tree through generator, and source plan scope.

**Acceptance criteria:**
- [ ] No Add Employee path opens `EmployeeFormModal`.
- [ ] No employee form loads organization members solely for linking.
- [ ] No dead imports, obsolete modal state, or stale `user_id` create payload remain.
- [ ] Generated route tree/types match source; no hand-edited generated artifacts.

**Verification:**
- [ ] Search `EmployeeFormModal`, `isModalOpen`, `setIsModalOpen`, `fetchOrganizationMembers`, and `user_id` call sites; every remaining hit has documented purpose.
- [ ] Run frontend lint/typecheck and focused tests.
- [ ] Run `leedevkit test web </dev/null`.

**Dependencies:** Tasks 2–5

**Files likely touched:**
- `webdashboard/src/pages/employees/components/employee-overlays.tsx`
- `webdashboard/src/pages/employees/hooks/use-employees-modals.ts`
- `webdashboard/src/pages/employees/components/employee-modals.tsx`
- `webdashboard/src/components/features/employees/employee-form-modal.tsx` (delete only after call-site proof)
- Existing plan/spec and locale files

**Estimated scope:** Medium

#### Task 7 — Full verification and route audit

**Description:** Verify API, frontend, integration, and UI behavior against project gates. Record evidence, failures, skipped checks, and remaining risks.

**Acceptance criteria:**
- [ ] Focused tests, full web target, API target, and applicable all-target gate run without unit-only substitution.
- [ ] Route × role evidence covers allowed/denied create and member-link actions, direct URL, refresh, Back/Cancel, dirty form, validation, 403/404/409/5xx, console, and network.
- [ ] Desktop-large viewport uses 1920x1080; mobile smoke covers responsive layout.
- [ ] No credentials, tokens, raw emails, phone numbers, or screenshots with PII enter logs/artifacts.

**Verification:**
- [ ] `leedevkit test web --unit-only` for iteration.
- [ ] `leedevkit test web </dev/null`.
- [ ] `leedevkit test api </dev/null`.
- [ ] `leedevkit test all </dev/null` when API/OpenAPI/DB contract changes.
- [ ] Read per-phase `.test_logs/` results; do not trust trailing green summary alone.

**Dependencies:** Task 6

**Files likely touched:**
- `tasks/employee-create-route-role-matrix.md`
- `.test_logs/` outputs (do not commit generated logs unless repository policy requires)

**Estimated scope:** Medium

### Checkpoint D — Definition of Done

- [ ] Employee create is page-based, one page, no user selector.
- [ ] User linking is user-side, explicit, permissioned, atomic, audited.
- [ ] Existing employee links and non-create flows preserved.
- [ ] Full applicable test and UI evidence recorded.

## Test impact matrix

| Dimension | Required protection |
|---|---|
| Changed behavior | Add Employee navigates to page; account linking moves to Members. |
| Existing behavior | Employee list/detail, HR edits, imports, terminate/rehire/transfer, self-service identity remain usable. |
| Inputs | Empty/trimmed fields, duplicate employee number, invalid UUID/date, absent employer/location, stale enrollment prefill, empty candidate search. |
| State | Initial, loading, dirty, pending, stale refetch, existing link, unlinked, conflict, concurrent reassignment. |
| Failures | 401, 403, 404, 409, 422, 5xx, network timeout, transaction rollback, duplicate submit. |
| Security | Cross-organization employee/user IDs, unauthorized route/API, forced transfer, PII in URL/logs/artifacts. |
| Compatibility | Existing `employees.user_id` rows, generated OpenAPI/types, old `/employees` bookmarks, current modal-only non-create actions. |
| Operations | Audit event, structured error, cache invalidation, no silent retry that can duplicate/create or relink. |

## Open questions for Checkpoint A

- Confirm exact permission name for member-side link (`members:employee:link` recommended) versus existing member-management permission.
- Confirm forced transfer policy: reject conflict always, or allow only explicit permission + confirmation.
- Confirm whether employee create should remain immediately `active` or introduce `draft/pending` status in a separate HRM lifecycle project. This plan does not add draft status.

---

# Implementation Plan: Duplicate Employee Detection After Employee Tenures

## Context

Employee creation currently accepts name, employee number, and hire date but cannot determine whether person already exists. `employee_profiles` already stores phone, date of birth, and national ID; `employee_tenures` stores historical employment periods. Current duplicate protection mostly relies on tenure date-range exclusion, so no person-level preflight exists and historical employee numbers can be reused.

Target flow: **Search existing → explicitly reuse existing employee or create new employee**. Never fuzzy-auto-merge. Reuse keeps `employee.id` and employee code, then creates new tenure/employment. Create-new creates employee/profile/first tenure atomically. No raw PII in URLs, logs, metrics, screenshots, or match responses.

## Decisions

- **Approved at checkpoint D-A (user approval, 2026-11-24) — field normalization:** name uses Unicode NFC, trims and collapses whitespace, then Unicode case-folds; punctuation remains significant. DOB parses strictly as ISO `YYYY-MM-DD`; no timezone conversion. National ID uses Unicode NFKC, trims, uppercases, and removes documented visual separators only; leading zeroes remain, and empty-after-normalization never matches. Phone must parse to E.164 with an explicit country calling code; reject extensions/ambiguous national-only input rather than infer a country. Employee code trims outer whitespace and uppercases; preserve leading zeroes, punctuation, and internal whitespace.
- **Approved hard match:** exact normalized national ID or exact E.164 phone; empty values never match; DOB alone never hard-matches. **Soft match:** normalized full name + DOB, or normalized name + partial phone; review warning only, never auto-reuse. Never fuzzy-auto-merge.
- **Approved employee-code policy:** normalized code cannot identify different employees, including across historical tenures; same employee may reuse its historical code only on non-overlapping tenures, consistent with `docs/plans/employee-tenures.md`. No `MAX()+1` allocation in V1. Existing case-sensitive overlap constraint is not sufficient for this normalized policy; enforcement design must handle normalized collisions before any uniqueness constraint is activated.
- New endpoint proposal: `POST /api/v1/employees/match`; identity PII stays in POST body, never URL/query. Reuse endpoint proposal: `POST /api/v1/employees/{employee_id}/tenures`.
- **Approved permission:** dedicated `employees:identity:match`, granted only to `admin` and `hr_manager`; API enforces org/object scope and existing PII access policy. Deny by default.
- Keep raw profile fields under existing restricted access. Lookup uses keyed HMAC over canonical field value with configured secret; never plaintext/unsalted indexes. Do not include PII, lookup hashes, or candidate identifiers in logs/metrics/audit detail. Audit actor, action, outcome tier, and aggregate candidate count only; audit write failure blocks the match response.
- **Approved rate limit:** reuse existing authenticated write limiter, 30 requests per actor per 60 seconds. Enforce bounded input/body and constant-shape responses. Do not trust caller-supplied forwarding headers as identity.
- **Approved flag policy:** default off; shadow mode may compute only aggregate tier/count metrics and must not disclose candidates or mutate data; pilot only admin/HR. Kill switch disables endpoint/UI behavior; additive schema remains until readers are retired. Owner/removal date must be set before rollout.
- Policy approval clears the D-A policy gate only. D0.2 currently covers empty disposable-schema baseline, not populated target-data prevalence. No migration, API, or UI work is started by this approval alone.

## Dependency graph

```text
Identity policy + privacy + permission
  -> lookup hash migration + duplicate report/backfill
    -> read-only match API/repository
      -> atomic create-new and reuse-tenure commands
        -> /employees/new preflight UI
          -> attendance staging integration + route audit
```

## Vertical tasks

### Phase 0 — Policy and baseline

#### Task D0 — Freeze matching policy and inventory duplicates

**Acceptance criteria:**
- [x] Proposed normalization rules recorded for phone, national ID, name, DOB, and employee code; D0.1 awaits human approval at D-A.
- [x] Proposed hard/soft match rules, global code reuse policy, permission, privacy, audit, rate limit, and feature flag documented; D0.1 remains pending D-A.
- [x] Disposable DB report counted duplicate profiles, duplicate codes, tenure overlaps, profile/code mismatches, orphan profiles, and reconciliation rows without PII output.

**Verification:** Applied repository schema phases to isolated disposable PostgreSQL (`leeattend-duplicate-d0-20261124`); aggregate report returned zero for all ten counters on empty schema. These are schema/bootstrap baseline counts, not production or populated-fixture data. No PII-bearing output or artifacts created. Disposable container/network removed after report.

**Dependencies:** None

**Estimated scope:** Small

### Checkpoint D-A

- [x] Human approved identity normalization, hard/soft matching, global code identity/reuse, permission, privacy, audit-failure behavior, rate limit, and feature-flag default/shadow/pilot policy on 2026-11-24. Feature-flag owner/removal date remains a pre-rollout prerequisite.
- [ ] Confirm populated disposable duplicate report is required/provisioned; current result covers empty disposable schema only, not target-data prevalence.

### Phase 1 — Lookup foundation

#### Task D1 — Add reversible identity lookup migration

**Acceptance criteria:**
- [x] Add nullable `national_id_lookup_hash` and `phone_lookup_hash` (`character(64)` + lowercase 64-hex CHECK) to `employee_profiles` (`apiserver/migrations/20261125000000_employee_identity_matching/{up,down}.sql` and `apiserver/migrations/phases/hr_core/up.sql`).
- [x] Add non-unique partial lookup indexes (`WHERE ... IS NOT NULL`); unique indexes remain deferred until populated duplicate report / collision queue is clean; NULL/empty values never collide.
- [x] Existing raw identity columns and historical rows remain unchanged.
- [x] `up.sql` and `down.sql` verified on fresh phased and upgraded numeric disposable DBs (`schema_contract.sql` + `phased_schema_contract.sql` PASS).

**Files likely touched:**
- `apiserver/migrations/20261125000000_employee_identity_matching/up.sql`
- `apiserver/migrations/20261125000000_employee_identity_matching/down.sql`
- `apiserver/migrations/phases/hr_core/up.sql`
- `apiserver/migrations/testdata/schema_contract.sql`
- `apiserver/migrations/testdata/phased_schema_contract.sql`

**Verification:** Disposable PostgreSQL verified numeric upgrade + `schema_contract.sql` + `down.sql` (0 columns left) + re-apply `up.sql` + `schema_contract.sql`, and fresh phased install + `phased_schema_contract.sql` + reverse `down.sql`.

**Dependencies:** D0

**Estimated scope:** Medium

#### Task D2 — Add bounded application backfill/reconciliation

**Acceptance criteria:**
- [x] Normalize + domain-separated HMAC-SHA256 (`apiserver/internal/domain/identity/identity.go`) and bounded keyset-paginated idempotent backfill (`apiserver/internal/repository/employee_identity_backfill.go`).
- [x] Missing or `<32`-byte `IDENTITY_LOOKUP_HMAC_SECRET` fails closed before DB access (`config.go`, `identity.NewHasher`, `BackfillIdentityLookupHashes`).
- [x] Collisions reported as aggregate group/row counts via `IdentityReadiness` / `IdentityBackfillReport`; no winner selected; `UniqueIndexReady` remains false when collisions exist.
- [x] Reports/errors/config stringers contain aggregate counts/status only, never raw PII, secrets, or lookup hashes.

**Files likely touched:**
- `apiserver/internal/domain/identity/identity.go`, `identity_test.go`
- `apiserver/internal/config/config.go`, `config_test.go`
- `apiserver/internal/repository/employee_identity_backfill.go`, `employee_identity_backfill_test.go`, `employee_identity_backfill_integration_test.go`

**Verification:** `scripts/_go-gates.sh --lint-only` (`gofmt`, `go vet`, `staticcheck`, `golangci-lint --new-from-rev`, `govulncheck`, `go mod verify`), `--unit-only ./...` (`-race`), and `--integration` (`TestIntegrationEmployeeIdentityBackfillIdempotentAndCollisionAware`, `TestIntegrationEmployeeTenures*`) all passed.

**Dependencies:** D1

**Estimated scope:** Medium

### Checkpoint D-B

- [x] Lookup columns, non-unique partial indexes, bounded idempotent backfill, and collision-readiness queries verified on disposable DB.
- [x] No unique index activated while unresolved collisions exist (asserted by both schema contracts and `UniqueIndexReady` check).

### Phase 2 — Match API

#### Task D3 — Implement redacted read-only match endpoint

**Acceptance criteria:**
- [x] `POST /api/v1/employees/match` validates typed request and rejects unknown fields (`apiserver/internal/api/employee_match.go`, 4 KiB body cap returning 413, rejects non-`lang` query params, strict `internal/domain/identity` normalization).
- [x] Exact hash matching produces hard candidates (`national_id_exact`, `phone_exact`); normalized name+DOB (`name_dob_review`) or name+partial-phone (`name_phone_review`) produces bounded soft review candidates (`apiserver/internal/repository/employee_identity_match.go`).
- [x] Response contains only candidate ID, sanitized display name, employee code, status (`active`/`terminated`), tier, and allowlisted non-sensitive reason labels.
- [x] No raw phone, national ID, DOB, lookup hash, or PII query string appears in response/log/audit details.
- [x] 401/403 fail closed with `employees:identity:match` (`admin` + `hr_manager` only); missing/short `IDENTITY_LOOKUP_HMAC_SECRET` fails closed (503); audit emits actor/action/outcome tier/candidate count only and blocks response on failure; existing 30 req/actor/60s write limiter resolves Bearer and HttpOnly cookie actors and ignores spoofed forwarding headers.

**Files likely touched:**
- `apiserver/internal/auth/permissions.go`, `permissions_test.go`
- `apiserver/internal/standalone/catalog.go`, `bootstrap_test.go`
- `apiserver/internal/domain/identity/identity.go`, `identity_test.go`
- `apiserver/internal/infra/http/rate_limit.go`, `rate_limit_test.go`
- `apiserver/internal/api/employee_match.go`, `employee_match_test.go`, `employees.go`, `validation.go`
- `apiserver/internal/repository/employee_identity_match.go`, `employee_identity_match_integration_test.go`
- `apiserver/routes.go`, `routes_employees.go`, `router_test.go`
- `apiserver/openapi.yaml`, `scripts/generate_openapi.py`

**Verification:** `scripts/validate_openapi_contract.py`, `scripts/_go-gates.sh --lint-only --base-ref HEAD` on touched packages (plus `--build-tags=integration` check), `scripts/_go-gates.sh --unit-only` (`-race`), and `scripts/_go-gates.sh --integration` on disposable DB (`TestIntegrationEmployeeIdentity*`, `TestIntegrationEmployeeTenures*`) all passed.

**Dependencies:** D2

**Estimated scope:** Large; keep endpoint and repository matcher in one slice.

### Phase 3 — Atomic write paths

#### Task D4 — Harden create-new with profile and first tenure

**Acceptance criteria:**
- [x] Create-new (`POST /api/v1/employees`) writes `employees`, `employee_profiles`, first `employee_tenures`, `employment_relationships`, and `employments` in one transaction (`apiserver/internal/api/employees.go`, `apiserver/internal/repository/employees.go`).
- [x] Identity hashes (`national_id_lookup_hash`, `phone_lookup_hash`) and global normalized employee-code uniqueness are rechecked under sorted `pg_advisory_xact_lock` transaction locks (`apiserver/internal/repository/employee_tenures.go`).
- [x] Concurrent same identity/code requests cannot create duplicates; races return deterministic `409 Conflict`.
- [x] Old clients without identity fields remain compatible (no HMAC secret required when identity fields omitted); invalid scope references roll back atomically with `400`.

**Verification:** `TestEmployeeHandler_CreateNormalizesIdentityAndFailsClosedWithoutSecret`, `TestIntegrationEmployeeCreateAtomicRollbackAndUniqueness`, and multi-connection `TestIntegrationEmployeeConcurrentCreateAndReuseRaces` passed on disposable PostgreSQL.

**Dependencies:** D3

**Estimated scope:** Large

#### Task D5 — Add explicit reuse-tenure command

**Acceptance criteria:**
- [x] `POST /api/v1/employees/{employee_id}/tenures` locks employee row (`FOR UPDATE`), revalidates termination/overlap/stale-candidate guards and scoped `employees:rehire` permission (`apiserver/internal/api/employee_tenures.go`, `apiserver/internal/repository/employee_tenures.go`).
- [x] Reuse preserves `employee.id`, `employee_profiles`, `original_hire_date`, and canonical employee code; creates only new tenure, relationship, and employment (supporting same-employer rehire or employer transfer).
- [x] Active employee reuse, stale candidate (`expected_employee_code` mismatch / soft-deleted), date overlap, missing employee (`404`), and invalid scope (`400`/`403`) return deterministic errors.
- [x] Historical tenure/relationship/employment rows remain immutable and no partial writes survive failure.

**Verification:** `TestEmployeeHandler_CreateTenure*`, `TestEmployeeTenures_OpenAPIContract`, `TestIntegrationEmployeeReuseTenureAndDownstreamResolution`, and concurrent reuse race test in `TestIntegrationEmployeeConcurrentCreateAndReuseRaces` passed on disposable PostgreSQL.

**Dependencies:** D4

**Estimated scope:** Large

### Checkpoint D-C

- [x] New person creates profile + first tenure atomically.
- [x] Existing person creates tenure only (history immutable).
- [x] Employee detail (`GetEmployee`) and ESS (`ResolveEmployeeForUser`, `GetMyProfile`) resolve new employee/tenure and intact profile.

### Phase 4 — UX integration

#### Task D6 — Add preflight identity step to `/employees/new`

**Acceptance criteria:**
- [x] Form collects phone, DOB, and national ID under role policy (`employees:identity:match`, fail-closed when absent).
- [x] Debounced match (`useEmployeeIdentityPreflight` + `EmployeeIdentityPreflightPanel`) displays loading, none, hard, soft, stale, conflict, and error states.
- [x] Hard candidate blocks duplicate creation and requires explicit `Reuse existing` (for terminated candidates with `employees:rehire`) or input correction; no silent reuse.
- [x] Soft candidate warns and permits explicit `Not this person — continue create`; never auto-reuses.
- [x] Reuse calls `POST /api/v1/employees/{employee_id}/tenures`; new create calls `POST /api/v1/employees`; duplicate submit blocked while pending.
- [x] Keyboard/focus/aria (`aria-live`, `role="alert"/"status"`, `aria-pressed`), vi/en/zh strings, responsive layout, regenerated OpenAPI TS types (`api-generated.ts`), and PII-safe URL/artifacts pass.

**Files likely touched:**
- `webdashboard/src/types/api-generated.ts` (regenerated via `bun run gen-api`)
- `webdashboard/src/lib/api/employees.ts`
- `webdashboard/src/routes/_authenticated/_organization/employees_.new.tsx`
- `webdashboard/src/pages/employees/hooks/use-employee-identity-preflight.ts`
- `webdashboard/src/components/features/employees/employee-identity-preflight-panel.tsx`
- `webdashboard/src/components/features/employees/employee-form-inputs.tsx`
- `webdashboard/src/pages/employees/employee-create-page.tsx`
- `webdashboard/src/i18n/locales/{en,vi,zh}/{employees,permissions}.json`
- `webdashboard/scripts/check-budget.mjs`
- `webdashboard/src/pages/employees/__tests__/employee-create-page.test.tsx`

**Verification:** `tsc --noEmit`, ESLint on touched files, `bun run build:fast`, `node scripts/check-budget.mjs`, and `leedevkit test web --unit-only` (all 329 test files / 2942 tests) passed.

**Dependencies:** D5

**Estimated scope:** Large

#### Task D7 — Integrate attendance staging

**Acceptance criteria:**
- [x] Staging unknown log routes `Create` through `/employees/new` preflight with safe non-PII `enrollment_id` + `staging_log_id` (`staging-logs-table.tsx`, `use-attendance-logs-page.ts`).
- [x] Existing employee can be assigned directly from staging table or from preflight match candidate; create-new uses safe enrollment prefill and resolves staging log on completion.
- [x] `raw_user_id` is never sent to `/api/v1/employees/match` or treated as proof of identity.
- [x] Staging row identity, Assign, and Dismiss behavior remain intact.

**Files likely touched:**
- `webdashboard/src/components/features/attendance/staging-logs-table.tsx`
- `webdashboard/src/pages/attendance/hooks/use-attendance-logs-page.ts`
- `webdashboard/src/components/features/attendance/__tests__/staging-logs-table.test.tsx`

**Verification:** `staging-logs-table.test.tsx` and staging flow in `employee-create-page.test.tsx` passed.

**Dependencies:** D6

**Estimated scope:** Medium

### Checkpoint D-D

- [x] Search-before-create works from employee page and attendance staging.
- [x] Hard match cannot accidentally duplicate; soft match never auto-reuses.

### Phase 5 — Rollout and final verification

#### Task D8 — Shadow/pilot rollout and observability

**Acceptance criteria:**
- [x] Feature flag `ff_employee_identity_match` defaults off (`enabled=false`) with owner `platform` and removal target `2026-12-25` (`apiserver/migrations/20261125010000_employee_identity_match_feature_flag/{up,down}.sql`, `apiserver/migrations/phases/runtime_seeds.{up,down}.sql`, `webdashboard/src/lib/feature-flags.ts`, `docs/operations/feature-flags.md`).
- [x] Pilot enables `admin`/`hr_manager` only (`ff_employee_identity_match` + `employees:identity:match` permission on `/api/v1/employees/match`, `/api/v1/employees/{employee_id}/tenures`, and `/employees/new`); legacy `POST /api/v1/employees` and `POST /api/v1/employees/{id}/rehire` stay ungated while off.
- [x] Metrics (`apiserver/internal/api/employee_identity_metrics.go`) include aggregate match tier (`none`/`soft`/`hard`/`error`), conflicts, rollback counts, and `latency_ms` only — verified zero raw PII, lookup hashes, or candidate IDs in unit tests and live dev apiserver logs.
- [x] Rollback disables endpoints (`403 FEATURE_DISABLED`) and UI without destructive schema changes (lookup hash columns remain intact; migration `down.sql` verified on disposable DB and live toggle rollback verified in browser).

#### Task D9 — Full verification

**Verification:**
- [x] OpenAPI contract validated (`python3 scripts/validate_openapi_contract.py`: 427 routes / 312 paths) and generated TypeScript types (`webdashboard/src/types/api-generated.ts`) up to date from `bun run gen-api`.
- [x] Ran `leedevkit test web --unit-only`, full `leedevkit test all --json --quiet </dev/null`, and explicit Go DB integration suite (`./scripts/_go-gates.sh --integration --test-pattern 'TestIntegrationEmployee(Identity|Tenures|Create|Reuse|Concurrent)'`) because `leedevkit` reported `"no configured Go gates for integration"`.
- [x] Inspected `.test_logs/` per phase: `web-unit-tests` (329/329 files, 2942/2942 tests), `web-integration-tests` (59 passed, 17 skipped, 0 failed), `web-linting` (ESLint + `reconcile_locales.js` 100% aligned), `go-unit-tests` (all packages PASS), `go-linting` (`0 issues`, `govulncheck` 0 vulns), and Go DB integration tests (PASS).
- [x] Browser audited all 5 roles (`employee`, `team_lead`, `shift_manager`, `hr_manager`, `admin`) at `1920x1080` (flag OFF, pilot ON, rollback OFF) plus mobile smoke `390x844` (`scrollWidth === 390`, no overflow). Caught and fixed pristine-form `beforeunload` bug (`enableBeforeUnload: ctrl.isDirty` on `useBlocker`). Verified `0` console errors on allowed routes, expected `403`/redirects on denied routes, staging prefill without PII in URL, and PII-free aggregate logs.

**Dependencies:** D8

### Final checkpoint

- [x] Search existing → explicit reuse/create works.
- [x] New employee has profile + first tenure atomically.
- [x] Reuse adds tenure only.
- [x] Concurrent identity/code races are safe.
- [x] No PII leaks; rollback evidence recorded.

## Duplicate detection test-impact matrix

| Dimension | Protection |
|---|---|
| Changed behavior | Search existing before create; explicit reuse/create; reuse adds tenure only. |
| Existing behavior | List/detail, rehire, staging, ESS, attendance, reports, historical tenure remain. |
| Inputs | Empty/normalized phone/national ID, DOB-only, name variants, duplicate code, malformed date/UUID, unknown fields. |
| State | None/hard/soft match, stale candidate, active/terminated employee, dirty/pending/retry. |
| Failures | 401, 403, 404, 409, 422, 5xx, timeout, rollback, race, duplicate submit. |
| Security | Exact-only T2 lookup, HMAC secret failure, scope checks, rate limit, no URL/log/artifact PII. |
| Compatibility | Existing create/rehire while flag off, old profile rows, generated contracts, migration down. |
| Operations | Audit lookup/write, aggregate metrics, collision queue, bounded backfill, flag rollback. |

## Verification commands

```bash
leedevkit test web --unit-only
leedevkit test web </dev/null
leedevkit test api </dev/null
leedevkit test all </dev/null
```

Browser: read `docs/dev-accounts.md`, cover all five roles, set and verify `1920x1080` first, then mobile; never store credentials/tokens/raw PII.

---

# Implementation Plan: Typed UserID Internal Boundary

## Context

Authenticated user identity currently crosses JWT, HTTP context, authorization, handlers, repositories, and tests as raw `uuid.UUID`. This permits accidental mixing with employee, employment, or policy IDs. Existing ADR `docs/decisions/2026-11-15-go-domain-ids.md` approves distinct Go defined ID types while preserving UUID JSON, JWT, and PostgreSQL contracts.

Current worktree has unrelated work-policy/payroll changes. Preserve them.

## Decision

Use existing `apiserver/internal/domain/ids.UserID`:

```go
type UserID uuid.UUID
```

Do not add wrapper struct, generic ID framework, migration, or public wire-format change. Keep `uuid.UUID` in DTOs, JWT subject text, SQL scan locals, and infrastructure adapters. Convert once at boundaries.

## Dependency graph

```text
ids.UserID
  -> JWT auth boundary
  -> HTTP auth context
  -> authorization and handlers
  -> work-policy/payroll actor inputs and repositories
  -> tests and full API verification
```

## Vertical tasks

### Phase 1 — Foundation and authentication

1. Add minimal `UserID` parse/string/UUID conversion behavior only if current callers need it; test valid, malformed, zero, and round-trip values.
2. Change `auth.GenerateToken`, `GenerateTokenWithTimes`, and `VerifyToken` to use `ids.UserID` internally. Keep JWT subject UUID string and existing errors/lifetimes.
3. Change HTTP context storage, `UserIDFromContext`, and `WithUserIDForTest` to `ids.UserID`. Keep request IDs and SQL adapter values as UUID where they are infrastructure contracts.

**Acceptance:** authenticated context returns typed `ids.UserID`; malformed/expired/revoked tokens retain 401 behavior; JWT output and revocation keys remain unchanged.

**Verification:** focused auth and middleware tests; no handler receives raw UUID from `UserIDFromContext`.

**Checkpoint A:** auth and context path passes before business call-site migration.

### Phase 2 — One complete business path

1. Update work-policy, payroll, and organization handler actor values to use typed context values without casts.
2. Update authorization interfaces/mocks and work-policy/payroll repository/domain actor parameters to use `ids.UserID`.
3. Convert to `uuid.UUID` only at SQL/audit persistence boundaries; preserve existing entity ID types and API DTOs.

**Acceptance:** actor ID cannot be confused with employment/employee/policy IDs; persistence and audit UUID values remain identical; 401/403 behavior remains unchanged; no migration required.

**Verification:** API and repository tests for success, missing identity, forbidden access, persistence, conflict, rollback, and audit actor output.

**Checkpoint B:** HTTP-to-SQL work-policy/payroll actor path passes.

### Phase 3 — Remaining authenticated-user consumers

Migrate only parameters whose semantic meaning is authenticated user/actor. Leave transport DTOs, path IDs, unrelated IDs, map keys, SQL locals, and refresh-token storage fields unchanged unless caller analysis proves they are domain boundaries.

**Acceptance:** `Authorizer` actor parameters consistently use `ids.UserID`; remaining raw user UUIDs have documented boundary reasons; no broad UUID replacement.

**Verification:** scoped API tests, repository wrappers for format/vet, and search review of all `UserIDFromContext` callers.

**Checkpoint C:** remaining raw UUID uses classified as transport, SQL, or infrastructure boundaries.

### Phase 4 — Full verification

Run:

```bash
leedevkit test api --unit-only
leedevkit test api
leedevkit test all
```

Inspect per-phase `.test_logs/`; report pass/fail/skip/warnings. Confirm unrelated worktree paths remain unchanged and unstaged.

## Test impact matrix

| Dimension | Protection |
|---|---|
| Changed behavior | Internal signatures distinguish user/actor IDs from other IDs. |
| Existing behavior | JWT, auth status, audit text, JSON, and SQL values unchanged. |
| Boundaries | Valid, malformed, missing, zero, expired, revoked, forbidden identities. |
| Security | Actor comes only from verified middleware context; authorization remains fail-closed. |
| Compatibility | No migration, URL, DTO, or UUID wire-format change. |

## Risks

- Defined type loses UUID methods at call sites: use explicit conversion at boundaries.
- Partial migration leaves mixed context signatures: migrate auth, middleware, then one complete business path.
- Existing worktree changes get overwritten: no reset, checkout, stash, or broad formatting.

**Ponytail:** skip wrapper structs and whole-repository UUID migration; add only when compile-time domain safety needs behavior beyond defined types.

---

# Plan: Optimize `/shifts/new` UX for HR operations

## Context

Replace technical interval language with clear work-period language. Keep one normal work period simple (`07:30–16:30` plus break); reveal split-shift configuration only when explicitly requested. Preserve inline interval API payload, edit hydration, overnight behavior, save/cancel, dirty blocker, version history, and all unrelated worktree changes. Frontend only; no backend schema or API change.

## Dependency graph

```text
useShiftEditor state/defaults/hydration/payload
  -> shift-editor-page.tsx
  -> IntervalEditorCard
  -> IntervalDraftEditor
  -> BreakConfigSection
  -> IntervalDraft[]
  -> getShiftCardMetrics + ShiftTimelinePreview
  -> MetricsGrid / ShiftDetailsList / TimelineBar

attendance.json (en/vi/zh) -> all visible copy and validation
Tests: metrics -> hook payload -> components -> preview -> E2E
```

## Vertical tasks

### Phase 0 — Baseline and contract freeze

- Capture current diff and preserve unrelated changes.
- Verify `/shifts/new`, inline `CreateIntervalRequest[]`, locale parity, and focused test targets.
- Confirm no backend/API/schema files enter scope.

Acceptance: existing changes preserved; current payload and non-goals documented.
Verification: `git status --short`; `leedevkit --help`; `leedevkit test --help`; inspect existing shift tests.

**Checkpoint A:** contract and scope confirmed.

### Phase 1 — Operational metrics

Files: `webdashboard/src/lib/shift-card-metrics.ts`, `webdashboard/src/lib/shift-timeline-math.ts` only if needed, metric tests.

- Reuse `getShiftCardMetrics` for all-interval duration, break, net work, sorting, and midnight wrapping.
- Add smallest missing expected-punch summary value.
- Cover single period, split period, duration/fixed break, overnight, crossing-midnight break, empty/incomplete input.

Acceptance: `07:30–16:30` + 60-minute break reports 9h presence, 1h break, 8h net; split shift aggregates both blocks; incomplete drafts do not crash.

### Phase 2 — Hook and payload

Files: `webdashboard/src/pages/shifts/hooks/use-shift-editor.ts` and its tests.

- Keep one default draft, optional `intervalName`, edit hydration, add/remove/update, overnight detection, seconds padding, and inline intervals array.
- Ensure duration mode sends clock fields `null`; fixed mode sends both clock fields.
- Block or clearly flag incomplete fixed-break boundaries before submit.

Acceptance: existing create/edit payload remains compatible; all intervals serialize; save/correction behavior remains unchanged.

**Checkpoint B:** metrics/hook tests and typecheck pass; API contract unchanged.

### Phase 3 — Basic interval editor

Files: `interval-editor-card.tsx`, `interval-draft-editor.tsx`, `break-config-section.tsx`, focused component tests.

- Replace visible technical wording with translated `Khoảng làm việc` / locale equivalents.
- Hide interval name in default flow; expose optional name through accessible advanced disclosure.
- Explain that `07:30–16:30` is one work period; add another only for separated work.
- Use explicit break modes: duration vs fixed clock times; show only relevant fields.
- Add accessible labels, descriptions, inline validation, and accessible remove action.

Acceptance: normal HR flow needs only name, start/end, and break; second period appears only after explicit add; fixed mode requires both times.

### Phase 4 — Operational preview

Files: `shift-timeline-preview.tsx`, `metrics-grid.tsx`, `shift-details-list.tsx`, `types.ts`, preview tests.

- Stop using `intervals[0]` only. Feed all drafts through reusable metrics.
- Show total presence, total break, net work, expected punches, and useful per-period details.
- Preserve overnight timeline and empty/incomplete safety.

Acceptance: single and split summaries reconcile; summary updates immediately; no technical/blank interval name in normal flow.

**Checkpoint C:** component tests pass; no first-period-only calculation remains.

### Phase 5 — Page wiring and i18n

Files: `shift-editor-page.tsx`, `webdashboard/src/i18n/locales/{en,vi,zh}/attendance.json`, locale tests.

- Add matching keys for work-period explanation, split guidance, break modes, summary, expected punches, and validation.
- Remove hardcoded changed copy/placeholders.
- Preserve loading/error, save/cancel, dirty blocker, edit, and history behavior.

Acceptance: locale trees remain equal; Vietnamese consistently uses `Khoảng làm việc`, `Nghỉ giữa ca`, `Công thực tế`; no new hardcoded user-facing copy.

### Phase 6 — Browser proof

File: `webdashboard/tests/shifts-flow.spec.ts`.

- Cover basic form, `07:30–16:30` + duration break, split shift, fixed break, overnight, request payload, and cancel/dirty navigation.
- Use documented least-privileged account, route × role matrix, and 1920×1080 viewport before UI interaction.
- Capture console/network evidence without credentials, tokens, or PII.

Acceptance: basic, split, break-mode, overnight, save/cancel flows pass; request preserves existing inline contract; no unexpected 404/5xx/crash.

## Test impact matrix

| Dimension | Protection |
|---|---|
| Changed behavior | Work-period terms, break-mode choice, split disclosure, aggregate preview |
| Existing behavior | Payload, edit hydration, overnight, save/cancel, dirty blocker, history |
| Boundaries | Empty/incomplete fields, fixed-break boundary, midnight, multiple periods |
| Failures | Validation, API error, loading/error state |
| Compatibility | No backend/schema/API field changes; old interval names preserved |
| Operations | No PII/secrets in logs or browser artifacts |

## Verification

Run focused unit/component tests first, then locale parity, typecheck, lint, build, focused E2E, and applicable full LeeDevKit web/all targets. Inspect `.test_logs/` per phase; do not rely on trailing green summary.

## Non-goals

No backend redesign, interval CRUD flow, new dependency, schedule lifecycle change, or attendance policy change.

---

# LeeDevKit compatibility optimization — LDK

**Status:** Local LDK-1..7 verification complete, including full Go/web suite and uncached API regression. LDK-3.3, Checkpoint B and final overall checkpoint remain pending authorized remote CI evidence; S-1 remains separate/unresolved.

**Date:** 2026-12-05

## Context and baseline

Unify local and CI verification against globally installed LeeDevKit 0.22.0 with minimal changes. Do not modify external DevKit sources, application behavior, API contracts, database schema, or production deployment.

Prior audit evidence, not newly executed planning verification:

- `leedevkit doctor`: passed.
- `./scripts/_compose-validate.sh`: production/development/test/CI configuration passed.
- `leedevkit test all --json --quiet`: exit 0, `full_regression: true`, all three phases passed in approximately 7m13s.
- Go unit: 1,073 tests; tagged integration: 1,184 tests; web unit: 2,922 tests.
- E2E: 59 passed, **17 skipped**. ESLint: **317 warnings, 0 errors**.
- Full-suite success does not prove repository-specific static analysis, vulnerability, generated-code, or race gates executed.

Existing plans and unfinished checklists remain unchanged. This section and the matching `LDK-*` checklist are separate work.

## Rule IDs and decisions

- `ai-agent-governance.md §4/§6/§7`: preserve scope, discover verification, report evidence and limitations.
- `configuration-management.md §1`: fail closed; keep credentials out of tracked files and artifacts.
- `supply-chain-security.md §3`: pin reviewed build inputs and verify origin/integrity.
- `development-workflow.md §1`, `testing-standards.md`: regression checks plus full integration verification.
- `change-management.md §1`: separate authority for irreversible and outward-facing operations.

Keep 0.22.0 as reviewed CI baseline. Do not run bulk `init`, `update`, or `doctor --fix`. Use scoped `[test.gates.lint-api]` and `[test.gates.unit-api]`, not `[quality.go]`, which replaces defaults. Preserve working `int-api` setup/env/required-env and coverage gates.

Reuse `scripts/_go-gates.sh`, `scripts/verify-go-gates.sh`, and `scripts/_compose-validate.sh`. Extract one container-local lint helper only if necessary; never invoke a Compose-starting wrapper inside a DevKit gate.

Keep exclusive locking for shared test caches. Externalizing caches alone is unsafe because frontend `node_modules`, shared data, and reports also share writable paths. Do not prune/delete volumes or change ownership. No parallel execution feature in this iteration.

Do not bulk-fix 317 warnings or remove 17 E2E skips to claim improvement. Classify skips and report actual coverage. No commits, pushes, release dispatches, image publication, or production operations without separate authority.

## Dependency graph

```text
LDK-0: preserve baseline and append planning records
  ├─ LDK-1: shared Go gate chain
  │    └─ LDK-2: isolated false-green regression checks
  │         └─ LDK-3: PR/manual CI uses pinned global CLI
  │              └─ LDK-4: release verification reuses contract
  └─ LDK-5: document and verify serial isolation
LDK-1..5: LDK-6 context/documentation alignment
LDK-1..6: LDK-7 final regression and evidence
S-1: separately authorized credential/addon follow-up
```

## Vertical tasks

### LDK-0 — Preserve planning records (S: 2 files)

**Files:** `tasks/plan.md`, `tasks/todo.md`.

Append namespaced plan/checklist without overwriting existing work. Record baseline, rule IDs, dependencies, and execution boundaries.

**Acceptance:** old content and checkbox states remain intact; all planned work has acceptance and verification.

**Verification:** inspect append-only diff; no runtime tests needed for planning-only documentation.

**Dependencies:** approved plan.

### LDK-1 — Shared Go verification path (M: at most 3 files)

**Files:** `leedevkit.toml`, `scripts/_go-gates.sh`, one container-local helper under `scripts/` if needed.

Connect lint to existing fmt/vet/staticcheck/golangci/govulncheck/module/generated checks; preserve new-findings policy and explicit baseline-ref handling. Unit command uses `go test -json -race -cover ./...`. Preserve supported flags or reject unsupported combinations clearly. Reuse one check chain; no nested Compose.

Keep integration migrations on disposable DevKit stack. Retained wrapper integration delegates safely instead of force-dropping databases or running implicit `gofmt -w`. Check mode must not mutate source.

**Acceptance:** required checks fail closed for missing tools/refs or findings; unit JSON/counts/exit semantics remain accurate; integration and coverage remain configured.

**Verification:** focused CLI lint/unit/API integration; seeded failure and parser validation via LDK-2; inspect source changes and command evidence. Do not substitute a wrapper success message for actual check outcomes.

**Dependencies:** LDK-0.

### LDK-2 — Isolated false-green regression (S/M: at most 2 files)

**Files:** `scripts/verify-go-gates.sh`, LDK-1 helper if needed.

Move seeded format/vet/staticcheck/race cases into disposable fixtures, never user checkout. Assert matching diagnostic and nonzero exit, not any failure. Missing tool/ref/startup/timeout must not count as successful violation detection.

**Acceptance:** clean fixture passes; each seeded violation fails its intended check; cleanup touches only fixture-owned paths.

**Verification:** run regression through appropriate hermetic environment; verify clean re-run, diagnostic attribution, and no seeded checkout artifacts.

**Dependencies:** LDK-1.

### Checkpoint A

Review gate parity, JSON correctness, integration safety, and seeded evidence. If stronger checks reveal existing vulnerabilities/toolchain/lint failures, stop and report; do not weaken checks or expand dependency upgrades silently.

### LDK-3 — PR/manual CI uses common CLI (M: at most 3 files)

**Files:** `.github/workflows/go-gates.yml`, `.github/workflows/manual-tests.yml`, one reusable composite installer action if needed.

Use global CLI pinned to 0.22.0 from verified official release with reviewed integrity/trust anchor. Discover supported installation recipe; do not guess artifact URLs or use uncontrolled latest/curl-pipe-shell. Missing verified artifact is a blocker.

Build Go gate image from `.compose/go/Dockerfile` with Compose-compatible tag, not nonexistent production `target: test`. Remove ineffective duplicate cross-runner image builds only after checking actual cache/artifact reuse. Preserve useful build caching.

Map manual all/API/web/integration inputs correctly; pattern and timeout must apply or be rejected explicitly. Ensure sufficient Git history/base ref, real integration coverage, and failure log upload. Replace separate PR wrapper chain with LDK-1 path.

**Acceptance:** no absent `./leedevkit` dependency or nonexistent Go test stage; PR/manual use same required checks as local; invalid inputs cannot silently succeed.

**Verification:** YAML/command review, then non-deploy CI run when publishing changes is authorized. Test valid/invalid inputs and failure propagation; YAML validation alone is not evidence CI passed.

**Dependencies:** LDK-2.

### LDK-4 — Release verification alignment (S/M: 1–2 files)

**Files:** `.github/workflows/release.yml`, shared action from LDK-3 if needed.

Reuse pinned CLI and proper test image. Replace stale infra target with existing Compose validation and applicable checks. Avoid redundant verification in same job; keep required gates and existing production build/deploy authority unchanged.

**Acceptance:** build/push/deploy depend on full verification; obsolete launcher/stage references gone; no reduction in production protection.

**Verification:** workflow dependency/command review and equivalent checks in non-deploy CI. **Do not dispatch release workflow to test it**: downstream jobs publish images/deploy. Report production execution as untested.

**Dependencies:** LDK-3.

### LDK-5 — Safe serial test lifecycle (S: at most 2 files)

**Files:** `.compose/docker-compose.test.yml`, relevant existing operational documentation if needed.

Document intentional shared cache locking and upgrade condition. Keep test DB disposable/per-run, frontend writes protected, and dev DB untouched. Do not externalize caches alone or remove startup dependencies without contract evidence.

**Acceptance:** second concurrent run reports locking instead of sharing writes; later sequential run succeeds; existing volumes/data remain intact.

**Verification:** Compose validation; controlled overlap check separately from other verification, followed by sequential test. A blocked overlapping run is expected behavior, not a passing suite. Record timing without promising speedup.

**Dependencies:** LDK-0.

### Checkpoint B

Pinned CLI available; no obsolete launcher/stage/target; non-deploy CI evidence distinguished from production execution; locking remains safe.

### LDK-6 — Context and docs alignment (M: at most 4 files)

**Files:** `AGENTS.md`, `README.md`, `docs/ai-context.md`, `tasks/compose-dependency-audit.md` if needed.

Correct CLI commands/flags and tool-discovery rules without bulk rulebook replacement. Preserve PII controls, test-account rules, and five-role UI audit requirements. Remove mandatory tool names/question rituals conflicting with applicable governance.

Document actual Go checks, mocked E2E boundary, skips/warnings, and dev command limitations. CLI 0.22.0 merges root+dev Compose while project dev file declares standalone: do not claim `dev up/restart/migrate` runtime compatibility or change production Compose merely to accommodate tooling.

**Acceptance:** instructions match verified commands and scoped governance; no lost security/role policy; limitations remain explicit.

**Verification:** CLI help/source comparison, stale-reference review in touched files, policy diff review. No browser audit needed because UI is unchanged.

**Dependencies:** LDK-1, LDK-3, LDK-4, LDK-5.

### LDK-7 — Full regression and evidence (S: 2 task sections)

Run focused checks and isolated seeded regression, then `leedevkit test all --json --quiet` without skip flags. Inspect phase logs and actual gate execution. Classify E2E skips, report current warnings, and record timing as measurement rather than guaranteed optimization.

**Acceptance:** required phases have no fail/blocked/skipped status; JSON/exit code accurately propagate failures; integration/race/security/generated checks have evidence; no unapproved secret/source/data changes.

**Verification:** full suite and Compose validation, seeded-negative checks, scoped diff/artifact review. Explicitly list CI/deploy/dev commands not run and why; incomplete material verification remains incomplete.

**Dependencies:** LDK-1 through LDK-6.

## S-1 — Separately controlled security/reproducibility follow-up

Tracked MCP Bearer credential requires owner-controlled revocation/rotation if active. Never print/copy credential, test remote validity without permission, or rewrite history. Move tracked config to supported secret reference only after confirming launcher support; do not assume JSON args perform shell expansion. Missing secret must fail closed. Load `update-config` before editing settings files if applicable.

Addon `main` is not reproducible merely because lock contains SHA. Pin only a verified ref supported by installer; do not assume `clone --branch` accepts arbitrary commit SHA. Unverified immutable ref remains a documented limitation, not a fabricated pin.

**Acceptance:** no credential literal in tracked configuration, secret-safe missing/present checks, owner confirmation of rotation when needed. Addon pinning and external fetches require separately scoped implementation authority.

## Final checkpoint

- Local and CI use same required checks with accurate JSON and nonzero failure propagation.
- Full integration executes; E2E skips/warnings remain explicit.
- No external DevKit modifications, volume deletion, production operation, unauthorized publication, or credential exposure.
- Existing plans/todos preserved; LDK checklist reflects actual evidence, not intended work.
- Planning-only deliverable does not authorize marking implementation tasks complete.

## LDK-1 initial execution evidence — 2026-12-05

Historical checkpoint below records the first blocked run; continuation evidence follows.

Branch: `chore/leedevkit-gate-parity`. No commit, push, deployment, external DevKit edit, or application-source change.

Implemented scoped lint/unit overrides, container-local lint helper, and compatibility wrapper delegation to disposable CLI lifecycle. Removed wrapper-owned database force-drop and implicit integration formatting. Unsupported scoped/format/test-pattern flags fail before execution; CLI `--pattern` explicitly rejects custom unit gates.

Runnable contract: `bash scripts/tests/test_go_gate_contract.sh`. Fixture-tools checks passed; helper absence and untracked-file skip were reproduced failing before fixes. ShellCheck and `git diff --check` passed. This fixture does not replace real seeded tool verification in LDK-2.

`leedevkit test api --lint-only --json --quiet` failed correctly, exit 1, at existing `apiserver/internal/repository/schedules.go:74`: `func primaryShiftInterval is unused (U1000)`. Evidence: `.test_logs/infra-1822397823/go-linting.log:35`. Only definition found; application source unchanged. Staticcheck runs before remaining golangci/vulnerability/module/generated checks, so those checks are not yet verified.

Checkpoint A blocks scope expansion. Do not mark LDK-1 complete or begin LDK-2/CI changes until baseline finding is dispositioned. Full regression run was started: custom race-unit log shows 1,073 tests passed without failure; tagged integration shows 1,184 passed; web unit shows 2,922 passed. Full regression finished with exit 1, `full_regression: false`: Unit and Integration phases passed; Linting failed on the same U1000 at `.test_logs/infra-1175604665/go-linting.log:35`. E2E remained 59 passed/17 skipped. Multi-target lint short-circuited at Go failure, so web lint/typecheck/i18n were not rerun. JSON failure propagation is verified; full regression is not passing. Source review caught an untracked-Go-file scan gap; fixture reproduced it and helper now requires a full golangci scan while Go files remain untracked. Follow-up read-only review found no remaining issue in that correction.

## LDK-1/LDK-2 continuation — 2026-12-05

User requested continuation after U1000 blocker. Removed only unused `primaryShiftInterval` (seven lines), after repository-wide literal search found definition only. Focused complete Go lint now passed, exit 0: `.test_logs/infra-3753503298/go-linting.log`. Vet/staticcheck/golangci new-findings/govulncheck/module verification executed; govulncheck reported no vulnerabilities. SQLC check not applicable: no sqlc.yaml/sqlc.json in module; generated OpenAPI freshness remains separate CI work.

Replaced `scripts/verify-go-gates.sh` checkout mutations with container-local disposable module. Real vet/staticcheck/race seeds require nonzero exit and matching diagnostics; format checks assert expected filename. Clean fixture runs before/after seeds. Initial real-tool run passed all seeds; latest version additionally has a passing TestValue baseline and rejects unexpected wrapper arguments, also verified successfully. Read-only review found no verified fixture-safety/false-positive issue.

Full regression after cleanup **passed**: `leedevkit test all --json --quiet`, exit 0, `full_regression: true`; Unit/Integration/Linting durations 152.03s/144.36s/137.26s (433.65s total). Race unit 1,073; tagged integration 1,184; web unit 2,922; E2E 59 pass/17 skip. Full Go lint passed (`.test_logs/infra-883210019/go-linting.log`); web lint retained 317 warnings/0 errors, typecheck and locale parity passed (`.test_logs/infra-1355185701/web-linting.log`).

Latest real-tool seeded verifier rerun passed with clean TestValue before/after seeds; unexpected wrapper arguments fail before container execution. API build passed via `leedevkit exec apiserver -- go build -o /tmp/leeattend-gate-build .`. ShellCheck, Compose validation, fixture contract and diff whitespace checks passed. **Checkpoint A complete**; CI tasks remain unstarted. No commit, push, deploy, secret changes, or external DevKit changes.

E2E skips classified from `tests/responsive.spec.ts` and viewport manifest: mobile drawer and touch-control cases each skip six non-mobile projects (12); desktop-sidebar case skips five non-desktop projects (5). All 17 skips are viewport applicability, not newly disabled tests. No assertions or skip conditions changed.

## LDK-3 execution — 2026-12-05

Updated PR/manual workflows and added `.github/actions/setup-leedevkit/action.yml`. Official v0.22.0 archive fetched into new temporary directories; reviewed SHA-256 `96d91ca246df0b3a11372f55181b4a9f0289c4f7b6d7b95068879b80d5da58c0` is pinned before extraction/execution. Temporary installer verified launcher/core version 0.22.0 and project targets without touching global installation. CI executable lives in ephemeral runner temp and is added to PATH, not copied into repository.

PR keeps existing gate job/name, shared lint (PR base SHA), race unit plus real DB integration, seeded verifier and always-upload logs. Manual replaces disconnected build/phase jobs with one runner and cached/loadable Go/web images; no nonexistent production `test` stage. Input target mapped to CLI aliases; non-empty unsupported filter rejected; bounded integer timeout enforced by GNU timeout with pipefail. Read-only token permissions explicit. Release workflow unchanged.

Added `scripts/tests/test_ci_contract.py` (stdlib unittest + already-installed PyYAML), run hermetically: five tests pass, including shell syntax, target/timeout validation, command failure/timeout propagation, integration-only args and corrupt-download rejection before PATH activation. Contract failed before workflow changes. Installer ShellCheck, YAML parse, Compose validation, and diff whitespace checks pass. Read-only CI review found no verified issue after checking built-in i18n phase.

Full `test all --build --json --quiet` using actual checksum-verified CLI **passed**, exit 0, `full_regression: true`, all three phases passed in 421.60s. Race unit 1,073, DB integration 1,184, web unit 2,922, E2E 59 pass/17 viewport skips. Go lint/vulnerability/module verification passed; web lint retained 317 warnings/0 errors, typecheck and locale parity passed. Logs: `.test_logs/infra-1536948672/go-unit-tests.log`, `infra-3814071973/go-integration-tests.log`, `infra-683818051/web-unit-tests.log`, `infra-2568129833/web-integration-tests.log`, `infra-914218703/go-linting.log`, `infra-645499139/web-linting.log` under `.test_logs/`. Manual shell blocks also passed ShellCheck after explicit timeout conditional cleanup; five final CI tests passed including timeout boundaries 1 and 7200.

Remote Actions, GitHub cache service, PR events and image build-push action itself are not exercised locally; actionlint is unavailable. No push/dispatch/deploy authorized or performed. LDK-3 remains unverified in remote CI; do not mark all acceptance complete based on local evidence.

## LDK-4 execution — 2026-12-05

Release verification now uses one read-only-permission `test` job, shared pinned setup action, correct Go/web test image tags/cache, Compose validation, CI-contract tests, full suite and always-upload evidence. Removed disconnected prebuild/lint jobs, nonexistent Go production test stage, stale infra target and duplicate lint/i18n checks. Actual lint/i18n remains part of full suite. Production `build-push-backend` and `deploy-frontend` parsed job definitions exactly match HEAD; environment approvals/secrets/needs and runtime build contract unchanged.

Expanded CI contract suite: release gate dependency/secrets/build-image invariants, bash syntax and failure-through-tee check. Initial contract failed against old workflow; final **seven tests passed** via `leedevkit exec apiserver -- python3 -I /workspace/scripts/tests/test_ci_contract.py`. ShellCheck, Compose validation, whitespace validation and read-only review passed.

Executed only `Run full verification` shell extracted from release YAML, locally with checksum-verified 0.22.0 CLI. `.test_logs/release-report.json`: exit 0, `full_regression: true`, three phases passed in **411.09s**. Race unit 1,073; DB integration 1,184; web unit 2,922; E2E 59 pass/17 viewport skips; web lint 317 warnings/0 errors, typecheck and locale parity pass; Go vulnerability scan found none, modules verified.

Logs: `.test_logs/infra-3051959877/go-unit-tests.log`, `infra-4148229113/go-integration-tests.log`, `infra-3780701967/web-unit-tests.log`, `infra-2204457426/web-integration-tests.log`, `infra-2928725266/go-linting.log`, `infra-3539002054/web-linting.log` under `.test_logs/`.

No release dispatch, registry login/push, frontend deployment, token change, commit or push occurred. Remote Actions/action cache behavior and production jobs remain unexecuted; local evidence does not certify deployment readiness. LDK-5 isolation work is next.

## LDK-5 execution — 2026-12-05

Added comments only to test Compose explaining per-run test projects, tmpfs DB, intentional shared-cache locks, shared frontend/artifact writes, and prohibition on bypassing locking by externalizing caches alone. Added operating guidance to `tasks/compose-dependency-audit.md`, including that non-test `exec` does not establish test-session isolation and must not run shared writers concurrently.

Parsed test Compose JSON compared against HEAD: identical runtime configuration. Production/dev Compose and MCP config unchanged. Existing Compose validator passed. No volume deletion/pruning, ownership changes, dev restart/migration, or global DevKit changes.

Started real owning `leedevkit test all --json --quiet`. While active, contender `leedevkit test api --json --quiet` returned exit 2 with shared-volume contention diagnostic for `leeattend-test_bun-cache`. Expected refusal confirmed; not counted as a passing suite. Owning full regression passed exit 0, `full_regression: true`, three phases passed in 407.93s. After lock release, sequential full API suite passed exit 0, `full_regression: true`, three phases passed in 71.30s (1,073 race unit/1,184 integration tests). Both processes finished successfully; LDK-5.2 complete. Full frontend outcomes unchanged: 59 E2E pass/17 viewport skips, 317 lint warnings/0 errors, typecheck/i18n pass. Evidence and exact phase log paths recorded in `tasks/compose-dependency-audit.md`. Cache content not byte-compared; normal cache writes expected. No claim of live dev data audit; configured test volumes do not reference dev DB and no dev commands ran.

## LDK-6 execution — 2026-12-05

Aligned `AGENTS.md`, `README.md` and `docs/ai-context.md` with reviewed global CLI 0.22.0 and current harness discovery, without syncing global rulebooks or changing runtime configuration. Removed fixed tool/persona/question rituals and supreme-law wording; retained scoped authority, hermetic execution, applicable input/security controls, calm verification and incomplete status when required integration is unavailable. Existing task records retain applicable Rule IDs (`ai-agent-governance §4/§6/§7`, `testing-standards`, `change-management §1`). Separate pre-application policy review identified safeguards; final wording review approved them.

Development-account/privacy/five-role/route-matrix/Playwright-reset block is byte-identical to HEAD, checked by hermetic Python assertion. Same check validates required roles, absence of stale tool mandates and existing Markdown link paths; exit 0, `/tmp/ldk6-doc-check.log:27`. CLI help/test help/targets/dev help/exec help and installed `cmd/leedevkit/dev.go`/pattern handling were inspected; diff whitespace passed. No new script or test framework added for prose-only changes.

Coverage docs distinguish real Go DB integration from mock-backed browser UI/API/session/WebSocket tests and separate generated OpenAPI/TypeScript PR job from `test all`. Source/log evidence classifies all 17 E2E skips: mobile drawer on six non-mobile projects, touch controls on six non-mobile projects, desktop sidebar on five non-desktop projects. Recorded 317 warnings remain evidence, not a waiver. Browser audit not performed because UI is unchanged.

Dev root+standalone Compose merge limitation documented without claiming runtime compatibility or modifying production Compose. No dev lifecycle/migration, remote Actions, release dispatch, publication/deploy, token change, commit or push. Docs-only slice has no application runtime behavior change, so no additional application test run for LDK-6; final seeded/full regression remains LDK-7. Remote CI evidence still blocks Checkpoint B and overall completion.

## LDK-7 execution — 2026-12-05

Focused checks passed: fixture gate contract, seven hermetic CI contracts, ShellCheck/bash syntax for changed gate scripts and installer/manual shell blocks, Compose validation, OpenAPI route contract (419 routes/308 paths). Real isolated verifier passed clean TestValue before/after format/vet/staticcheck/race seeds and required matching diagnostics; `/tmp/ldk7-seeded.log:27-33`. Generated TypeScript recreated with installed openapi-typescript 7.13.0 into owned container temp directory and compared byte-for-byte, passed; `/tmp/ldk7-generated.log:16`. Source checkout generated files remained unchanged. SQLC diff not applicable without module config.

Read-only final gate/CI review found no actionable verified defects. Parsed production publish/deploy jobs match HEAD. Original pre-LDK task-file prefixes preserved byte-for-byte. Bounded credential-pattern scan on added diff and four new files found no match, without printing candidate values; not a whole-repository secret or PII audit and does not resolve S-1. Working-tree paths remain within approved gate/CI/docs/task scope; production/dev Compose, generated source and dependency manifests unchanged. No seed/report/secret artifacts added to Git; no new runtime code during final verification.

Serial full `leedevkit test all --json --quiet` passed exit 0/full_regression true: all three required phases passed, zero failed/blocked/skipped phases, 410.60s (unit 134.74s/integration 133.71s/lint 142.15s); `/tmp/ldk7-full.json`, empty `/tmp/ldk7-full.stderr`. Web unit 2,922 pass; mock-backed E2E 59 pass/17 viewport-applicability skips (6+6+5); web lint 317 warnings/0 errors, tsc and i18n passed. Go lint reports 286 existing complexity findings (218 cyclop, 28 funlen, 40 gocognit); required new-findings scan 0 issues, govulncheck no vulnerabilities, modules verified. Go test events show unit 1,073/integration 1,184 pass/no fail or skip, but all 31 package summaries per phase were cached; this is cache reuse, not proof of fresh DB operations. After full run ended, `leedevkit exec apiserver -- go clean -testcache` invalidated only test-result cache (no build/module cache or volume deletion), followed by serial full `leedevkit test api --json --quiet`; **passed** exit 0/full_regression true/all three required phases passed in **85.93s**, `/tmp/ldk7-fresh-api.json`, empty stderr. Both Go phases freshly executed all 31 packages (zero cached summaries), 1,073 race-unit/1,184 tagged integration pass, no failed/skipped tests. Logs `.test_logs/infra-521204285/go-unit-tests.log`, `.test_logs/infra-3217174560/go-integration-tests.log`, `.test_logs/infra-1566506721/go-linting.log`; lint/vulnerability/module gates also passed again. Full-suite log paths recorded in matching LDK-7 todo evidence. Local LDK-7 verification complete; 14 modified tracked files and four new files all match approved scope, zero staged files, ignored runtime reports not tracked. No unqualified overall-completion claim: LDK-3.3/Checkpoint B/final checkpoint remain unchecked pending authorized remote CI evidence; dev merge compatibility and S-1 remain unresolved. No concurrent shared workspace/cache writer, remote CI/Actions/cache service run, actionlint (unavailable), dev up/restart/migrate, browser route-role audit (no UI change), release dispatch, image publication, production deploy, credential rotation/remote validity probe, Git history rewrite, volume deletion/pruning, external DevKit edit, commit or push. Remote CI evidence still required before overall completion.

## S-1.2 execution — 2026-12-05

Separate plan approved for fail-closed MCP secret delivery. Read configuration-management §Configuration Safety, data-governance §Data Handling, ai-agent-governance §4/§6/§7 and supply-chain-security §Build and External Services. Existing `.mcp.json` used unpinned npx mcp-remote and credential literal in argv. Sanitized structural reads only; no credential output/copy/probe. Source from installed mcp-remote 0.17.4 confirmed native placeholder expansion but missing/empty env does not fail closed, so placeholder replacement alone was rejected.

Added `scripts/_kanban-mcp.sh` and one offline fake-npx test. Wrapper requires one HTTPS endpoint and valid nonempty inherited `KANBAN_AI_TOKEN`, rejects before npx with fixed error text, pins mcp-remote@0.17.4, passes literal header placeholder (not shell-expanded secret). `.mcp.json` changes only kanban-ai entry; unchanged endpoint and unrelated entries compared in memory against HEAD. Official harness documentation confirms `CLAUDE_PROJECT_DIR` in spawned environment, not cwd guarantee; config dispatch uses this variable with `bash -u`, verified from non-root cwd. No settings/permissions/global DevKit changes or auto token migration.

Offline contract failed before wrapper, then passed missing/empty/malformed/CRLF/unresolved secret, argument/protocol rejection, exact argv and inherited dummy token assertions. ShellCheck/bash syntax passed after narrow SC2016 comments for intentional literals. Hermetic config/dispatch contract `/tmp/s1-config-contract.log:27` passed. Exact installed substitution function alone extracted into isolated Node vm; missing/empty/present dummy env expansion and log secrecy passed `/tmp/s1-interpolation.log:14`; no package import, native client launch or network involved. Full transport secrecy/auth remains untested; no claim token safe from privileged env readers. Final independent read-only security review found no actionable introduced defect; final offline contract, ShellCheck, bash syntax and whitespace checks passed.

Docs updated with operator-provided environment requirement and remaining rotation/history/transitive limitations. Go/web runtime unchanged: no additional application suite; offline launcher behavior checks are applicable evidence. No real credential supplied, no reconnect, remote CI/deploy, rotation/revocation or Git history rewrite. Owner must rotate/revoke if active; original history remains. Addon still uses main, lock SHA alone not enforcement: installed skills manager clones --depth1 --branch, no immutable tag/ref verified. S-1.2 checked for local implementation; S-1.1/S-1.3 and overall remote-CI checkpoint remain open.

## LDK-D1 dev CLI configuration blocker — 2026-12-05

Read-only actual Compose renders reproduced configuration incompatibility, not merely missing runtime evidence. CLI 0.22.0 selects root followed by standalone dev; root-file-relative paths put API workspace in repo parent and web/Caddy paths outside repo. Production TLS/license/storage mounts merge into dev despite empty dev pooler mounts. With production example env render succeeds but wrong contract remains; with clean process env and --env-file /dev/null merged exit 1 for production-required inputs while standalone exit 0. Existing validator passes because it renders dev independently, not CLI merge.

Only sanitized mount/build fields persisted under `/tmp/ldk-dev-merged-safe.json` and `/tmp/ldk-dev-standalone-safe.json`; no local .env/real secret values inspected, rendered environments saved, service changes or dev data access. Expanded evidence in `tasks/compose-dependency-audit.md` LDK-D1 and `docs/ai-context.md`. No production/dev Compose/global DevKit edits. Runtime solution requires separate decision/approval: supported DevKit file selection or minimal project-owned standalone wrapper; do not use real production inputs as workaround. No new script/application change or redundant suite run for this documentation-only investigation; whitespace checks apply. Remote CI, addon pin and owner rotation remain pending; no publication/deploy/reconnect.

## LDK-D2 standalone dev wrapper — 2026-12-05

Separate implementation plan approved. Added only `scripts/dev-compose.sh` and one offline fixture `scripts/tests/test_dev_contract.sh`; docs/LDK sections updated. Scope follows ai-agent-governance §4/§6/§7, configuration-management §Configuration Safety, testing-standards §Verification report, change-management §Review and Approval. Provider priority reused from validator; one absolute dev file plus explicit null env file. Operator-supplied confirmed project ending -dev, matching interpolation namespace; manual profiles disabled. No destructive/passthrough/migrate operations. Runtime `up` warning discloses dependency migrations/seeds; no runtime authorization inferred.

Fixture RED before wrapper then GREEN. ShellCheck/bash syntax/whitespace passed; read-only review found fixture gaps subsequently fixed: exact ordered dispatch argv/call counts, assert COMPOSE_PROFILES actually unset, fake Docker plugin fallback/exit propagation, isolated PATH containing only whitelisted utility symlinks so host providers cannot be selected. Final follow-up review found no remaining actionable defect. Real clean-env wrapper config --quiet passed exit 0, empty stdout/stderr; no service/volume operation. Production/dev Compose and external DevKit unchanged. README/context/audit record limits: not proof of service readiness, DB migration or reuse of existing volumes. No application suite rerun because wrapper/provider contract is changed boundary; relevant fake integration plus real parser verification performed. No up/ps/logs/restart/migrate real operation, remote CI, rotation/probe, addon changes, commit/push/deploy or cleanup.
