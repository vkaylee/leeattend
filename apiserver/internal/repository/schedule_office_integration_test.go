//go:build integration

package repository

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestIntegrationScheduleOfficeOutboxDeduplicatesAndLeases(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	event := ScheduleOfficeCoverageEvent{ApprovalInstanceID: uuid.New(), EmployerID: uuid.New(), EmploymentID: uuid.New(), BusinessDate: "2026-11-20", Mode: "office"}
	first, err := EnqueueScheduleOfficeCoverageRefresh(ctx, tx, event)
	if err != nil || !first {
		t.Fatalf("first enqueue = inserted:%v err:%v", first, err)
	}
	second, err := EnqueueScheduleOfficeCoverageRefresh(ctx, tx, event)
	if err != nil || second {
		t.Fatalf("duplicate enqueue = inserted:%v err:%v", second, err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('schedule.lifecycle_publication', 'off', true)`); err != nil {
		t.Fatalf("set transaction config: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit enqueue: %v", err)
	}

	id, payload, attempt, lease, found, err := ClaimScheduleOfficeJob(ctx, pool, time.Minute)
	if err != nil || !found || attempt != 1 || id == "" || len(payload) == 0 || lease == "" {
		t.Fatalf("claim = id:%q attempt:%d lease:%q found:%v err:%v", id, attempt, lease, found, err)
	}
	if err := HeartbeatScheduleOfficeJob(ctx, pool, id, lease, time.Minute); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	batchID := uuid.New().String()
	if err := CompleteScheduleOfficeJob(ctx, pool, id, lease, batchID); err != nil {
		t.Fatalf("complete: %v", err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM outbox_jobs WHERE id = $1`, id).Scan(&status); err != nil {
		t.Fatalf("read completed job: %v", err)
	}
	if status != "completed" {
		t.Fatalf("completed status = %q", status)
	}
}

func TestIntegrationScheduleOfficeOutboxReclaimsExpiredLease(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	event := ScheduleOfficeCoverageEvent{ApprovalInstanceID: uuid.New(), EmployerID: uuid.New(), EmploymentID: uuid.New(), BusinessDate: "2026-11-22", Mode: "office"}
	if inserted, err := EnqueueScheduleOfficeCoverageRefresh(ctx, pool, event); err != nil || !inserted {
		t.Fatalf("enqueue = inserted:%v err:%v", inserted, err)
	}
	id, _, firstAttempt, firstLease, found, err := ClaimScheduleOfficeJob(ctx, pool, time.Minute)
	if err != nil || !found || firstAttempt != 1 {
		t.Fatalf("first claim = id:%q attempt:%d found:%v err:%v", id, firstAttempt, found, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE outbox_jobs SET locked_until = NOW() - interval '1 second' WHERE id = $1`, id); err != nil {
		t.Fatalf("expire lease: %v", err)
	}
	claimedID, _, secondAttempt, secondLease, found, err := ClaimScheduleOfficeJob(ctx, pool, time.Minute)
	if err != nil || !found || claimedID != id || secondAttempt != 2 || secondLease == firstLease {
		t.Fatalf("reclaimed claim = id:%q attempt:%d lease:%q found:%v err:%v", claimedID, secondAttempt, secondLease, found, err)
	}
	if err := CompleteScheduleOfficeJob(ctx, pool, id, firstLease, uuid.NewString()); !errors.Is(err, ErrOutboxLeaseLost) {
		t.Fatalf("stale completion error=%v, want lease lost", err)
	}
	if err := CompleteScheduleOfficeJob(ctx, pool, id, secondLease, uuid.NewString()); err != nil {
		t.Fatalf("current completion: %v", err)
	}
}

func TestIntegrationScheduleOfficeOutboxDeadLettersAtFiveAttempts(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	event := ScheduleOfficeCoverageEvent{ApprovalInstanceID: uuid.New(), EmployerID: uuid.New(), EmploymentID: uuid.New(), BusinessDate: "2026-11-21", Mode: "office"}
	if inserted, err := EnqueueScheduleOfficeCoverageRefresh(ctx, pool, event); err != nil || !inserted {
		t.Fatalf("enqueue = inserted:%v err:%v", inserted, err)
	}
	for expected := 1; expected <= 5; expected++ {
		id, _, attempt, lease, found, err := ClaimScheduleOfficeJob(ctx, pool, time.Nanosecond)
		if err != nil || !found || attempt != expected {
			t.Fatalf("claim %d = id:%q attempt:%d found:%v err:%v", expected, id, attempt, found, err)
		}
		if err := FailScheduleOfficeJob(ctx, pool, id, lease, attempt, errors.New("integration failure")); err != nil {
			t.Fatalf("fail attempt %d: %v", expected, err)
		}
		if expected < 5 {
			if _, err := pool.Exec(ctx, `UPDATE outbox_jobs SET available_at = NOW() - interval '1 second' WHERE id = $1`, id); err != nil {
				t.Fatalf("make retry due: %v", err)
			}
		}
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM outbox_jobs WHERE payload->>'business_date' = '2026-11-21'`).Scan(&status); err != nil {
		t.Fatalf("read dead letter: %v", err)
	}
	if status != "dead_letter" {
		t.Fatalf("final status = %q", status)
	}
}

func TestIntegrationScheduleOfficeFencedPublishRollsBackOnLostLease(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	employerID, employeeID, employmentID, actorID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	templateID, versionID, approvalID := uuid.New(), uuid.New(), uuid.New()
	futureDate := time.Now().UTC().AddDate(0, 0, 5).Format("2006-01-02")

	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration-test-hash')`, []any{actorID, actorID.String() + "@invalid.test"}},
		{`INSERT INTO employers (id, name) VALUES ($1, 'fenced-office-employer')`, []any{employerID}},
		{`INSERT INTO approval_workflow_instances (id, entity_type, entity_id, status) VALUES ($1, 'schedule_policy', $1, 'approved')`, []any{approvalID}},
		{`INSERT INTO schedule_office_policies (id, employer_id, approval_instance_id, effective_from, effective_to, status, created_by) VALUES ($1, $2, $3, $4::date, $4::date, 'active', $5)`, []any{uuid.New(), employerID, approvalID, futureDate, actorID}},
		{`INSERT INTO shift_templates (id, name) VALUES ($1, 'fenced-shift-tpl')`, []any{templateID}},
		{`INSERT INTO shift_versions (id, template_id, version_number, name, effective_from, change_type, created_by) VALUES ($1, $2, 1, 'v1', DATE '2026-01-01', 'create', $3)`, []any{versionID, templateID, actorID}},
		{`INSERT INTO shift_default_intervals (id, version_id, sort_order, start_time, end_time) VALUES (gen_random_uuid(), $1, 0, '08:00', '17:00')`, []any{versionID}},
	} {
		if _, err := pool.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("fixture exec %s: %v", q.sql, err)
		}
	}
	seedIntegrationEmployeeGraphWithRange(t, ctx, pool, employeeID, employerID, employmentID, employeeID.String(), "fenced-emp", "2026-01-01", "2026-01-01", "")
	if _, err := pool.Exec(ctx, `INSERT INTO shift_rosters (id, employment_id, template_id, date) VALUES ($1, $2, $3, $4::date)`, uuid.New(), employmentID, templateID, futureDate); err != nil {
		t.Fatalf("insert fixed shift: %v", err)
	}

	event := ScheduleOfficeCoverageEvent{ApprovalInstanceID: approvalID, EmployerID: employerID, EmploymentID: employmentID, BusinessDate: futureDate, Mode: "office"}
	if inserted, err := EnqueueScheduleOfficeCoverageRefresh(ctx, pool, event); err != nil || !inserted {
		t.Fatalf("enqueue = inserted:%v err:%v", inserted, err)
	}
	jobID, payload, _, staleLease, found, err := ClaimScheduleOfficeJob(ctx, pool, time.Minute)
	if err != nil || !found {
		t.Fatalf("claim = found:%v err:%v", found, err)
	}
	// Simulate another worker reclaiming the lease before this worker commits publication.
	if _, err := pool.Exec(ctx, `UPDATE outbox_jobs SET locked_until = NOW() - interval '1 second' WHERE id = $1`, jobID); err != nil {
		t.Fatalf("expire lease: %v", err)
	}
	_, _, _, activeLease, found, err := ClaimScheduleOfficeJob(ctx, pool, time.Minute)
	if err != nil || !found || activeLease == staleLease {
		t.Fatalf("reclaim = found:%v err:%v", found, err)
	}

	repo := ScheduleRepository{DB: pool}
	if _, err := repo.PublishSystemScheduleOfficeFenced(ctx, payload, jobID, staleLease); !errors.Is(err, ErrOutboxLeaseLost) {
		t.Fatalf("stale fenced publish error = %v, want ErrOutboxLeaseLost", err)
	}
	var revCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schedule_day_revisions WHERE employment_id = $1 AND business_date = $2::date`, employmentID, futureDate).Scan(&revCount); err != nil {
		t.Fatalf("count revisions after stale publish: %v", err)
	}
	if revCount != 0 {
		t.Fatalf("stale lease committed %d revisions, want 0", revCount)
	}

	batchID, err := repo.PublishSystemScheduleOfficeFenced(ctx, payload, jobID, activeLease)
	if err != nil || batchID == "" || batchID == uuid.Nil.String() {
		t.Fatalf("active fenced publish = batch:%q err:%v", batchID, err)
	}
	if err := CompleteScheduleOfficeJob(ctx, pool, jobID, activeLease, batchID); err != nil {
		t.Fatalf("complete active job: %v", err)
	}
}

func TestIntegrationScheduleOfficeConcurrentPublishRaceAndCrashReplay(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	employerID, employeeID, employmentID, actorID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	templateID, versionID, approvalA := uuid.New(), uuid.New(), uuid.New()
	futureDate := time.Now().UTC().AddDate(0, 0, 6).Format("2006-01-02")

	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration-test-hash')`, []any{actorID, actorID.String() + "@invalid.test"}},
		{`INSERT INTO employers (id, name) VALUES ($1, 'race-office-employer')`, []any{employerID}},
		{`INSERT INTO approval_workflow_instances (id, entity_type, entity_id, status) VALUES ($1, 'schedule_policy', $1, 'approved')`, []any{approvalA}},
		{`INSERT INTO schedule_office_policies (id, employer_id, approval_instance_id, effective_from, effective_to, status, created_by) VALUES ($1, $2, $3, $4::date, $4::date, 'active', $5)`, []any{uuid.New(), employerID, approvalA, futureDate, actorID}},
		{`INSERT INTO shift_templates (id, name) VALUES ($1, 'race-shift-tpl')`, []any{templateID}},
		{`INSERT INTO shift_versions (id, template_id, version_number, name, effective_from, change_type, created_by) VALUES ($1, $2, 1, 'v1', DATE '2026-01-01', 'create', $3)`, []any{versionID, templateID, actorID}},
		{`INSERT INTO shift_default_intervals (id, version_id, sort_order, start_time, end_time) VALUES (gen_random_uuid(), $1, 0, '08:00', '17:00')`, []any{versionID}},
	} {
		if _, err := pool.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("fixture exec %s: %v", q.sql, err)
		}
	}
	seedIntegrationEmployeeGraphWithRange(t, ctx, pool, employeeID, employerID, employmentID, employeeID.String(), "race-emp", "2026-01-01", "2026-01-01", "")
	if _, err := pool.Exec(ctx, `INSERT INTO shift_rosters (id, employment_id, template_id, date) VALUES ($1, $2, $3, $4::date)`, uuid.New(), employmentID, templateID, futureDate); err != nil {
		t.Fatalf("insert fixed shift: %v", err)
	}

	// Enqueue two jobs targeting the same (employment_id, business_date) to trigger real DB concurrency.
	event := ScheduleOfficeCoverageEvent{ApprovalInstanceID: approvalA, EmployerID: employerID, EmploymentID: employmentID, BusinessDate: futureDate, Mode: "office"}
	if inserted, err := EnqueueScheduleOfficeCoverageRefresh(ctx, pool, event); err != nil || !inserted {
		t.Fatalf("enqueue primary = inserted:%v err:%v", inserted, err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO outbox_jobs (id, job_type, payload, status, created_at, updated_at, dedupe_key, attempts, available_at)
		SELECT gen_random_uuid(), job_type, payload, 'pending', NOW(), NOW(), dedupe_key || ':race', 0, NOW()
		FROM outbox_jobs
		WHERE job_type = $1 AND payload->>'employment_id' = $2
		LIMIT 1
	`, ScheduleOfficeCoverageRefreshJob, employmentID.String()); err != nil {
		t.Fatalf("insert racing outbox job: %v", err)
	}

	type claimedJob struct {
		id, lease string
		payload   []byte
	}
	var jobs []claimedJob
	for len(jobs) < 2 {
		id, payload, _, lease, found, err := ClaimScheduleOfficeJob(ctx, pool, time.Minute)
		if err != nil || !found {
			t.Fatalf("claim concurrent job %d: found=%v err=%v", len(jobs), found, err)
		}
		jobs = append(jobs, claimedJob{id: id, lease: lease, payload: payload})
	}

	repo := ScheduleRepository{DB: pool}
	startGate := make(chan struct{})
	batches := make([]string, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startGate
			batches[idx], errs[idx] = repo.PublishSystemScheduleOfficeFenced(ctx, jobs[idx].payload, jobs[idx].id, jobs[idx].lease)
		}(i)
	}
	close(startGate)
	wg.Wait()

	for i := range 2 {
		if errs[i] != nil {
			t.Fatalf("concurrent worker %d failed: %v", i, errs[i])
		}
		if batches[i] == "" || batches[i] == uuid.Nil.String() {
			t.Fatalf("concurrent worker %d returned invalid batch ID %q", i, batches[i])
		}
	}
	if batches[0] != batches[1] {
		t.Fatalf("concurrent workers observed different batch IDs: %q vs %q", batches[0], batches[1])
	}

	var revCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schedule_day_revisions WHERE employment_id = $1 AND business_date = $2::date`, employmentID, futureDate).Scan(&revCount); err != nil {
		t.Fatalf("count revisions: %v", err)
	}
	if revCount != 1 {
		t.Fatalf("revision count after concurrent publish = %d, want 1", revCount)
	}

	// Simulate crash-after-commit on job 0: expire lease before CompleteScheduleOfficeJob, reclaim, replay publish, then complete.
	if err := CompleteScheduleOfficeJob(ctx, pool, jobs[1].id, jobs[1].lease, batches[1]); err != nil {
		t.Fatalf("complete job 1: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE outbox_jobs SET locked_until = NOW() - interval '1 second' WHERE id = $1`, jobs[0].id); err != nil {
		t.Fatalf("expire crashed job lease: %v", err)
	}
	reclaimedID, reclaimedPayload, attempt, reclaimedLease, found, err := ClaimScheduleOfficeJob(ctx, pool, time.Minute)
	if err != nil || !found || reclaimedID != jobs[0].id || attempt != 2 {
		t.Fatalf("reclaim crashed job = id:%q attempt:%d found:%v err:%v", reclaimedID, attempt, found, err)
	}
	replayedBatch, err := repo.PublishSystemScheduleOfficeFenced(ctx, reclaimedPayload, reclaimedID, reclaimedLease)
	if err != nil || replayedBatch != batches[0] {
		t.Fatalf("crash-after-commit replay = batch:%q want:%q err:%v", replayedBatch, batches[0], err)
	}
	if err := CompleteScheduleOfficeJob(ctx, pool, reclaimedID, reclaimedLease, replayedBatch); err != nil {
		t.Fatalf("complete replayed job: %v", err)
	}
}

func TestIntegrationMonitorOutboxTelemetryTruncation(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `INSERT INTO outbox_jobs (id, job_type, payload, status)
		SELECT gen_random_uuid(), 'a_truncation_' || n::text, '{}'::jsonb, 'pending'
		FROM generate_series(1, 101) n`); err != nil {
		t.Fatal(err)
	}
	telemetry, err := (MonitorRepository{DB: tx}).GetOutboxTelemetry(ctx)
	if err != nil || !telemetry.Truncated || len(telemetry.TaskTypeReliability) != 100 {
		t.Fatalf("expected truncated 100 types, got %d truncated=%v err=%v", len(telemetry.TaskTypeReliability), telemetry.Truncated, err)
	}
}

