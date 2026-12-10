# Unified Schedule Rules & Official Lifecycle Plan (Option B)

Status: Approved (2026-11-26)

> Historical topology note: Redis references are superseded by [PostgreSQL runtime state](docs/decisions/0006-postgres-runtime-state.md). Schedule lifecycle semantics remain unchanged.

## Goal
Thống nhất phân công lịch làm việc sang mô hình rule có version (`roster > rule cá nhân > rule nhóm/tổ chức`), củng cố worker/lifecycle chính thức, chuyển toàn bộ consumer sang `schedule_day_revisions` + `work_segments`, và loại bỏ `employee_shifts` trên fresh schema dev.

## Decisions Locked (2026-11-26)
- **Phạm vi:** Full Option B roadmap (từ harden lifecycle đến schema mới, consumer cutover và bỏ `employee_shifts`).
- **Precedence:** `shift_rosters` (override ngày) > rule cá nhân theo `employment_id` (gồm fixed shift + pattern cá nhân) > rule nhóm/tổ chức; cùng tầng dùng `priority` cao hơn; đồng hạng trả `conflict`. Thay đổi có chủ ý so với hiện tại (`fixed` đang đứng sau rule nhóm).
- **DB strategy:** Thiết kế lại phased schema (`apiserver/migrations/phases/`) và reset DB dev khi triển khai (chưa go-live; chỉ áp dụng cho dev, không giả định môi trường khác). Xác nhận riêng trước khi reset.
- **Ngày không có detail:** `no_match`, không tự suy ra nghỉ; hỗ trợ nhiều ca độc lập cho một employment/ngày. Cách biểu diễn nhiều ca và kiểm tra chồng lấn phải được đặc tả trước khi triển khai.
- **Job theo ngày địa phương:** chỉ tự công bố ngày sau ngày hiện tại tại địa điểm; ngày hiện tại và quá khứ cần người có quyền xử lý.
- **Kỳ đã khóa:** không sửa trực tiếp; mở lại có kiểm soát, giữ evidence cũ, tạo revision và closure mới; xử lý payroll lock trước.

## Constraints and Interfaces
- **Rule Compliance (Layer 1):**
  - `database-rules.md` (Tenant isolation, transactional atomicity, bounded queries, destructive safety).
  - `architecture-governance.md` (ADR required cho đổi persistence model/contract; không giữ dual-path không thời hạn).
  - `testing-standards.md` (Integration bắt buộc via `leedevkit test all`, không coi unit pass là xong).
  - `observability-rules.md` & `reliability-engineering.md` (Không nuốt lỗi worker, lease fencing, telemetry phản ánh `outbox_jobs`, không log PII).
- **Global constraints:**
  - App chưa go-live nhưng mọi lệnh reset DB dev chỉ thực hiện trong bước triển khai được duyệt rõ; bước lập plan này KHÔNG sửa code/DB.
  - `schedule_day_revisions` + `work_segments` là nguồn sự thật vận hành duy nhất; `missing`, `explicit_off`, `published`, `conflict` không trộn lẫn.
  - Giữ độc lập roadmap **external attendance** (`external_attendance_events` → `raw_attendance_logs`) và **incentive** (payroll policy riêng, không nhét vào schedule rule).
  - Mọi test/codegen chạy qua `leedevkit` (`leedevkit test api`, `leedevkit test web`, `leedevkit test all`, `leedevkit exec ...`).
- **Global interfaces:**
  - Schema: `apiserver/migrations/phases/{foundation,attendance_schedule,payroll}/up.sql` + `apiserver/migrations/testdata/phased_schema_contract.sql`.
  - Backend: `apiserver/internal/repository/{schedules,schedule_lifecycle_*,schedule_office_jobs,outbox,shift_swaps,assignments,attendance,payroll_loader,pattern_compliance,assignment_history}.go`, `apiserver/internal/service/schedule_office_worker.go`, `apiserver/internal/api/{schedules,assignments,monitor}.go`.
  - Contract & UI: `openapi.yaml` (validate qua `scripts/validate_openapi_contract.py`), `webdashboard/src/components/shifts/`, `webdashboard/src/pages/{shifts,assignment-rules,ess}/`.

