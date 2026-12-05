---
trigger: always_on
---

# LeeAttend — Agent Context

Read this project context before changes. Harness instruction hierarchy, permissions, and sandbox remain authoritative; project rules grant no extra tools or authority. Resolve project-policy conflicts and applicability through `.agent/rules/ai-agent-governance.md`.

<project_soul>
**LeeAttend** is an Enterprise-Grade Premium Pro Max HRM & Attendance system.
- **Architecture:** Go 1.26+ `net/http` API backend + React/Vite/TypeScript SPA frontend.
- **Runtime:** PostgreSQL, Redis, and MinIO support the Go API and React dashboard.
- **Security:** Total PII masking. Zero hardcoded secrets. Strict Hermetic containerized execution.
- **Mindset:** Project Context is King. External skills serve the project, not the other way around. Leave the codebase cleaner than you found it (Boy Scout).
</project_soul>

## 🧪 Development Test Accounts
- **Account reference:** `docs/dev-accounts.md`
- Before authenticated UI/API testing, AI MUST read `docs/dev-accounts.md` and select the least-privileged account matching the scenario.
- For a request to audit **all UI routes**, AI MUST test all documented roles: `employee`, `team_lead`, `shift_manager`, `hr_manager`, and `admin`. Least privilege applies per scenario, not to the whole audit. AI MUST NOT narrow role coverage without explicit user approval.
- Before browser interaction, AI MUST create a route × role acceptance matrix covering allowed routes/actions, expected-denied routes/actions, console, and network evidence.
- AI MUST report findings grouped by role and route, distinguish expected `403`/redirect authorization behavior from unexpected `404`, `5xx`, crashes, repeated errors, and wrong navigation, and list untested routes with reasons.
- These credentials are development-only. NEVER use them against production, expose passwords in responses, or write credentials/tokens to logs, screenshots, commits, or test artifacts.
- Mask account identifiers and PII in reports; use the account document only as an operational reference.
- **Role switching in Playwright MCP:** Always call `browser_close` between roles to reset the isolated browser context, then navigate to `http://caddy/login` and sign in as the next role.

## Core principles

Apply requirements to matching technology and risk; safety, privacy, and authorization remain mandatory.

1. **Production readiness:** UI features require applicable loading/empty states, accessibility and i18n. Validate inputs at trust boundaries; enforce applicable authorization, rate limiting and UUID validation. Do not impose UI requirements on non-UI changes.
2. **Security & Privacy:** NEVER log PII (emails, passwords, phones) in raw text. Mask them (e.g., `user_***@domain.com`).
3. **Structured Errors:** Use domain-specific error types (`AppError`). NEVER throw generic `Error` or `unwrap()` blindly.
4. **Scoped cleanup:** Fix adjacent issues only when verified, low-risk, behavior-preserving, and necessary for or naturally coupled to the request. Report or track unrelated, risky, or architectural changes separately; do not broaden authorization.
5. **Hermetic Wrappers (CRITICAL):** Do not call host dependency tools directly. Use `leedevkit test` for tests and the repository wrappers in `scripts/` for Go, Bun, Python, and container operations. See `.agent/rules/execution-wrappers.md`.
6. **AI MUST BE CALM & PATIENT (CRITICAL):** This is a fundamental mindset for all situations. DO NOT RUSH.
    - Read requirements carefully before starting.
    - Cross-check risks before modifying source code.
    - Never jump to conclusions based on assumptions or subjective guesses.
    - Always verify with concrete evidence before responding.
    - Always wait for processes to finish, carefully read error logs (if any), and only then report back to the user. Never say "it's done" without actually verifying the outcome.
7. **AI MUST EXPLORE BEFORE CREATING (ANTI-REINVENTION):**
    - Use file/search tools exposed by the current harness and inspect existing scripts before creating new scripts. Do not assume tool names from another harness.
    - AI tends to ignore existing large codebase tools and writes new ones, causing context bloat and technical debt. DO NOT REINVENT THE WHEEL.
8. **TESTING COMPLETENESS (CRITICAL - NO FALSE POSITIVES):**
    - **Unit tests passing does NOT mean the task is complete.** Unit tests only verify isolated logic.
    - **Integration tests are MANDATORY** after unit tests pass. They verify database operations, API contracts, cross-component interactions, and end-to-end workflows.
    - **Anti-pattern:** Running `leedevkit test <target> --unit-only` and declaring the task complete. This creates false confidence.
    - **Mandatory workflow:** After unit tests pass, you MUST run the full test suite: `leedevkit test <target>` (without `--unit-only`) to ensure integration/E2E tests also pass.
    - **Definition of Done:** A task is INCOMPLETE if integration tests were not executed, even if unit tests passed.
    - **Common failure scenarios:** Database migrations not applied, API schema mismatches, missing environment variables, race conditions in async operations, foreign key violations.

