# Documentation history cleanup

Status: Completed (first batch)

## Scope

Reduce historical plan noise without losing evidence or hiding files from security searches. Preserve `tasks/compose-dependency-audit.md` and all unresolved work. Apply `ai-agent-governance.md` sections 1, 4 and 6 and `documentation-policy.md` sections Status, Truth and links, and AI context.

## Proposed first batch

- [x] Rechecked reported status and workspace references; moved `documentation-consolidation-plan.md`, `dsm-window-manager-plan.md`, and `go-domain-id-safety-plan.md` from `docs/plans/` to `docs/archive/plans/` with historical notices.
- [x] Updated `docs/documentation-inventory.md`; preserved the Go ADR reference and substantive content.
- [x] Reviewed `tasks/payroll-impact-fingerprint-evidence.md` and `tasks/work-policy-reconciliation-evidence.md`: the first records deferred resource limits, the second records a reconciliation decision. Both remain in place with historical-context notices; their old simulation and reconciliation claims conflict with the later v2 plan and must not be treated as current contracts.
- [x] Kept mixed, blocked, active and uncertain documents in place. Later follow-up linked the missing `abstract-orbiting-blossom.md` pointer to ADR 0005 without claiming it is the missing file.
- [x] Existing `docs/ai-context.md` and `docs/documentation-policy.md` already demote archive content and limit plan loading. No ignore configuration or security scan exclusions changed.
- [x] Verified notice targets, absence of old full-path references, preserved original content against `HEAD`, whitespace in new files and `git diff --check`. No application tests run for documentation-only changes; existing Compose audit modification remains untouched.

## Follow-up inventory (2026-12-14)

- Archived `work-policy-configuration-plan.md` (superseded transitional pieces) and `work-policy-v2-refactor.md` (reported completed). Commit `44918c31f` contains v2; the original review/commit wording remains historical, not proof of independent review. Preserved unchecked migration, parity, cutover, UX and measurement requirements for individual disposition; no new pass is claimed. Updated references and notices.
- Keep the `docs/plans/employee-tenures.md` compatibility pointer and its consumers. Keep blocked/mixed records, including `redis-to-postgres.md`, `employee-tenure-task5.md`, `single-db-unification-plan.md`, `database-schema-cleanup-plan.md`, `standalone-db-pool-unification.md`, `retire-agent-main-log-pull.md`, and phase E/F acceptance evidence.
- Replaced the missing archive pointer with a link to accepted ADR 0005 while preserving the missing path as historical context. Updated documentation navigation and agent context to distinguish plans from current truth and the inventory from a live index.
- Updated `tasks/frontend-zero-lint-plan.md` to record the passing automated checks and blocked manual browser acceptance. Two transitional evidence files now warn about historical contracts without hiding deferred work.

Further moves or deletion require an explicit, separately reviewed list. Document statuses are reported by the files, not independent confirmation of all historical implementation or acceptance.