## Tasks

- [x] **Task 1: Khóa ADR & đặc tả hợp đồng Option B** — Đã viết `docs/decisions/ADR-020-unified-schedule-rules.md` kèm bảng 14 fixture (F1–F14); chờ bạn duyệt trước khi bắt đầu Task 2.
  - Action: Cập nhật/tạo ADR bổ sung cho `docs/decisions/ADR-019-schedule-lifecycle.md` và đặc tả chính xác semantics: `work` vs `explicit_off` vs `no_match`, rule rotation anchor, hiệu lực vô thời hạn (`end_date IS NULL`), danh sách consumer bị ảnh hưởng và các điểm cố ý khác legacy.
  - Constraints: Phải chốt các câu hỏi nghiệp vụ mở còn lại (multi-shift/day, horizon theo timezone địa phương, replan work↔off, swap work↔off, xử lý sau closure/payroll).
  - Interface: `docs/decisions/ADR-020-unified-schedule-rules.md` (mới) + OpenAPI contract draft.
  - Verify: Người dùng duyệt ADR và bảng fixture hành vi chuẩn trước khi viết migration.

- [x] **Task 2: Củng cố worker office, shadow & telemetry trước khi mở rộng** — Hoàn tất: giới hạn shadow theo biên employment, cô lập lỗi employer, lọc horizon theo timezone địa phương (chỉ ngày tương lai), hủy `workCtx` khi mất lease + fence kiểm tra lease trong transaction, sửa race publish đồng thời, tách telemetry `outbox` độc lập trong `MonitorOperationalSnapshot` (`status`/`source`/`error_code`/`truncated`/đếm riêng `failed` vs `dead_letter`, giữ `dependencies.outbox_sweeper` chưa suy diễn) + cập nhật OpenAPI & generated types. Đã xác minh: `leedevkit test api --json --quiet` (unit/integration/lint PASS), `scripts/_python.sh scripts/validate_openapi_contract.py` (PASS), `leedevkit test web --json --quiet` (unit/integration/lint PASS).
  - Action:
    1) Sửa `schedule_shadow.go` để tôn trọng biên `employment_segments.start_date/end_date` và tách shadow lỗi khỏi việc chặn enqueue toàn employer khác trong `schedule_office_jobs.go`.
    2) Sửa `schedule_office_jobs.go` dùng ngày địa phương theo timezone hiệu lực thay vì chỉ UTC.
    3) Sửa `schedule_office_worker.go` truyền `workCtx` bị hủy khi mất lease, log có cấu trúc mọi lỗi scan/claim/fail/complete, không ghi `uuid.Nil` batch ID ở nhánh `ErrScheduleAlreadyPublished`, và cập nhật heartbeat/metric phản ánh đúng backlog/dead-letter `outbox_jobs`.
  - Constraints: Giữ idempotency theo job ID; không log PII.
  - Interface: `apiserver/internal/service/schedule_office_worker.go`, `apiserver/internal/repository/{schedule_office_jobs,schedule_shadow,schedule_lifecycle_publication,outbox,monitor}.go`, `apiserver/internal/api/monitor.go`.
  - Verify: Integration tests cho employment vào/ra giữa kỳ, multi-employer shadow error isolation, lease loss + retry/dead-letter, crash-after-commit replay (`leedevkit test api`).

