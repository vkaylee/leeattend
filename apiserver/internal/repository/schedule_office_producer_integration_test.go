//go:build integration

package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestIntegrationScheduleOfficeProducerFiltersCoveredDaysAndApprovedPolicy(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}

	approvedEmployer, rejectedEmployer := uuid.New(), uuid.New()
	approvedEmployee, rejectedEmployee := uuid.New(), uuid.New()
	approvedEmployment, rejectedEmployment := uuid.New(), uuid.New()
	approvedInstance, rejectedInstance := uuid.New(), uuid.New()
	createdBy := uuid.New()
	if _, err := tx.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration-test-hash')`, createdBy, createdBy.String()+"@invalid.test"); err != nil {
		t.Fatalf("insert producer actor: %v", err)
	}
	for _, employer := range []uuid.UUID{approvedEmployer, rejectedEmployer} {
		if _, err := tx.Exec(ctx, `INSERT INTO employers (id, name) VALUES ($1, 'office-producer-employer')`, employer); err != nil {
			t.Fatalf("insert employer: %v", err)
		}
	}
	seedIntegrationEmployeeGraphWithRange(t, ctx, tx, approvedEmployee, approvedEmployer, approvedEmployment, approvedEmployee.String(), "office-producer-employee", "2026-01-01", "2026-11-15", "2026-11-30")
	seedIntegrationEmployeeGraphWithRange(t, ctx, tx, rejectedEmployee, rejectedEmployer, rejectedEmployment, rejectedEmployee.String(), "office-producer-employee", "2026-01-01", "2026-11-15", "2026-11-30")
	for _, instance := range []uuid.UUID{approvedInstance, rejectedInstance} {
		if _, err := tx.Exec(ctx, `INSERT INTO approval_workflow_instances (id, entity_type, entity_id, status) VALUES ($1, 'schedule_policy', $1, $2)`, instance, map[bool]string{true: "approved", false: "pending"}[instance == approvedInstance]); err != nil {
			t.Fatalf("insert approval instance: %v", err)
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schedule_office_policies (id, employer_id, approval_instance_id, effective_from, effective_to, status, created_by) VALUES ($1, $2, $3, DATE '2026-11-15', DATE '2026-11-30', 'active', $4), ($5, $6, $7, DATE '2026-11-15', DATE '2026-11-30', 'active', $4)`, uuid.New(), approvedEmployer, approvedInstance, createdBy, uuid.New(), rejectedEmployer, rejectedInstance); err != nil {
		t.Fatalf("insert office policies: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit producer fixture: %v", err)
	}
	source := ApprovedScheduleOfficePolicySource{Now: func() time.Time { return time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC) }}
	now := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	approvedEmployers, err := source.ApprovedEmployers(ctx, pool, now)
	if err != nil {
		t.Fatalf("approved employers: %v", err)
	}
	foundApproved := false
	for _, id := range approvedEmployers {
		if id == rejectedEmployer {
			t.Fatal("pending policy employer was included")
		}
		if id == approvedEmployer {
			foundApproved = true
		}
	}
	if !foundApproved {
		t.Fatal("approved policy employer was omitted")
	}
	start, end := horizon(now)
	candidates, err := source.Coverage(ctx, pool, approvedEmployer, start, end)
	if err != nil {
		t.Fatalf("office coverage: %v", err)
	}
	// Strictly future local dates (UTC): 2026-11-21..2026-11-30 = 10 days (excludes today 2026-11-20).
	if len(candidates) != 10 {
		t.Fatalf("coverage candidates = %d, want 10 future employment/day candidates", len(candidates))
	}
	for _, candidate := range candidates {
		if candidate.EmployerID != approvedEmployer || candidate.EmploymentID != approvedEmployment || candidate.Mode != "office" {
			t.Fatalf("unexpected office candidate: %+v", candidate)
		}
		if candidate.BusinessDate <= "2026-11-20" {
			t.Fatalf("expected strictly future business date, got %s", candidate.BusinessDate)
		}
	}
}

func TestIntegrationScheduleOfficeProducerIsolatesShadowFailureAndEnforcesLocalFutureDate(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	emp1, emp2 := uuid.New(), uuid.New()
	person1, person2 := uuid.New(), uuid.New()
	employment1, employment2 := uuid.New(), uuid.New()
	inst1, inst2 := uuid.New(), uuid.New()
	locHCM := uuid.New()
	actor := uuid.New()

	if _, err := tx.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration-test-hash')`, actor, actor.String()+"@invalid.test"); err != nil {
		t.Fatalf("insert actor: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO work_locations (id, name, timezone) VALUES ($1, 'hcm-office', 'Asia/Ho_Chi_Minh')`, locHCM); err != nil {
		t.Fatalf("insert location: %v", err)
	}
	for _, employer := range []uuid.UUID{emp1, emp2} {
		if _, err := tx.Exec(ctx, `INSERT INTO employers (id, name) VALUES ($1, 'office-isolation-employer')`, employer); err != nil {
			t.Fatalf("insert employer: %v", err)
		}
	}
	seedIntegrationEmployeeGraphWithRange(t, ctx, tx, person1, emp1, employment1, person1.String(), "emp-one", "2026-01-01", "2026-06-01", "2026-06-05")
	seedIntegrationEmployeeGraphWithRange(t, ctx, tx, person2, emp2, employment2, person2.String(), "emp-two", "2026-01-01", "2026-06-01", "2026-06-05")
	if _, err := tx.Exec(ctx, `UPDATE employment_segments SET primary_location_id = $2 WHERE id = $1`, employment2, locHCM); err != nil {
		t.Fatalf("set location: %v", err)
	}
	for _, inst := range []uuid.UUID{inst1, inst2} {
		if _, err := tx.Exec(ctx, `INSERT INTO approval_workflow_instances (id, entity_type, entity_id, status) VALUES ($1, 'schedule_policy', $1, 'approved')`, inst); err != nil {
			t.Fatalf("insert approval: %v", err)
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schedule_office_policies (id, employer_id, approval_instance_id, effective_from, effective_to, status, created_by) VALUES ($1, $2, $3, DATE '2026-06-01', DATE '2026-06-05', 'active', $4), ($5, $6, $7, DATE '2026-06-01', DATE '2026-06-05', 'active', $4)`,
		uuid.New(), emp1, inst1, actor, uuid.New(), emp2, inst2); err != nil {
		t.Fatalf("insert policies: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit fixture: %v", err)
	}

	// UTC 2026-06-01 18:00 -> Asia/Ho_Chi_Minh is 2026-06-02 01:00.
	// emp2 (HCM) strictly future dates are 2026-06-03..2026-06-05 (3 days).
	// emp1 (UTC) strictly future dates are 2026-06-02..2026-06-05 (4 days).
	now := time.Date(2026, 6, 1, 18, 0, 0, 0, time.UTC)
	producer := ScheduleOfficeProducer{
		DB:     pool,
		Source: ApprovedScheduleOfficePolicySource{Now: func() time.Time { return now }},
		Now:    func() time.Time { return now },
		Shadow: func(_ context.Context, employerID uuid.UUID, _, _ time.Time) (ScheduleShadowRunResult, error) {
			if employerID == emp1 {
				return ScheduleShadowRunResult{}, errors.New("simulated shadow failure")
			}
			return ScheduleShadowRunResult{}, nil
		},
	}
	created, scanErr := producer.Scan(ctx)
	if scanErr == nil {
		t.Fatal("expected aggregated shadow error from Scan")
	}
	if created != 7 {
		t.Fatalf("created outbox jobs = %d, want 7 (4 UTC + 3 HCM)", created)
	}
	var hcmMinDate string
	if err := pool.QueryRow(ctx, `SELECT MIN(payload->>'business_date') FROM outbox_jobs WHERE job_type = $1 AND payload->>'employment_id' = $2`, ScheduleOfficeCoverageRefreshJob, employment2.String()).Scan(&hcmMinDate); err != nil {
		t.Fatalf("query hcm min date: %v", err)
	}
	if hcmMinDate != "2026-06-03" {
		t.Fatalf("HCM earliest auto-published date = %q, want 2026-06-03 (> local today 2026-06-02)", hcmMinDate)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM outbox_jobs WHERE job_type = $1 AND payload->>'employer_id' IN ($2, $3)`, ScheduleOfficeCoverageRefreshJob, emp1.String(), emp2.String()); err != nil {
		t.Fatalf("cleanup producer outbox jobs: %v", err)
	}
}
