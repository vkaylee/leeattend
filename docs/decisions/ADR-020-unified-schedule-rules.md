# ADR-020: Unified Versioned Schedule Rules & Official-Only Consumers

> Redis heartbeat references in this historical ADR are superseded by [ADR-0006](0006-postgres-runtime-state.md).

| Property | Value |
|---|---|
| Status | Accepted (2026-11-26; implementation in progress) |
| Date | 2026-11-26 |
| Owner | LeeAttend backend, database, and attendance domain owners |
| Scope | Schedule assignment rules, precedence, multi-shift days, worker horizon, replan/swap, and retirement of `employee_shifts` |
| Supersedes / Extends | Extends `ADR-019-schedule-lifecycle.md` |
| Plan | `schedule-unified-option-b.md` |

## Context

`ADR-019` established official immutable `schedule_day_revisions` + `work_segments`, preview/publish/replan/closure lifecycles, and an in-process office publisher worker. Source review of the current implementation (`2026-11-26`) identified structural gaps that prevent safe long-term HRM evolution:

1. **Fragmented assignment sources:** `employee_shifts` (deprecated in SQL comment but still read by resolver, `shift_swaps`, and `assignment_history`), `employee_working_patterns`, `working_pattern_assignment_rules`, and `shift_rosters` each have separate storage, guards, audit trails, and semantics.
2. **Inconsistent rule semantics:** Individual patterns support rotation (`anchor_date`, `cycle_length_days`) and `explicit_off` (`template_id IS NULL`), while assignment rule loader skips `template_id IS NULL` and indexes by weekday only (`schedules.go:964`, `schedules.go:1017`).
3. **Unversioned rules blocked after publish:** Updating/creating assignment rules hits a global lifecycle guard once any official schedule exists (`assignments.go:279`, `lifecycle_guards.go:183`), blocking future rule maintenance without affecting historical revisions. Pattern guard uses `COALESCE(end_date, start_date)` (`lifecycle_guards.go:201`), misrepresenting open-ended rules (`end_date IS NULL`).
4. **Incomplete consumer cutover:** `shift_swaps` creates requests by reading `shift_rosters`/`employee_shifts` while pinning official revisions (`shift_swaps.go:67`, `shift_swaps.go:586`); `attendance.go:337` and `payroll_loader.go:268` still retain legacy unlinked-segment fallbacks; `replan` only allows `status = "work"` (`schedule_lifecycle.go:392`).
5. **Worker reliability & observability gaps:** `ScheduleOfficeProducer.Scan` runs shadow comparison inline and aborts remaining employers on error (`schedule_office_jobs.go:51`, `schedule_shadow.go:101`); scan horizon starts at UTC date rather than location local date (`schedule_office_jobs.go:100`); worker swallows scan/fail/complete/heartbeat errors, does not cancel publication context on lease loss, can record `uuid.Nil` batch ID on `ErrScheduleAlreadyPublished`, and monitor metrics do not reflect `outbox_jobs` (`schedule_office_worker.go:116-164`).

LeeAttend has not yet gone live; dev schema can be redesigned cleanly (phased migrations + controlled dev DB reset when authorized), while preserving external attendance ingestion (`external_attendance_events` → `raw_attendance_logs`) and independent payroll incentive policies.

## Decision

Adopt **Option B: Unified Versioned Schedule Rules** feeding the single official lifecycle (`schedule_day_revisions` + `work_segments`), and retire `employee_shifts`.

### 1. Unified Rule Model (Immutable Versions)

Replace `working_pattern_assignment_rules` and `employee_shifts` (and evaluate consolidating `employee_working_patterns` into personal rules) with:

