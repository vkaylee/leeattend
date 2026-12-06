//go:build integration

package repository

import (
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

func TestIntegrationConcurrentTerminationsCloseSharedTenure(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	employee, employerA, employerB, segmentA, segmentB, user := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, employer := range []uuid.UUID{employerA, employerB} {
		if _, err := pool.Exec(ctx, `INSERT INTO employers (id,name) VALUES ($1,'import concurrency')`, employer); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (id,email,password_hash) VALUES ($1,$2,'test-hash')`, user, user.String()+"@invalid.test"); err != nil {
		t.Fatal(err)
	}
	tenure, _ := seedIntegrationEmployeeGraph(t, ctx, pool, employee, employerA, segmentA, uuid.NewString(), "Test Person", "2020-01-01", nil, nil)
	if _, err := pool.Exec(ctx, `UPDATE employee_tenures SET user_id=$1 WHERE id=$2`, user, tenure); err != nil {
		t.Fatal(err)
	}
	relationshipB := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO employment_relationships (id,employee_id,employer_id,tenure_id,status,start_date) VALUES ($1,$2,$3,$4,'active','2020-01-01')`, relationshipB, employee, employerB, tenure); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO employment_segments (id,employee_id,employer_id,relationship_id,status,start_date,employment_type) VALUES ($1,$2,$3,$4,'active','2020-01-01','full_time')`, segmentB, employee, employerB, relationshipB); err != nil {
		t.Fatal(err)
	}
	var initialVersion int
	if err := pool.QueryRow(ctx, `SELECT auth_version FROM users WHERE id=$1`, user).Scan(&initialVersion); err != nil {
		t.Fatal(err)
	}
	repo := EmployeeImportRepository{DB: pool}
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, segment := range []uuid.UUID{segmentA, segmentB} {
		wg.Add(1)
		go func(id uuid.UUID) {
			defer wg.Done()
			<-start
			count, err := repo.TerminateEmploymentsTransactional(ctx, []api.TerminationJobRow{{EmploymentID: id, TerminationDate: "2025-01-01", TerminationReason: "other"}})
			if err == nil && count != 1 {
				t.Errorf("terminated count %d", count)
			}
			results <- err
		}(segment)
	}
	close(start)
	wg.Wait()
	close(results)
	for err := range results {
		if err != nil {
			t.Fatal(err)
		}
	}
	var ended bool
	var version int
	if err := pool.QueryRow(ctx, `SELECT end_date IS NOT NULL FROM employee_tenures WHERE id=$1`, tenure).Scan(&ended); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT auth_version FROM users WHERE id=$1`, user).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if !ended || version != initialVersion+1 {
		t.Fatalf("tenure ended=%v version delta=%d", ended, version-initialVersion)
	}
}
