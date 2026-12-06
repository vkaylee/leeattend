# Background Worker Runner

## Scope

LeeAttend runs background work inside the Go `apiserver` process. PostgreSQL stores durable work, authentication state, rate limits, and worker heartbeats. No separate worker container or Rust runtime is part of the current deployment.

## Runtime topology

```text
HTTP request
  ├─ PostgreSQL outbox_jobs
  │    └─ ScheduleOfficeWorker
  │         ├─ claim with FOR UPDATE SKIP LOCKED
  │         ├─ lease heartbeat and fencing token
  │         ├─ publish official schedule work
  │         └─ complete, retry, or dead-letter
  └─ PostgreSQL durable import work
```

`organization_settings` is singleton organization context. Job identity does not contain a client-selected workspace or tenant ID. Business authorization still uses authenticated identity, permissions, ownership, employer, department, and employment boundaries.

## PostgreSQL schedule outbox

### `ScheduleOfficeWorker`

Source: `apiserver/internal/service/schedule_office_worker.go`.

- Scans the bounded schedule horizon on startup and every 15 minutes.
- Claims `ScheduleOfficeCoverageRefresh` jobs through `ScheduleOfficeOutboxStore`.
- Uses a five-minute lease and one-minute heartbeat.
- Validates payloads before publication.
- Publishes official schedule work through the schedule repository.
- Completes only while the lease token is still valid.
- Routes malformed payloads, publisher failures, and lease loss through the failure path.
- Publishes and removes worker heartbeats during lifecycle changes.
- Shuts down through the application hook and drains the active processing path.

### Outbox invariants

Source: `apiserver/internal/repository/outbox.go`.

- Enqueue is durable in PostgreSQL before work is considered accepted.
- `ClaimScheduleOfficeJob` uses a transaction and `FOR UPDATE SKIP LOCKED`.
- Pending jobs and expired processing leases are claimable.
- Each claim increments attempts and receives a UUID lease token.
- Heartbeat, completion, and failure require the current lease token.
- Failed jobs retry with bounded backoff; exhausted jobs become `dead_letter`.
- Dedupe keys prevent duplicate schedule coverage work.
- A stale worker cannot complete a job after lease ownership changes.

PostgreSQL schedule revisions, publication batches, evidence, and audit rows remain business truth. The outbox is transport/work scheduling, not the schedule lifecycle ledger.

## Reports and imports

XLSX report exports are generated synchronously. Import work uses durable PostgreSQL jobs; progress reflects committed work.

## Replay retention

Import workbooks and termination replay files are encrypted using the configured application key. Completed jobs retain replay files for 24 hours; the worker checks an explicit PostgreSQL completion record and removes at most 100 files per hourly pass inside the configured `storage/imports` directory. Orphaned, failed and dead-letter files are never automatically deleted: inspect job history and obtain operator authorization before resolving them. Keep historical encryption keys until associated work is resolved. Deploying code does not authorize executing cleanup against the existing dev stack.

## Shutdown and recovery

The application registers worker shutdown hooks. A worker crash or expired lease makes eligible PostgreSQL schedule work claimable by a later scan. Lease fencing prevents stale workers from committing terminal state. Operators must preserve job IDs and event history, avoid manual deletion of PostgreSQL job or ledger rows, and use the infrastructure reliability runbook for reconciliation, retry, and dead-letter incidents.

## Security and data handling

Job payloads and operational logs must contain only minimized identifiers and required business fields. Never write passwords, tokens, raw attendance rows, email addresses, phone numbers, salary data, or unmasked PII to job payloads, logs, monitor responses, or replay material. Authorization is checked at the application boundary; clients cannot select organization scope.

## Verification

Run focused tests for:

- outbox deduplication, claim ordering, lease heartbeat, stale-lease fencing, retry backoff, and dead-letter transitions;
- schedule worker malformed payload, publisher failure, lease loss, startup scan, and shutdown;
- employee import retry and crash recovery;
- auth revocation, login limiting, rate limiting, and monitor freshness/degraded states.

Then run the applicable full LeeDevKit target. Inspect per-phase logs; a final green summary alone is not sufficient evidence.