- **`schedule_assignment_rules`**: stable logical identity (`id`, `name`, `scope_tier` IN `('personal', 'group')`, `created_at`, `archived_at`).
- **`schedule_assignment_rule_versions`**: immutable SCD-like effective-dated versions (`id`, `rule_id`, `version_number`, `effective_from`, `effective_to` nullable = open-ended inclusive, `priority`, `selector_type`, `selector_payload`, `action_type`, `action_payload`, `status`, `created_by`, `created_at`, `reason`).
  - **Editing a rule never mutates a version referenced by published revisions.** Edits create a new version effective on a future date (or supersede an unused version); existing official `schedule_day_revisions` remain untouched.
  - **Open-ended semantics:** `effective_to IS NULL` means valid indefinitely into the future (`date >= effective_from`). Every guard, query, and range check must treat `NULL` as `'infinity'::date`, never as `effective_from`.
  - **Typed selectors:**
    - `scope_tier = 'personal'`: targets an explicit `employment_id`.
    - `scope_tier = 'group'`: targets employer / department / location / tags / employee_number predicates evaluated **as of `business_date`** using effective-dated org history.
  - **Typed actions (no ambiguous `NULL`):**
    - `fixed_shift`: one or more `shift_template_id`s (ordered, non-overlapping concrete intervals on `business_date`).
    - `pattern`: references `working_pattern_id` (+ optional `anchor_date` for rotation patterns; defaults to `effective_from`).
    - `explicit_off`: explicit scheduled day off.
  - **Pattern day semantics:**
    - A pattern detail row with `day_outcome = 'explicit_off'` (or explicit off marker, not omitted row) produces `explicit_off` and blocks fallback.
    - **An omitted day (no detail row for that weekday/cycle day) produces `no_match`**, allowing lower-priority rules/tiers to apply. Absence of a detail never implies day off.

### 2. Precedence & Conflict Resolution

Single resolver (`resolveEffectiveShift`) used exclusively for **preview**, **publication generation**, and **provisional compliance evaluation**:

1. **Tier 1 — `shift_rosters`** (explicit per-`(employment_id, business_date)` override; supports `work` with 1..N shifts or `explicit_off`).
2. **Tier 2 — Personal Rules** (`scope_tier = 'personal'`, matching `employment_id` and `business_date`).
3. **Tier 3 — Group/Org Rules** (`scope_tier = 'group'`, matching predicates as of `business_date`).

Within Tier 2 and Tier 3:
- Filter active versions effective on `business_date`.
- Evaluate matched rules in descending `priority` order:
  - If multiple matching rules share the **same highest priority** and produce a concrete outcome (`work` or `explicit_off`) — or produce conflicting outcomes — return `conflict` (never tie-break silently by `created_at`).
  - If the winning rule yields `no_match` (e.g., pattern has no detail for that day), continue to the next lower priority in the same tier, then to the next lower tier.
  - If the winning rule yields `explicit_off`, stop immediately and return `explicit_off` (blocks fallback).
- If no tier produces an outcome, return `missing` (never converted to `explicit_off`).

**Intentional Behavior Change vs Legacy:**
- Previously: `roster > individual pattern > group rule > fixed (employee_shifts)`.
- Now: `roster > personal rule (fixed + individual pattern) > group rule`.
- Personal fixed shift assignments now override group rules instead of falling behind them. All fixtures and consumers must acknowledge this change explicitly.

### 3. Multiple Independent Shifts Per Business Date

One `(employment_id, business_date)` may have **1..N independent shifts** within a single official `schedule_day_revision`:

- Each shift resolves its effective `shift_version_id` as of `business_date` (or uses pinned `shift_version_id` from roster) and expands all of its `shift_default_intervals`.
- All concrete intervals across all shifts on that `business_date` (and across all employments of the same `employee_id`, including adjacent overnight days) MUST be **strictly non-overlapping** in UTC instant (`scheduled_start_at < other.scheduled_end_at AND other.scheduled_start_at < scheduled_end_at` → `conflict` in preview, rejected in publish/replan).
- `work_segments` links every concrete interval to the single `schedule_revision_id`, recording its own `template_id`, `selected_shift_version_id`, `shift_group_key` (distinct per shift instance within the day, e.g. `employment_id:business_date:shift_index` or `shift_slot_id`), `sort_order`, concrete `scheduled_start_at`/`scheduled_end_at`, day offsets, UTC offsets, and `breaks_snapshot`.
- `schedule_day_revisions.source_snapshot` pins the exact winning `rule_version_id` (or roster ID), `pattern_id`, selected `shift_version_id`s, resolver version, and non-PII org context IDs used at `business_date`.