- [x] **Task 3: Hoàn thiện Replan & Shift Swap hoàn toàn trên official revisions** — Hoàn tất: mở rộng replan hỗ trợ `work ↔ explicit_off`, per-interval `shift_version_id`, và `normalizeBreaks` kiểm tra biên/overlap/DST-safe (`localTimeCandidates` + `start_utc_offset_minutes`/`end_utc_offset_minutes`); sửa tự-overlap cùng `start_at` và kiểm tra `RowsAffected == 1` khi insert segment; chuyển `shift_swaps.go` (`CreateSwap`/`CreateESSSwap`/`ApproveSwap`) hoàn toàn sang official revisions + `work_segments`, bỏ hẳn `employee_shifts` & fallback ghi `shift_rosters`, dùng chung thứ tự khóa `lockScheduleRevisionTargets` với closure/replan, bổ sung mapping lỗi conflict cho ESS. Đã xác minh: `leedevkit test api --json --quiet` (unit/integration/lint PASS), `scripts/_python.sh scripts/validate_openapi_contract.py` (PASS), `scripts/_npm.sh run type-check` (PASS).

- [x] **Task 4: Thiết kế lại phased schema cho Unified Schedule Rules (Fresh Dev Schema)** — Hoàn tất: thêm `schedule_assignment_rules` & `schedule_assignment_rule_versions` (exclusion constraint chống chồng lấn bản `active`, trigger `guard_schedule_assignment_rule_version` bảo đảm bất biến + khớp `scope_tier ↔ selector_type`), cột `schedule_day_revisions.rule_version_id` (+ FK `ON DELETE RESTRICT` + kiểm tra bất biến trong `guard_schedule_day_revision`), mở rộng `working_pattern_details` (`sort_order`, generated `day_outcome`, unique index đa ca/off) và `shift_rosters` (`additional_shifts` đa ca), cập nhật `down.sql` và `phased_schema_contract.sql`; sửa lỗi `end_date IS NULL` trong `guard_legacy_schedule_mutation()` và Go guards (`lifecycle_guards.go`, `assignments.go`, `working_patterns.go`, `shifts.go`). Giữ nguyên độc lập `external_attendance_events` và `payroll_incentive_assignments`. *(Gỡ bảng `employee_shifts`/`working_pattern_assignment_rules` thực hiện ngay trong Task 6 sau khi Task 5–6 chuyển xong resolver & consumer để mọi chặng đều xanh.)* Đã xác minh: `leedevkit test api --json --quiet` (unit/integration gồm phased schema contract + `TestIntegrationUnifiedScheduleRuleSchemaInvariants`/lint PASS). Không reset DB dev.

- [x] **Task 5: Implement Unified Resolver, Rule CRUD API & Provenance Snapshot** — Hoàn tất: triển khai `resolveUnifiedScheduleDay` (`shift_rosters` gồm `additional_shifts` > personal rule > group rule; `priority` giảm dần; đồng hạng concrete → `conflict`; `no_match` rơi xuống tầng dưới; `explicit_off` chặn fallback; rotation anchor DST-safe; đa ca không chồng lấn + kiểm tra chồng lấn trong ngày/qua đêm/chéo employment ở preview & publish); pin `rule_version_id` + non-PII `source_snapshot` (`rule_id`, `rule_version_id`, `pattern_id`, `roster_id`, `shift_version_ids`, `org_context`) + `shift_group_key` riêng từng ca; cập nhật CRUD API `/api/v1/assignment-rules` + `GET /api/v1/assignment-rules/{rule_id}/versions` sang `schedule_assignment_rules`/`schedule_assignment_rule_versions` (bất biến, tự tách khoảng hiệu lực khi sửa, bỏ global guard chặn sửa tương lai, archive khi xóa); cập nhật `openapi.yaml` & `api-generated.ts`. Đã xác minh: `leedevkit test api --json --quiet` (Unit/Integration gồm F1–F9 + `TestIntegrationUnifiedResolverVersionedRulesAndMultiShift`/Lint PASS), `scripts/_python.sh scripts/validate_openapi_contract.py` (PASS), `scripts/_npm.sh run gen-api && scripts/_npm.sh run type-check` (PASS). Không reset DB dev.
  - Action: Viết lại `resolveEffectiveShift` + loader trong `schedules.go` chạy theo thứ tự `shift_rosters > personal rule > group rule` (cùng tầng theo `priority`, đồng hạng → `conflict`, hỗ trợ rotation anchor & `explicit_off` thống nhất cho mọi rule, `no_match` mới rơi xuống tầng dưới). Pin `rule_version_id`, `pattern_id`, `shift_version_id` và org snapshot vào `schedule_day_revisions.source_snapshot`. Cập nhật CRUD API rule (tạo version mới khi sửa) và bỏ global guard chặn sửa tương lai.
  - Constraints: Một resolver duy nhất cho preview, worker publish và compliance provisional; không fallback on-the-fly ở read path vận hành.
  - Interface: `apiserver/internal/repository/{schedules,assignments,schedule_lifecycle_preview,schedule_lifecycle_publication,lifecycle_guards}.go`, `apiserver/internal/api/assignments.go`, `openapi.yaml`.
  - Verify: Unit tests precedence/tie/off/no-match/rotation/DST + integration tests versioned rule update không làm đổi revision đã publish + `scripts/validate_openapi_contract.py`.

