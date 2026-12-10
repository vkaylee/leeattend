# Documentation cleanup after PostgreSQL cutover

Status: Completed (2026-12-10); remaining documentation cleanup verified. Runtime live acceptance remains separate and incomplete.

## Context and boundaries
Remove obsolete runtime instructions from current documentation so agents do not revive retired infrastructure. Keep concise decision history, recovery warnings and migration acceptance evidence. This is documentation-only: no code/configuration/rule changes, runtime operations, data/volume deletion or commit/push.

Applicable Rule IDs: `documentation-policy.md §Status / §Truth and links / §AI context`; `architecture-governance.md §2 Architecture Decision Records`; `development-workflow.md §Behavior-verification loop`; `testing-standards.md §Select and run checks`.

## Approved work
- [x] Inventory current, historical and safety-related references, including new untracked docs.
- [x] Remove retired report transport examples from API reference; current reports are synchronous, imports use requester-scoped polling.
- [x] Reconcile obsolete infrastructure instructions in active plans without closing unrelated work. User explicitly requested document edits on 2026-12-10; earlier delegated worktree denials remain historical.
- [x] Condense ADR/audit/task sections, preserving ledger/schedule decisions and DevKit evidence/anchors. Archive the wholly superseded standalone-only proposal; update inventory and relative links. Preserve earlier archived tenure evidence.
- [x] Preserve ADR-0006, cutover/rollback and replay-retention guidance, plus all evidence and live blockers in [migration record](../../plans/redis-to-postgres.md).
- [x] Check whitespace, remaining references, changed local links/anchors and documentation-only scope; report results.

## Verification
Use `git diff --check`, bounded `rg` searches and review changed links/anchors. No dedicated Markdown/link checker was found. No runtime suites for prose-only changes (`development-workflow.md:15`); existing integration evidence is unchanged. Browser and live accepted-import verification remain blocked; this cleanup cannot close them.

## Partial verification evidence (2026-12-06)
- `git diff --check` passed. Changed local Markdown links resolve to existing files; the live-acceptance heading and API historical heading remain present. Searches confirm retired report endpoint examples are absent from the API reference.
- Non-Markdown diff SHA-256 before/after remained `402fc3cea1784f8a5d6c2ad9c78790ae444f49dda8d6ca070cda504646e9388a`; existing runtime changes were not modified.
- Remaining intentional references: ADR-0006 rationale and recovery warnings, migration evidence, historical tenure/single-DB test commands and CHANGELOG. Remaining stale active-plan, ADR-018/020, audit and task directions are not accepted as clean: delegated main-workspace writes were denied by worktree isolation. No permission/configuration changes or alternate-path retries were attempted.
- Additional retired report-route assertion found in `docs/decisions/0005-single-organization-schema-cutover.md`; not changed in that partial pass.

## Completion evidence (2026-12-10)
- Removed obsolete report-route preservation, optional security backends, transport-client ownership, dual-read rollout, limiter datastore and TLS setup instructions. Kept concise historical context and applicable recovery warnings.
- Updated REST/SSE documentation entrypoints. Concurrent native DevKit/Compose work was already present, including updated `docs/ai-context.md`; did not overwrite or certify that separate work. Only targeted historical dependency paragraphs in `tasks/compose-dependency-audit.md` changed; LDK-5/D1/D2/D3 headings and evidence remain.
- Archived the superseded standalone-only proposal with corrected relative ADR links and inventory entry. Kept mixed active/historical documents in place.
- Whitespace and changed local links/anchors checked; targeted search finds no retired report endpoint instructions in active docs. Remaining Redis references are explicit history, rejected alternatives, migration evidence or safety guidance, not active service setup.
- No application/configuration/runtime edits or tests in this docs-only pass; no commit/push. The migration's browser and live import-write blockers remain unchanged.