### 4. Auto-Publication Worker & Local-Date Horizon

- **Future-only local-date rule:** The automated worker (`actor_type = 'system'`, `actor_name = 'schedule-publisher'`) publishes ONLY dates strictly **after today in the employment's effective location timezone** (`business_date > local_today(effective_tz)`), up to the configured future horizon (e.g., end of next month).
- **Today and past dates** are never auto-published by the system worker; they require explicit human publication, `ResolveUnscheduled`, or authorized amendment/replan.
- **Shadow isolation:** Shadow comparison (while retained during rollout) must clamp per-employment date loops to `[GREATEST(start, emp.start_date), LEAST(end, emp.end_date)]` and must never abort enqueue for other employers on error.
- **Worker reliability & observability:**
  - Propagate a cancellable `workCtx` to `PublishScheduleOffice` so lease loss cancels in-flight publication; verify lease fencing before completion.
  - Never record `uuid.Nil` as `batch_id` when a day is already published (record explicit `already_published` outcome or look up existing batch ID).
  - Emit structured logs (zero PII) on every scan, claim, publish, fail, complete, dead-letter, and heartbeat error.
  - Expose real `outbox_jobs` queue depth, oldest pending age, retry count and dead-letter count in monitoring APIs; refresh expiring PostgreSQL worker heartbeats before their observation window expires, following ADR-0006.

### 5. Official-Only Consumers, Replan, Swap, Closure & Payroll Lock

- **Official-only operational reads:** Schedules UI, attendance punching/reprocessing, reports, no-show, leave balance calculation, shift swap, and payroll denominator read exclusively from current `schedule_day_revisions` (`published` / `explicit_off`) + `work_segments`. No silent fallback to on-the-fly rule resolution or legacy unlinked `work_segments`.
- **Provisional compliance only:** `pattern_compliance` uses official revisions where present and may invoke the unified resolver in explicit provisional mode for future unpublished days.
- **Replan:** Supports full day replacement: `work → work` (1..N shifts / multi-segment + breaks), `work → explicit_off`, and `explicit_off → work`. Break timestamps use DST-safe wall-clock resolution matching `localDateTime`.
- **Shift Swap:** Both `CreateSwap` and `ApproveSwap` read and pin official `schedule_day_revisions` (and reject if missing, stale, or in a closed/locked period). Approving atomically supersedes both revisions and creates replacement revisions; remove legacy `employee_shifts` lookup and `shift_rosters` write fallback for managed schedules.
- **Closed Attendance / Locked Payroll (Controlled Reopen):**
  - Any schedule mutation (`publish`, `replan`, `swap`, `resolve_unscheduled`) is blocked if the target `(employer_id, business_date)` falls in a `closed` attendance period or `locked` payroll period.
  - To amend a closed/locked period: authorized actor must first unlock payroll period (if locked, per payroll policy) and **reopen** the attendance period with mandatory reason and audit entry. Prior `attendance_closures` and `attendance_closure_days` remain immutable. After amending revisions and reprocessing attendance, a new numbered closure is created.
  - Standardize lock order across all transactional writers (`publish`, `replan`, `swap`, `resolve_unscheduled`, `close`, `reopen`, `payroll_lock`) to prevent AB-BA deadlocks: `payroll_periods` / `attendance_periods` (employer/month) → `employees` (sorted by ID) → `employment_segments` (sorted by ID) → `schedule_day_revisions`.

### 6. Roadmap Preservation

- **External attendance:** Remains decoupled: `external_attendance_events` → `raw_attendance_logs` (immutable raw timestamps & source timezone metadata) → pairing against published `work_segments` (or unscheduled queue for manager reconciliation via `ResolveUnscheduled`). Late punches after closure remain ingestible and raise reconciliation signals.
- **Incentives:** Remain an independent payroll domain (`incentive_policies` / effective-dated employee & department incentive assignments evaluated in payroll engine), not merged into `schedule_assignment_rules`.

## Alternatives Considered