- [ ] **Task 6: Chuyển toàn bộ consumer & xóa bỏ đường đọc/ghi legacy `employee_shifts`** — Đang thực hiện: payroll denominator chỉ đếm segment thuộc revision `published`; giữ evidence chấm công đã hoàn tất của revision cũ. Đồng thời khắc phục lỗi chọn version nền và lệch anchor rotation khi chỉnh rule Task 5; `leedevkit test api --json --quiet` kết thúc mã 0, log xác nhận integration rule và payroll PASS. Bổ sung: báo cáo ngày không lấy punch gắn segment legacy/superseded nhưng vẫn giữ punch chưa gắn segment; break override chỉ chấp nhận segment thuộc revision đang `published`. Ghép punch mới chỉ chọn segment thuộc revision `published`, vẫn lưu punch unscheduled khi không có lịch; fixture integration bao gồm segment legacy, revision cũ, ca qua đêm và nhiều ca. Lịch sử phân công đọc rule cá nhân versioned và roster, phân biệt lịch sử cấu hình với revision chính thức. API gán ca và pattern ghi personal rule; resolver và provisional compliance không còn đọc ba bảng cũ. Fresh schema đã gỡ ba bảng, test contract kiểm tra vắng mặt; đã retire route ghi segment trực tiếp, đọc segment chỉ lấy revision `published`. Các kiểm thử regression và consumer còn lại vẫn cần rà soát.
  - Action:
    1) Cập nhật `attendance.go`, `payroll_loader.go`, `pattern_compliance.go`, `leave_balances.go`, `assignment_history.go` (tách lịch sử rule config khỏi lịch sử official revision), `shifts.go` (`AssignShift` tạo personal fixed rule hoặc retire route theo API contract).
    2) Xóa toàn bộ nhánh đọc/ghi `employee_shifts` và fallback segment legacy không gắn revision ở các consumer vận hành (giữ raw punch unscheduled → reconcile flow).
  - Constraints: Không làm gãy `ResolveUnscheduled`, `external_attendance_events` pairing, hay incentive evaluator trong `payroll/engine.go`.
  - Interface: Các repository consumer, OpenAPI spec, generated types frontend.
  - Verify: Integration tests đầy đủ cho chấm công, reprocess, closure/reopen/reclose, payroll denominator, no-show, leave, compliance và zero grep hit tới `employee_shifts` trong runtime code.

- [ ] **Task 7: Cập nhật UI lịch, Rule Editor, Replan & ESS States**
  - Action:
    1) Form tạo/sửa rule hỗ trợ mode nhanh "Gán ca cố định cá nhân" và "Rule nhóm/pattern" trên cùng API versioned, validation ngày tại chỗ và error state rõ.
    2) Nối rõ UX giữa lưu roster/rule ("chưa công bố") và preview → publish; hiển thị phạm vi ảnh hưởng (số người, khoảng ngày, bộ lọc) trước khi bulk publish.
    3) Xây dựng UI replan đầy đủ (chọn ca/off, giữ đủ multi-segment/breaks, hiển thị diff dạng bảng thay vì JSON thô).
    4) Sửa `my-clock-page.tsx` tách rõ `loading` / `error + retry` / `no employment` / `missing schedule`; đồng bộ priority legend/chain theo precedence mới.
  - Constraints: Đủ skeleton/empty/error states, i18n, a11y; không hiển thị JSON thô cho HR.
  - Interface: `webdashboard/src/components/shifts/`, `webdashboard/src/pages/{shifts,assignment-rules,ess}/`, `webdashboard/src/lib/api/`.
  - Verify: `leedevkit test web` (lint + unit) và Playwright E2E multi-role theo `docs/dev-accounts.md` ở viewport `1920x1080`.

