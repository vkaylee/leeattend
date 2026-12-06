# Infrastructure Job Reliability Runbook

## Current sources

`/infra/monitor` reads PostgreSQL queue/heartbeat snapshots and the durable job ledger. REST and SSE share snapshot construction. A connected SSE socket alone does not establish fresh data. Missing sources remain unavailable, not zero or healthy. Schedule jobs use `ScheduleOfficeWorker`; `EmployeeImportWorker` handles only `employee_import` and `bulk_termination`. XLSX reports are synchronous HTTP responses, not parent/child queued jobs.

## First response

1. Record snapshot time, freshness/data-quality state, dependency error codes and affected job IDs. Capture no raw payload, account identifiers or personnel data.
2. Compare `outbox_jobs` state/attempts/lease with `infra_job_records`, `infra_job_events` and, for imports, `attendance_import_jobs`.
3. Inspect worker heartbeat age. Heartbeat liveness is not proof that a job still owns its lease.
4. Preserve rows, replay files and event history. Do not delete queue/ledger rows or mark work completed manually.

## Failure and recovery

| Symptom | Action |
| --- | --- |
| Unavailable overview or stale SSE | Check PostgreSQL connectivity and sanitized server errors; compare REST freshness. Do not infer zero backlog from absent metrics. |
| Processing job with expired lease | Allow the matching type-filtered worker to reclaim it. Fencing prevents the stale lease owner from committing effects. |
| Import retry pending | Inspect attempt count and sanitized error code; automatic retries wait one minute. Claims stop after five attempts; exhausted work becomes dead-letter. |
| Import progress stops after restart | Preserve encrypted replay and keys. Employee imports resume from committed `processed_rows`; chunk effects and checkpoint commit together. Bulk termination commits all effects and final state in one fenced transaction. |
| Dead-letter import | Diagnose validation, storage, key or database failure before operator-approved replay. No generic retry/chunk-finalizer endpoint exists; do not invent one or reset rows blindly. |
| Queue/ledger mismatch | Preserve evidence and reconcile under maintainer approval. Schedule outbox records may not have a matching import ledger row; do not fabricate missing history. |
| Filtered job absent | Compare actual source and pagination/filter limits; an empty page does not establish global absence. |

## Replay retention

Files are encrypted under the configured application key in the persistent imports directory. Completed imports remain for 24 hours after durable completion. Hourly cleanup handles at most 100 candidates, confined to matching job filenames in that directory. Orphaned, failed and dead-letter files require operator reconciliation and are never automatically removed. Preserve historical keys while recovery still needs them. Shared durable storage is required before scaling beyond the single-node appliance.

## Security and rollback

Search logs by job/request/trace IDs and sanitized error codes, never by tokens, passwords, emails, phone numbers or raw replay contents. After new PostgreSQL auth/job writes, prefer roll-forward; restoring old Redis code without reconciliation can restore revoked access or lose work. Never drop the ledger/state schema as an initial recovery action. Follow [ADR-0006](../decisions/0006-postgres-runtime-state.md) and the cutover SOP.

## Verification

Use disposable integration fixtures for concurrent claims, retry/reclaim, stale-worker fencing, atomic checkpoints, termination races and database failures. Live desktop role checks must verify allowed and denied actions plus console/network evidence. Mock-backed frontend E2E is not proof of live API recovery.