- **Option A (Keep separate sources):** Smaller initial diff, keeps `employee_shifts` and `working_pattern_assignment_rules` separate. Rejected for 3–5 year horizon because dual guards, dual precedence semantics, and separate audit models already caused drift (rotation/off gaps, global guard deadlocks, swap mismatch) and app is pre-go-live.
- **General-purpose rule DSL / event-sourced engine:** Rejected as over-engineering (YAGNI); typed PostgreSQL tables + deterministic Go resolver cover HRM requirements cleanly.

## Acceptance Fixture Matrix (Target Semantics)

| # | Scenario | Inputs | Expected Resolver / Lifecycle Outcome |
|---|---|---|---|
| F1 | Personal fixed vs Group rule | Personal fixed shift S1 + Group rule priority 100 → S2 | `work` S1 (Personal tier beats Group tier; **intentional change vs legacy**) |
| F2 | Roster explicit off vs Personal rule | Roster `explicit_off` + Personal fixed S1 | `explicit_off` (Roster beats Personal; blocks fallback) |
| F3 | Group tie at highest priority | Group rule A (prio 50 → S1) + Group rule B (prio 50 → S2) | `conflict` (blocked from publish; no `created_at` tie-break) |
| F4 | Winning rule `no_match` fallback | Group rule A (prio 50, pattern omits Sun) + Group rule B (prio 10, Sun → S2) | `work` S2 (`no_match` falls through to lower priority) |
| F5 | Winning rule `explicit_off` blocks fallback | Group rule A (prio 50, Sun = `explicit_off`) + Group rule B (prio 10, Sun → S2) | `explicit_off` (does NOT fall through) |
| F6 | Open-ended rule ended later | Rule v1 (`2026-01-01..NULL` → S1), published Jan; Rule v2 (`2026-02-01..NULL` → S2) | Jan revisions stay S1; Feb preview/publish gets S2; no guard blocks creating v2 |
| F7 | Multi-shift non-overlapping day | Morning S1 (`06:00–10:00`) + Evening S2 (`16:00–20:00`) on same `business_date` | Single `schedule_day_revision` (`published`) with segments from both shifts, distinct `shift_group_key` |
| F8 | Multi-shift overlapping day / cross-employment | S1 (`08:00–17:00`) + S2 (`16:00–20:00`) or overnight prev-day overlap | `conflict` in preview; rejected on publish/replan |
| F9 | Rotation pattern in group rule | Group rule → 4-day rotation (`anchor_date = 2026-01-01`) | Deterministic `cycle_day = mod(business_date - anchor_date, 4)` |
| F10 | Worker local-date cutoff | Employer in `Asia/Ho_Chi_Minh` (`UTC+7`), UTC `2026-06-01 18:00` (local `2026-06-02 01:00`) | Worker auto-publishes starting `2026-06-03` (`> local_today`), skips `2026-06-02` |
| F11 | Replan work ↔ off | Revision v1 (`published`, 2 segments + breaks) replanned to `explicit_off`, then back to `work` | v1 `superseded`, v2 `explicit_off`, v3 `published`; all prior revisions immutable |
| F12 | Swap on rule-generated official day | Emp A (`published` via group rule S1) swaps with Emp B (`published` via pattern S2) | Create pins both revision IDs; Approve atomically supersedes both and creates swapped revisions; stale revision rejected |
| F13 | Closed attendance / locked payroll | Period closed or payroll locked | Publish/replan/swap rejected (`ErrScheduleLockedPeriod`); allowed only after authorized unlock + reopen; old closure immutable |
| F14 | Unscheduled external punch | Punch arrives on `missing` day | Raw log ingested; flagged unscheduled; `ResolveUnscheduled` publishes official revision + pairs + recalculates |

## Security, Operational & Migration Impact

- **Security:** Keep server-derived actor metadata, business-date RBAC scoping, and zero PII in snapshots/logs/outbox payloads.
- **Migration (Pre-Go-Live Dev Only):** Implement clean phased SQL in `apiserver/migrations/phases/` and `phased_schema_contract.sql`. Dev DB reset executes ONLY after explicit user confirmation on dev target; never applied to staging/production.
- **Verification Gate:** Unit tests alone are insufficient. Completion requires `leedevkit test all --json` (including `int-api` PostgreSQL integration + concurrency tests + `e2e-web`), OpenAPI contract validation, and multi-role Playwright UI audit.
