# Frontend: zero lint warnings

Status: Blocked (manual UI acceptance pending). Lint target and automated web checks passed; manual browser verification was blocked by HTTP 502 from `http://caddy/login`. Do not treat automated mock-backed E2E as equivalent to the planned route × role browser checks.

## Goal and baseline

Reach **0 ESLint errors and 0 warnings** in the configured `webdashboard/src` scope, keeping production/test type checks and full web regression green. Baseline: commit `695a6a731`; `.test_logs/infra-799070993/web-linting.log:472` reports **213 warnings across 99 files**. Existing full regression passed; no new test run is claimed for this planning-only change.

| Warning family | Count |
| --- | ---: |
| Complexity 50; function length 26; file length 12 | 88 |
| Unnecessary conditions 57; non-null assertions 8; nullish operators 4 | 69 |
| Type assertions 9; void callbacks 10; boolean conversion 1 | 20 |
| Forbidden raw typography elements | 20 |
| Mixed component exports 6; parameter count 3; literal query keys 2 | 11 |
| Effect state resets 3; deprecated chart `Cell` 2 | 5 |
| **Total** | **213** |

## Constraints

- Preserve API payloads, query-key tuples/cache invalidation, authorization, UI semantics/layout, loading/empty/error states, and form dirty/reset behavior. No backend/dependency changes unless separately justified and approved.
- Do not disable rules, add lint ignores/suppressions, raise thresholds, introduce `any`/double casts, weaken tests, or move code into lint-exempt paths. Existing suppressions remain unchanged. New modules must satisfy their own configured limits: complexity <=10, function <=150 counted lines, applicable file <=200 TS / <=300 TSX, parameters <=4.
- Remove a null guard only after checking the real response contract; model nullable boundary inputs explicitly when backend responses can omit fields. Preserve intentional empty-string/zero handling; never replace every `||` with `??` blindly.
- Apply **coding-standards §2** (focused responsibilities/dead code), **development-workflow: behavior-verification loop**, **testing-standards: Select and run checks / Coverage and test quality**, and **design-rules: Reuse and Accessibility / Layout and States**.
- Use global `leedevkit`; run test/build/cache writers serially. Keep `tasks/compose-dependency-audit.md` untouched. Commit, push, and deploy require separate authorization.

## Ordered implementation batches

Batches 2–4 follow inventory and can be reviewed independently; tests/builds remain serial. Fold payroll selection narrowing (3) into its structural change (6) where separating them would duplicate work. Session lifecycle (5) precedes editor decomposition (6). Final verification (9) follows every completed code batch. Each numbered item is a workstream, split into focused file-level changes rather than one broad patch.

1. **Refresh inventory.** Run `leedevkit test web --lint-only --json`; reconcile file/rule counts against 213. Track actual warning deltas per batch.
2. **Mechanical fixes and typography (40 findings).** Remove redundant casts/coercion; add block bodies to void callbacks, especially `break-config-section.tsx`. Replace 20 forbidden elements with `Typography`, including test mocks. Preserve tags/classes/IDs and heading levels; check its default paragraph margin, line-height and color. Verify affected components.
3. **Nullable and selection contracts (69).** Audit API adapters and monitoring/payroll/leave/employee/shift consumers. Replace payroll's 8 non-null assertions with a narrowed selected-context boundary. Test loading/errors, absent selection/collections and null vs empty string vs zero. No invented fallback values.
4. **Module/API boundaries (11).** Move non-component exports from `dashboard-hr-shared.tsx`, `lifecycle-assign-modal.tsx`, `command-palette.tsx` into feature-owned modules. Replace two literal query keys through existing factories without changing tuples. Convert `fetchPayrollImpact`, `payrollKeys.impact`, `fetchSchedules` to typed options objects; migrate all callers/tests atomically, preserving defaults and wire requests. Extend query-key/API tests.
5. **React session lifecycle (3).** Replace effect resets in `use-export-dialog.ts`, `role-form-modal.tsx`, `work-policy-version-editor.tsx` with explicit session/editor identity and initialization boundaries. Characterize reopen, role/version switching, dirty edits, refreshed revisions, failed/retried exports and in-flight completions first. Existing export reopen test only opens an initially closed idle dialog; add failure-then-reopen coverage. No timer-based warning bypass.
6. **High-risk structural refactors (part of 88).** Payroll: separate queries/selection, typed mutation inputs, group-create form and policy fieldsets/pay-basis transitions. Schedule lifecycle: separate publish/replan/evidence orchestration from views; retain scope, payload hash and idempotency invariants. Employee detail: extract hero/actions/navigation from route/data host. Shift/pattern editors: reuse existing editor/calendar hooks, extract headers/toolbars rather than add controllers. Test drafts, pending/errors, validation and payloads; every original/extracted module must satisfy lint.
7. **Remaining structural findings (rest of 88).** Cover dashboard/reports/approvals/personnel/ESS/settings, responsive-table/toolbar/header, API error/upload/termination helpers, navigation and Excel builder. Extract coherent columns/sections/pure decisions; reuse canonical helpers, preserve exports, avoid generic frameworks. Map every finding, including one-off warnings, to a focused change.
8. **Deprecated charts (2).** Inspect installed Recharts types and official matching-version docs before replacing `Cell` in `executive-cost-panel.tsx`, `recruitment-source-tabs.tsx`. Preserve item colors, selection, tooltip/legend, empty/accessibility states. Extend chart tests; structural chart fixes belong to batch 7.
9. **Final verification and review.** Per code batch: affected tests, lint and both type checks; full web regression before declaring completion. Final commands below run serially; inspect per-phase logs and review behavior drift/suppressions/dead code. Before browser tests, prepare route × role matrix and select documented least-privileged dev account. Check affected desktop layouts, console and network; mask PII/secrets.

```sh
leedevkit exec webdashboard -- bun run lint:only --max-warnings=0 src
leedevkit exec webdashboard -- bun run type-check
leedevkit exec webdashboard -- bun run type-check:test
leedevkit test web --json
git diff --check
```

## Recorded progress

- Strict lint reached 0 errors and 0 warnings; `71e1ab26e` configures the standard lint wrapper with `--max-warnings=0`.
- Both type checks passed. `leedevkit test web --json` passed its unit, integration and lint phases: 3,018 unit tests passed; browser integration reported 63 passed and 22 viewport-conditional skips. The browser tests are mock-backed, not live API or route × role authorization evidence.
- Manual acceptance remains open: Playwright MCP received HTTP 502 from `http://caddy/login` on two attempts. The viewport was 1920×1080; no authenticated route × role or full viewport acceptance was completed.

## Done when

Strict ESLint exits 0 with **0 errors / 0 warnings**; both type checks pass; full web unit/integration/E2E and i18n pass; no newly skipped/weakened tests; configured device skips are reported explicitly; affected UI contracts are verified. Any unavailable verification remains incomplete, not a pass. Implementation batches need approval; commit/push require their own request.
