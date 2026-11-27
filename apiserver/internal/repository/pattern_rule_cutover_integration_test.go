//go:build integration

package repository

import (
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

func TestIntegrationConcurrentBulkPatternAssignmentSerializesConflicts(t *testing.T) {
	pool, ctx, employmentID, _, _, _ := seedAttendanceSegmentFixture(t, "pattern-concurrent")
	patternID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO working_patterns (id, name, pattern_type) VALUES ($1, 'concurrent-pattern', 'weekly')`, patternID); err != nil {
		t.Fatal(err)
	}
	repo := WorkingPatternRepository{DB: pool}
	req := api.BulkAssignPatternRequest{EmploymentIDs: []uuid.UUID{employmentID}, PatternID: patternID, StartDate: "2026-11-20"}
	var wg sync.WaitGroup
	results := make([]api.BulkAssignPatternResponse, 2)
	errs := make([]error, 2)
	start := make(chan struct{})
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = repo.BulkAssignPattern(ctx, req)
		}(i)
	}
	close(start)
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || results[0].SuccessCount+results[1].SuccessCount != 1 || len(results[0].FailedEmployees)+len(results[1].FailedEmployees) != 1 {
		t.Fatalf("results=%+v errors=%v, want one success and one conflict", results, errs)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schedule_assignment_rule_versions WHERE employment_id = $1 AND action_type = 'pattern' AND status = 'active'`, employmentID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("active pattern count=%d err=%v, want 1", count, err)
	}
}

func TestIntegrationPatternAssignmentUsesVersionedRules(t *testing.T) {
	pool, ctx, employmentID, _, _, _ := seedAttendanceSegmentFixture(t, "pattern-rule")
	patternID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO working_patterns (id, name, pattern_type) VALUES ($1, 'pattern-rule', 'weekly')`, patternID); err != nil {
		t.Fatal(err)
	}
	anchor := "2026-11-20"
	repo := WorkingPatternRepository{DB: pool}
	invalidEnd := "2026-11-19"
	if err := repo.CheckPatternCompliance(ctx, employmentID, api.AssignPatternRequest{PatternID: patternID, StartDate: anchor, EndDate: &invalidEnd}); err != api.ErrPatternValidation {
		t.Fatalf("empty pattern with invalid date range: got %v, want pattern validation error", err)
	}
	item, err := repo.AssignPattern(ctx, employmentID, api.AssignPatternRequest{PatternID: patternID, StartDate: anchor, AnchorDate: &anchor})
	if err != nil {
		t.Fatalf("assign pattern: %v", err)
	}
	history, err := repo.EmploymentPatternHistory(ctx, employmentID)
	if err != nil || len(history) != 1 || history[0].ID != item.ID || history[0].AnchorDate == nil || *history[0].AnchorDate != anchor {
		t.Fatalf("pattern history=%+v err=%v", history, err)
	}
	result, err := repo.BulkAssignPattern(ctx, api.BulkAssignPatternRequest{EmploymentIDs: []uuid.UUID{employmentID}, PatternID: patternID, StartDate: anchor})
	if err != nil || result.SuccessCount != 0 || len(result.FailedEmployees) != 1 || result.FailedEmployees[0] != employmentID {
		t.Fatalf("duplicate bulk assignment=%+v err=%v", result, err)
	}
}
