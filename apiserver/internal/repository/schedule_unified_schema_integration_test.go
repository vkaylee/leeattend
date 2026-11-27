//go:build integration

package repository

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestIntegrationUnifiedScheduleRuleSchemaInvariants(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	employerID, employeeID, employmentID, actorID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	tplA, tplB, patternID := uuid.New(), uuid.New(), uuid.New()
	if _, err := tx.Exec(ctx, `INSERT INTO employers (id, name) VALUES ($1, 'unified-schema-emp')`, employerID); err != nil {
		t.Fatalf("insert employer: %v", err)
	}
	seedIntegrationEmployeeGraphWithRange(t, ctx, tx, employeeID, employerID, employmentID, employeeID.String(), "unified-schema-person", "2026-01-01", "2026-01-01", "")
	if _, err := tx.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'hash')`, actorID, actorID.String()+"@invalid.test"); err != nil {
		t.Fatalf("insert actor: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO shift_templates (id, name) VALUES ($1, 'unified-tpl-a'), ($2, 'unified-tpl-b')`, tplA, tplB); err != nil {
		t.Fatalf("insert templates: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO working_patterns (id, name, pattern_type) VALUES ($1, 'unified-pat', 'weekly')`, patternID); err != nil {
		t.Fatalf("insert pattern: %v", err)
	}

	// 1. working_pattern_details supports multi-shift sort_order and generated day_outcome.
	if _, err := tx.Exec(ctx, `INSERT INTO working_pattern_details (id, pattern_id, schedule_day, template_id, sort_order) VALUES (gen_random_uuid(), $1, 1, $2, 0), (gen_random_uuid(), $1, 1, $3, 1), (gen_random_uuid(), $1, 0, NULL, 0)`, patternID, tplA, tplB); err != nil {
		t.Fatalf("insert multi-shift pattern details: %v", err)
	}
	var offOutcome string
	if err := tx.QueryRow(ctx, `SELECT day_outcome FROM working_pattern_details WHERE pattern_id = $1 AND schedule_day = 0`, patternID).Scan(&offOutcome); err != nil || offOutcome != "explicit_off" {
		t.Fatalf("pattern off day_outcome=%q err=%v, want explicit_off", offOutcome, err)
	}

	// 2. shift_rosters allows multi-shift additional_shifts when template_id is set, rejects when explicit_off (template_id IS NULL).
	if _, err := tx.Exec(ctx, `SAVEPOINT sp_roster`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO shift_rosters (id, employment_id, date, template_id, additional_shifts) VALUES (gen_random_uuid(), $1, DATE '2026-12-01', NULL, $2::jsonb)`, employmentID, `[{"template_id":"`+tplB.String()+`"}]`); err == nil {
		t.Fatal("expected shift_rosters explicit_off with additional_shifts to fail check constraint")
	}
	if _, err := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT sp_roster`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO shift_rosters (id, employment_id, date, template_id, additional_shifts) VALUES (gen_random_uuid(), $1, DATE '2026-12-01', $2, $3::jsonb)`, employmentID, tplA, `[{"template_id":"`+tplB.String()+`"}]`); err != nil {
		t.Fatalf("expected valid multi-shift roster insert to succeed: %v", err)
	}

	// 3. schedule_assignment_rules + versions: trigger enforces scope_tier <-> selector_type match.
	personalRuleID := uuid.New()
	if _, err := tx.Exec(ctx, `INSERT INTO schedule_assignment_rules (id, name, scope_tier) VALUES ($1, 'Personal Fixed Rule', 'personal')`, personalRuleID); err != nil {
		t.Fatalf("insert personal rule: %v", err)
	}
	if _, err := tx.Exec(ctx, `SAVEPOINT sp_tier`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schedule_assignment_rule_versions (id, rule_id, version_number, effective_from, priority, selector_type, employment_id, action_type, action_payload, created_by) VALUES (gen_random_uuid(), $1, 1, DATE '2026-01-01', 10, 'group_filter', NULL, 'explicit_off', '{}'::jsonb, $2)`, personalRuleID, actorID); err == nil {
		t.Fatal("expected mismatched personal rule + group_filter selector to fail trigger")
	}
	if _, err := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT sp_tier`); err != nil {
		t.Fatal(err)
	}

	// 4. Insert valid open-ended personal fixed_shift version v1, verify overlap rejected, supersede allowed, mutation/delete blocked.
	v1ID := uuid.New()
	payloadV1 := `{"template_ids":["` + tplA.String() + `","` + tplB.String() + `"]}`
	if _, err := tx.Exec(ctx, `INSERT INTO schedule_assignment_rule_versions (id, rule_id, version_number, effective_from, effective_to, priority, selector_type, employment_id, action_type, action_payload, created_by) VALUES ($1, $2, 1, DATE '2026-01-01', NULL, 10, 'employment', $3, 'fixed_shift', $4::jsonb, $5)`, v1ID, personalRuleID, employmentID, payloadV1, actorID); err != nil {
		t.Fatalf("insert v1: %v", err)
	}

	if _, err := tx.Exec(ctx, `SAVEPOINT sp_overlap`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schedule_assignment_rule_versions (id, rule_id, version_number, effective_from, effective_to, priority, selector_type, employment_id, action_type, action_payload, created_by) VALUES (gen_random_uuid(), $1, 2, DATE '2026-02-01', NULL, 10, 'employment', $2, 'explicit_off', '{}'::jsonb, $3)`, personalRuleID, employmentID, actorID); err == nil {
		t.Fatal("expected overlapping active version on same rule to violate exclusion constraint")
	}
	if _, err := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT sp_overlap`); err != nil {
		t.Fatal(err)
	}

	if _, err := tx.Exec(ctx, `SAVEPOINT sp_mutate`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE schedule_assignment_rule_versions SET priority = 99 WHERE id = $1`, v1ID); err == nil || !strings.Contains(err.Error(), "immutable") {
		t.Fatalf("expected immutable error on priority mutation, got %v", err)
	}
	if _, err := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT sp_mutate`); err != nil {
		t.Fatal(err)
	}

	if _, err := tx.Exec(ctx, `SAVEPOINT sp_delete`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM schedule_assignment_rule_versions WHERE id = $1`, v1ID); err == nil || !strings.Contains(err.Error(), "immutable") {
		t.Fatalf("expected immutable error on delete, got %v", err)
	}
	if _, err := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT sp_delete`); err != nil {
		t.Fatal(err)
	}

	// Superseding v1 allows inserting v2 without violating active exclusion constraint.
	if _, err := tx.Exec(ctx, `UPDATE schedule_assignment_rule_versions SET status = 'superseded' WHERE id = $1`, v1ID); err != nil {
		t.Fatalf("supersede v1: %v", err)
	}
	v2ID := uuid.New()
	if _, err := tx.Exec(ctx, `INSERT INTO schedule_assignment_rule_versions (id, rule_id, version_number, effective_from, effective_to, priority, selector_type, employment_id, action_type, pattern_id, anchor_date, created_by) VALUES ($1, $2, 2, DATE '2026-02-01', NULL, 20, 'employment', $3, 'pattern', $4, DATE '2026-02-01', $5)`, v2ID, personalRuleID, employmentID, patternID, actorID); err != nil {
		t.Fatalf("insert v2 after supersede: %v", err)
	}

	// 5. schedule_day_revisions can pin rule_version_id and guard preserves it across publish/supersede transitions.
	batchID, revID := uuid.New(), uuid.New()
	if _, err := tx.Exec(ctx, `INSERT INTO schedule_publication_batches (id, idempotency_key, request_hash, mode, status, requested_by, operation, response_snapshot, reason, timezone, range_start, range_end) VALUES ($1, $2, repeat('a', 64), 'rotating', 'published', $3, 'publish', '{}'::jsonb, 'rule provenance', 'UTC', DATE '2026-02-05', DATE '2026-02-05')`, batchID, batchID.String(), actorID); err != nil {
		t.Fatalf("insert batch: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schedule_day_revisions (id, employment_id, employer_id, business_date, timezone, revision_number, state, publication_batch_id, rule_version_id, source, source_snapshot, resolver_version, reason, published_by, published_actor_type, published_at) VALUES ($1, $2, $3, DATE '2026-02-05', 'UTC', 1, 'draft', $4, $5, 'assignment_rule', '{}'::jsonb, 'schedule-resolver-v2', 'rule provenance', $6, 'human', NULL)`, revID, employmentID, employerID, batchID, v2ID, actorID); err != nil {
		t.Fatalf("insert revision with rule_version_id: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE schedule_day_revisions SET state = 'explicit_off', published_at = CURRENT_TIMESTAMP WHERE id = $1`, revID); err != nil {
		t.Fatalf("publish revision with rule_version_id: %v", err)
	}

	// 6. Open-ended end_date IS NULL guard detects published official revision after start_date.
	if err := guardLifecycleDateRange(ctx, tx, []uuid.UUID{employmentID}, "2026-01-01", ""); !errors.Is(err, ErrLifecycleMutationBlocked) {
		t.Fatalf("open-ended guardLifecycleDateRange err=%v, want ErrLifecycleMutationBlocked", err)
	}
}