func TestIntegrationMonitorOutboxTelemetryReportsBacklogAndDeadLetter(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	jobType := "TestOutboxTelemetry_" + uuid.NewString()[:8]
	pendingOldID := uuid.New()
	processingID := uuid.New()
	deadID := uuid.New()
	completedID := uuid.New()
	now := time.Now().UTC()

	for _, row := range []struct {
		id     uuid.UUID
		status string
		avail  time.Time
	}{
		{pendingOldID, "pending", now.Add(-2 * time.Hour)},
		{processingID, "processing", now.Add(-1 * time.Hour)},
		{deadID, "dead_letter", now.Add(-30 * time.Minute)},
		{completedID, "completed", now.Add(-10 * time.Minute)},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO outbox_jobs (id, job_type, payload, status, created_at, updated_at, available_at, attempts)
			VALUES ($1, $2, '{}'::jsonb, $3, $4, $4, $4, 1)
		`, row.id, jobType, row.status, row.avail); err != nil {
			t.Fatalf("insert outbox telemetry fixture %s: %v", row.status, err)
		}
	}

	repo := MonitorRepository{DB: pool, SystemDB: pool}
	telemetry, err := repo.GetOutboxTelemetry(ctx)
	if err != nil {
		t.Fatalf("GetOutboxTelemetry: %v", err)
	}
	found := false
	for _, item := range telemetry.TaskTypeReliability {
		if item.TaskType == jobType {
			found = true
			if item.Pending != 1 || item.Processing != 1 || item.Failed != 0 || item.DeadLetter != 1 || item.Completed != 1 {
				t.Fatalf("unexpected reliability counts for %s: %+v", jobType, item)
			}
		}
	}
	if !found {
		t.Fatalf("job type %s missing from TaskTypeReliability: %+v", jobType, telemetry.TaskTypeReliability)
	}
	if telemetry.OldestQueuedJob == nil {
		t.Fatal("expected non-nil OldestQueuedJob")
	}
	if _, err := pool.Exec(ctx, `DELETE FROM outbox_jobs WHERE job_type = $1`, jobType); err != nil {
		t.Fatalf("cleanup telemetry fixture: %v", err)
	}
}
