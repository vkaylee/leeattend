# ADR-018: Infrastructure Job Truth and Reconciliation

> Redis transport decisions in this historical ADR are superseded by [ADR-0006](0006-postgres-runtime-state.md).

- **Status:** Accepted
- **Date:** 2026-08-10
- **Author:** Lee + AI
- **Domain:** Background jobs, imports, reports, and `/infra/monitor`

## Context

Historically, volatile transport counters and best-effort metadata could disappear or diverge from accepted jobs, while an SSE connection could stay open without fresh snapshots. ADR-0006 subsequently retired Redis delivery and cache. The durable-ledger, idempotency, fencing and truthful-observation decisions below remain applicable; this document is not a current service inventory.

The operational failure mode is silent ambiguity: an operator sees zero, empty, or live-looking data without being able to determine whether there is genuinely no work, a dependency is unavailable, a worker died between transitions, or a record was lost.

## Decision

PostgreSQL is the authoritative source of infrastructure job lifecycle and current outbox delivery, per ADR-0006.

Every accepted asynchronous job must have a durable record before worker delivery. Every lifecycle mutation must be represented by an append-only event and an idempotent state transition. The ledger vocabulary includes the following states; task-specific transitions must follow the current implementation rather than instantiate every historical state:

```text
dispatching -> queued -> processing
                       ├-> completed
                       ├-> failed
                       ├-> retryable -> queued
                       ├-> dead_letter
                       └-> lost
```

A job may be delivered more than once. Handlers must therefore remain idempotent, and stale workers must be fenced from committing after lease ownership changes.

The monitor API must use one snapshot builder for REST and SSE. Snapshot responses include freshness, data quality, unknown fields, dependency error codes, reconciliation counts, and an ordered event/sequence identifier. Missing or failed sources are never converted to zero.

## Durable record requirements

`infra_job_records` stores only operational metadata:

- stable job ID and optional parent/batch ID;
- task type/priority within the single implicit organization;
- current state, attempt count, lease owner/deadline, and next retry time;
- created/queued/claimed/finished timestamps;
- sanitized error code and summary;
- request ID, trace ID, and payload hash;
- encrypted replay envelope only when the task is explicitly approved for replay.

`infra_job_events` is append-only and stores transition type, previous/new state, attempt, actor/worker identity, correlation IDs, sanitized reason, and event timestamp. Raw payloads, tokens, passwords, and T1/T2 data are not written to logs or returned by monitor list endpoints.

Retention and purge must be implemented as an audited housekeeping operation. Any replay capability requires authorization, encryption-key management, payload minimization, and a documented retention period.

## Transition invariants

1. A job cannot become `queued` unless its durable record exists.
2. Only the current lease owner/fencing token may renew or complete a processing job.
3. A terminal transition is idempotent and cannot be overwritten by a stale attempt.
4. Retryable transitions persist next-attempt metadata before requeue.
5. A popped-but-unclaimed job is recoverable by reconciliation.
6. A job that cannot be recovered is explicitly marked `lost`; it is never represented as an ordinary zero/empty dashboard state.
7. Parent jobs aggregate child outcomes by stable child identity; duplicate callbacks do not overcount.
8. Business authorization remains explicit at the handler boundary; no client-selected organization or workspace scope is part of job identity.

## Rollout and compatibility

The original transport/ledger dual-read rollout and UI flag sequence are superseded by ADR-0006's coordinated cutover; do not implement them as pending work. Reconcile outstanding legacy state before switching writers, preserve durable records, and follow the current cutover/rollback SOP. Reports are synchronous, not queued parent/child jobs.

The cursor-compatibility proposal below is historical, not approval to reintroduce fields absent from the current OpenAPI contract:

The existing numeric jobs cursor remains temporarily supported. The opaque composite cursor is introduced additively as `cursor_token`/`next_cursor_token` and becomes the frontend default before the numeric cursor is deprecated. No existing monitor field is removed in the first API version.

## Consequences

### Positive

- Operators can trace a job from creation through recovery or loss.
- Worker crashes and interrupted delivery become recoverable, measurable states.
- REST and SSE have consistent semantics.
- UI consumers can distinguish no data from unavailable data.
- Retry, DLQ, duplicate, and reconciliation behavior becomes testable and auditable.

### Costs and risks

- PostgreSQL writes increase for job creation and transitions.
- Schema, worker, import, report, API, and frontend changes must be rolled out in order.
- Replay envelopes require careful encryption, access control, retention, and key rotation.
- Existing Redis-only records require a migration/reconciliation policy; records that cannot be reconstructed must be reported as historical unknowns rather than fabricated as completed.

## Rejected alternatives

- **Redis as the authoritative ledger:** rejected because queue pop, TTL expiry, counter loss, and partial writes make historical reconstruction impossible.
- **UI-only hardening:** rejected because a truthful UI cannot infer jobs that were never durably recorded.
- **SSE-only freshness:** rejected because a connected transport does not prove that a valid, current snapshot was received.
- **Unbounded event sourcing of business payloads:** rejected for PII, retention, and storage reasons; only sanitized operational events are retained.

## Verification gate

This ADR's acceptance requires migration recovery, queue crash/restart recovery, PostgreSQL failure behavior, monitor REST/SSE consistency and browser-visible stale/degraded states, covered by applicable repository-wrapper integration and E2E checks. Structured telemetry must demonstrate request/trace/job correlation without PII. Retired report-worker recovery is not a current gate; synchronous report behavior remains separately tested. Current evidence and unresolved live browser/import acceptance remain in the [migration record](../plans/redis-to-postgres.md); this edit does not mark them passed.
