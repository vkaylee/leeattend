# Documentation cleanup after PostgreSQL cutover

Status: Blocked (2026-12-06); partial documentation cleanup verified, remaining edits denied by worktree isolation.

## Context and boundaries
Remove obsolete runtime instructions from current documentation so agents do not revive retired infrastructure. Keep concise decision history, recovery warnings and migration acceptance evidence. This is documentation-only: no code/configuration/rule changes, runtime operations, data/volume deletion or commit/push.

Applicable Rule IDs: `documentation-policy.md §Status / §Truth and links / §AI context`; `architecture-governance.md §2 Architecture Decision Records`; `development-workflow.md §Behavior-verification loop`; `testing-standards.md §Select and run checks`.

## Approved work
- [x] Inventory current, historical and safety-related references, including new untracked docs.
- [x] Remove retired report transport examples from API reference; current reports are synchronous, imports use requester-scoped polling.
- [ ] Reconcile obsolete infrastructure instructions in active plans without closing unrelated work — delegated edits blocked; no retry through another execution path.
- [ ] Condense historical sections — tenure/standalone/single-DB sections updated; ADR/audit/task edits remain blocked. Archived superseded tenure plan and retired worker slice; inventory and local links updated. A short tenure-plan pointer preserves an inbound reference in a blocked file.
- [x] Preserve ADR-0006, cutover/rollback and replay-retention guidance, plus all evidence and live blockers in [migration record](redis-to-postgres.md).
- [x] Check whitespace, remaining references, changed local links/anchors and documentation-only scope; report partial result.

## Verification
Use `git diff --check`, bounded `rg` searches and review changed links/anchors. No dedicated Markdown/link checker was found. No runtime suites for prose-only changes (`development-workflow.md:15`); existing integration evidence is unchanged. Browser and live accepted-import verification remain blocked; this cleanup cannot close them.

## Partial verification evidence (2026-12-06)
- `git diff --check` passed. Changed local Markdown links resolve to existing files; the live-acceptance heading and API historical heading remain present. Searches confirm retired report endpoint examples are absent from the API reference.
- Non-Markdown diff SHA-256 before/after remained `402fc3cea1784f8a5d6c2ad9c78790ae444f49dda8d6ca070cda504646e9388a`; existing runtime changes were not modified.
- Remaining intentional references: ADR-0006 rationale and recovery warnings, migration evidence, historical tenure/single-DB test commands and CHANGELOG. Remaining stale active-plan, ADR-018/020, audit and task directions are not accepted as clean: delegated main-workspace writes were denied by worktree isolation. No permission/configuration changes or alternate-path retries were attempted.
- Additional retired report-route assertion found in `docs/decisions/0005-single-organization-schema-cutover.md`; not changed in this partial pass. Full docs cleanup remains incomplete.
