# ADR-0006: PostgreSQL runtime state; retire Redis

- Status: Accepted; implementation, automated gates and live API smoke verified; browser network and live import-write acceptance remain blocked (2026-12-06)
- Date: 2026-12-05
- Owner: LeeAttend maintainers
- Supersedes: Redis transport/cache portions of ADR-018 and Go stack/deployment descriptions

## Context
The pre-live single-organization appliance already depends on PostgreSQL. Redis adds separate availability, auth consistency and operational requirements; import producers lack a functioning corresponding Go consumer. Reports already export synchronously. Remove the dependency without inventing a generic Redis-compatible store or changing unrelated business rules.

## Decision
Use PostgreSQL typed state and existing `pgx` transactions. A monotonic `users.auth_version` in signed JWTs replaces timestamp revocation; issuance and revocation lock the same user, refresh rotation is atomic, and reset-token SHA-256 verifier consumption commits with password/session updates. Reject unverifiable auth and limiter state with a typed service-unavailable response, not fail-open or process-local fallback.

Use atomic expiring buckets for HTTP/login limits, HMAC-SHA256 with existing `IDENTITY_LOOKUP_HMAC_SECRET` and distinct domains; require at least 32 bytes consistently across instances. Preserve current thresholds and fixed-window behavior. Check expiry in queries and purge in bounded batches; do not expose email/IP/token material.

Adapt existing type-filtered outbox/lease/fencing patterns for actual import and termination consumers. Keep domain effects and progress idempotent/fenced; queue payloads contain minimized references, not spreadsheet rows or sensitive notes. Use existing persistent storage within the single-node appliance ceiling. Durable job/event records and expiring worker heartbeats drive REST/SSE monitoring; missing sources remain unavailable, never fabricated zero/healthy.

Completed replay files remain encrypted for 24 hours after durable completion, then hourly bounded cleanup removes at most 100 files from the configured imports directory. Orphaned, failed and dead-letter replays require operator reconciliation; cleanup never removes them. Retain encryption keys while any replay still needs recovery. This retention policy was approved on 2026-12-06.

## Alternatives and consequences
- Redis dual writes rejected: no production rollout overlap is required, and consistency/reconciliation would add transient complexity.
- In-memory limiter rejected: limits would differ by instance and restart.
- Generic SQL key/value store and new queue framework rejected: typed state and current outbox suffice.

Fewer services and cross-store partial writes; more PostgreSQL reads/writes, cleanup and hot-bucket contention. Verification must include concurrent atomicity, bounded query deadlines, recovery and failure behavior, not only mocks. HMAC secret rotation resets limiter identities and must be coordinated. Existing feature-flag in-memory caching remains unchanged.

## Migration, recovery and security
Add tracked schema upgrades after the five baseline phases for both new and existing databases; never replay fresh baseline or reset business data. Do not erase actual Redis/dev volumes. Old JWTs without auth version will be invalid: runtime cutover needs separate operator confirmation of sign-in and outstanding reset/lockout/job disposition. Quiesce old API/workers, reconcile/drain work, apply upgrades, start one new version; no mixed versions.

Last simple rollback point is before new auth/job writes. After that, roll forward or reconcile state before restoring old code; blindly restarting the Redis implementation can restore revoked access or lose work. Preserve schema/data on recovery; no destructive down migration is required. Deployment, restart, secret changes and deleting state are not authorized by implementation approval.

## Acceptance
No active Redis package/env/service/API contract; full API integration, web/E2E, Compose and generated-contract checks pass. Actual dev route/role checks require separately authorized runtime; unavailable verification is reported incomplete. Current operations docs must match PostgreSQL reality while historical decisions retain explicit superseded context.
