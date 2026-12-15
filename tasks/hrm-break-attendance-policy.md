# HRM Break Attendance Policy Implementation

- `coding-standards.md`: preserve contracts, avoid duplicate policy logic, no dead code.
- `development-workflow.md`: protect behavior with focused and integration tests before reporting completion.
- `api-governance.md`: additive API evolution, validation, compatibility, generated contract parity.
- `database-rules.md`: transactional multi-record attendance changes and reversible migrations.
- `design-rules.md`: accessible, localized, responsive HR/ESS controls.

Scope starts with existing break-policy semantics and explicit lifecycle design. No frontend copy may claim required break punches until backend supports and tests that lifecycle.

## Draft shift preview — 2026-12-14

User approved moving draft summary calculations to a non-persisting backend API.

Applicable rules: `api-governance.md` §Contracts and Compatibility/§Verification; `access-control.md` §Authorization; `development-workflow.md` §Behavior-verification loop; `testing-standards.md` §Select and run checks; `design-rules.md` §Layout and States.

Contract: `POST /api/v1/shifts/preview` accepts interval configuration without a saved shift or name; requires `shifts:create` or `shifts:update`. Server validates and calculates punches, duration, scheduled break and work minutes. Actual break/work minutes remain unknown for required punches; allowed windows never imply scheduled deduction. No repository writes. Frontend debounces, cancels superseded requests, hides stale results, and exposes loading/invalid/error/retry states. Generated OpenAPI/client types must match. Local validation may guide editing but must not supply fallback business metrics.

Verification: backend handler and router tests (authorization, invalid/oversized input, overnight offsets, mixed intervals, no persistence); frontend async regression (payload, debounce, cancellation, stale responses, null totals, error/retry); full serial `leedevkit test api` and `leedevkit test web`, generated-contract checks, and direct UI when dev stack is available. Earlier direct UI attempt was blocked by `GET http://caddy/login` returning 502; retry after implementation, never count this as a UI pass.

Executed evidence:
- Pre-implementation frontend regression run: `.test_logs/infra-4101509584/web-unit-tests.log` failed because preview hook did not exist; backend tests were written first but no backend RED run was executed.
- Preview hook/component and caller/timeout cancellation tests pass; full web run `.test_logs/infra-2002395545/web-unit-tests.log`: 3,025 tests, 351 files passed. Browser E2E `.test_logs/infra-1514723448/web-integration-tests.log`: 64 passed, 22 existing viewport-applicability skips; new draft preview scenario passes without save requests.
- API full run (2026-12-14 UTC): unit and DB integration passed. `.test_logs/infra-3089609351/go-linting.log:881` shows zero new golangci findings; overall gate blocked by five Go 1.26.11 standard-library vulnerabilities reported by govulncheck (log lines 886–958, reported fixed in Go 1.26.12). Toolchain change remains out of scope.
- Generator preview contract test and `scripts/validate_openapi_contract.py` passed (421 routes); TypeScript client generated from updated source. Full generator also rewrites unrelated manually enriched contracts; only generated preview route/schemas were merged into existing OpenAPI to preserve unrelated API behavior.
- Final `leedevkit test web --json` passed all three phases: `.test_logs/infra-246651033/web-unit-tests.log` (3,025 tests / 351 files), `.test_logs/infra-1300551503/web-integration-tests.log` (64 passed / 22 viewport-applicability skips), `.test_logs/infra-20119128/web-linting.log` (ESLint zero warnings, TypeScript and i18n passed).
- Direct UI retried at 1920×1080, still blocked by login 502; no authentication or persistence performed. Evidence: `leedevkit-artifact://playwright-4023026931/0476a2f005f0e58f174f1c0c555e3760`.