- [ ] **Task 8: Reset DB dev có kiểm soát & Verification Gate toàn hệ thống**
  - Action: Sau khi các task trên hoàn tất và người dùng xác nhận thời điểm reset dev DB, dựng lại DB dev từ phased schema mới + seed sạch; chạy toàn bộ test suite và audit UI đa vai trò.
  - Constraints: Chỉ reset dev DB sau khi xác nhận đúng target dev; chạy full suite không dùng `--unit-only`; đọc trực tiếp log từng phase trong `.test_logs/`.
  - Interface: Toàn hệ thống (`apiserver`, `webdashboard`, `postgres`, persistent replay/object storage).
  - Verify:
    - `leedevkit test all --json` báo PASSED mọi phase (`lint-api`, `unit-api`, `int-api`, `lint-web`, `unit-web`, `e2e-web`).
    - Kiểm thử concurrency + HRM scenarios trọng yếu (vào/ra giữa kỳ, đổi phòng ban, multi-employment, DST/overnight, closure/reopen/payroll lock, external late punch, incentive).
    - Playwright audit 5 vai trò (`employee`, `team_lead`, `shift_manager`, `hr_manager`, `admin`) theo ma trận route × role.

## Done When
- [ ] ADR Option B được duyệt và khớp 100% với implementation + OpenAPI.
- [ ] `employee_shifts` và toàn bộ nhánh fallback legacy đã bị loại bỏ khỏi schema và runtime code.
- [ ] `ScheduleOfficeWorker` không còn silent error/shadow block/lease-fencing gap, và có observability thực cho `outbox_jobs`.
- [ ] Toàn bộ consumer (schedule, attendance, swap, closure, payroll, reports, leave, compliance, history) hoạt động nhất quán trên `schedule_day_revisions` + `work_segments`.
- [ ] `leedevkit test all --json` pass toàn bộ các phase (gồm integration & E2E) và Playwright audit 5 vai trò không còn lỗi ngoài kỳ vọng.

## Review Focus
1. **Lock ordering deadlock:** `publish` / `replan` / `swap` / `resolve_unscheduled` / `closure` / `payroll_lock` tranh chấp lock trên `employees`, `employment_segments`, `schedule_day_revisions`, `attendance_periods`, `payroll_periods`.
2. **Effective-dated org attributes:** Đảm bảo tags/location/department khi preview hoặc publish phản ánh đúng `business_date` thay vì trạng thái hiện tại gây drift.
3. **DST & break bounds:** Kiểm tra `normalizeBreaks` và `localDateTime` với ca qua đêm và giờ chuyển đổi DST (non-existent / ambiguous wall-clock).
4. **Rule version mutation vs published days:** Sửa/kết thúc rule vô thời hạn tuyệt đối không thay đổi revision đã publish và không bị guard cũ chặn nhầm cho ngày tương lai chưa publish.
5. **External punch & incentive regression:** Late external punches sau closure vẫn tạo reconciliation signal; payroll incentive policy không bị ảnh hưởng khi đổi schedule schema.

## Notes
- Phương án lười hơn đã cân nhắc: chỉ làm Task 2 + Task 3 (harden lifecycle hiện tại, giữ `employee_shifts`) trước rồi mới bàn schema. Đã chọn gộp thành lộ trình đầy đủ theo quyết định người dùng để tránh làm 2 lần khi DB dev có thể dựng sạch trước go-live.
- Không bắt đầu implement khi `Status: Awaiting approval` chưa được người dùng xác nhận.