## Task workflow

- Read relevant rulebooks through available harness file tools before changes; load only what applies. No fixed tool name, announcement or persona ritual is required.
- Determine task type, affected component, material risks and applicable verification before implementation. Discover exposed skills/agents through the harness; do not require unavailable tools or delegation.
- For complex code/design changes, record at least three applicable Rule IDs in the existing task record. If none exists, include them in the proposed plan; create a task file only when authorized and useful.
- Ask only when an unresolved decision changes scope, safety, observable outcomes or required authority. Do not force a fixed number of questions when requirements and repository evidence suffice.
- Keep handoffs contract-first and evidence-based. Follow `.agent/rules/development-workflow.md` for behavior changes and `.agent/rules/testing-standards.md` for verification; unavailable required integration remains incomplete, never a pass.

## LeeDevKit contract

- Use global `leedevkit` from PATH and `~/.leedevkit/current/`; never edit external DevKit sources or rely on a repository-local launcher. Reviewed local/CI baseline is **0.22.0**, not a claim about latest upstream release or minimum supported version.
- Discover commands with `leedevkit --help`, `leedevkit test --help`, and `leedevkit targets`. See `README.md` and `docs/ai-context.md` for verified gates and dev lifecycle limitations.
- Test runs use disposable per-run stacks but shared caches/workspace writers require serial execution. `exec` does not prove test-session isolation; do not run dependency installs, codegen or builds concurrently with tests.

## Domain rulebooks

Read applicable rulebooks with tools available in the current harness. Paths below are project-relative pointers, not tool invocations.


### 💻 Code & Architecture
- **Coding Standards:** `@[.agent/rules/coding-standards.md]` (Clean code, errors, security, enterprise grade)
- **Testing Standards:** `@[.agent/rules/testing-standards.md]`
- **Database:** `@[.agent/rules/database-rules.md]` (PostgreSQL, pgx, sqlc, migrations, indexing)
- **Project Structure:** `@[.agent/rules/project-structure.md]`
- **Execution Wrappers:** `@[.agent/rules/execution-wrappers.md]` (Go, Bun, Python, container commands)
- **Change Management:** `@[.agent/rules/change-management.md]` (Code review, branch protection, deployment gates, feature flags)
- **Configuration Management:** `@[.agent/rules/configuration-management.md]` (Env vars, fail-fast validation, environment parity)

### 🎨 Design
- **UI/UX Design:** `@[.agent/rules/design-rules.md]` (Design system, a11y, responsive)

### 🔒 Security & Compliance
- **Data Governance:** `@[.agent/rules/data-governance.md]` (Data classification, retention, GDPR, PII handling)
- **Access Control:** `@[.agent/rules/access-control.md]` (RBAC enforcement, JWT, password policy, MFA)
- **Encryption:** `@[.agent/rules/encryption-rules.md]` (TLS, encryption at rest, key management, security headers)
- **Incident Response:** `@[.agent/rules/incident-response.md]` (Security events, breach notification, post-mortems)
- **Supply Chain:** `@[.agent/rules/supply-chain-security.md]` (Dependency audit, license policy, Docker image security, SBOM)

### 🏗️ Operations & Infrastructure
- **Observability:** `@[.agent/rules/observability-rules.md]` (Structured logging, monitoring, alerting, tracing)
- **Business Continuity:** `@[.agent/rules/business-continuity.md]` (RPO/RTO, backup policy, failover, DR testing)

## Skills and specialist context

Use relevant harness-exposed skills and agents; do not load the entire catalog. Applicable project policy takes precedence over external skill guidance within the harness instruction hierarchy. A profile file does not grant executable tools or delegation capabilities.

For specialist work, read the relevant available profile and only applicable dependencies. These are context pointers, not a requirement to spawn agents:
- **Frontend / React / UI:** `@[~/.leedevkit/current/.agent/agents/frontend-specialist.md]` (Dependencies: `design-rules.md`, `coding-standards.md`)
- **Backend / Go / API:** `@[~/.leedevkit/current/.agent/agents/backend-specialist.md]` (Dependencies: `coding-standards.md`, `database-rules.md`, `access-control.md`, `data-governance.md`)
- **Database / Postgres:** `@[~/.leedevkit/current/.agent/agents/database-expert.md]` (Dependencies: `database-rules.md`, `data-governance.md`, `encryption-rules.md`)
- **DevOps / Infra:** `@[~/.leedevkit/current/.agent/agents/devops-engineer.md]` (Dependencies: `testing-standards.md`, `observability-rules.md`, `business-continuity.md`, `supply-chain-security.md`)
- **Security / Audit:** `@[~/.leedevkit/current/.agent/agents/security-auditor.md]` (Dependencies: `access-control.md`, `encryption-rules.md`, `incident-response.md`, `data-governance.md`)
