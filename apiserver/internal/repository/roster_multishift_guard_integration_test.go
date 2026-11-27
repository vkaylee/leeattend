//go:build integration

package repository

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

func TestIntegrationSingleShiftRosterWritesRejectMultiShiftWithoutPartialChanges(t *testing.T) {
	pool, ctx, employmentID, _, templateID, _ := seedAttendanceSegmentFixture(t, "roster-multi-guard")
	extraID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO shift_templates (id, name) VALUES ($1, 'roster-multi-extra')`, extraID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO shift_rosters (id, employment_id, date, template_id, additional_shifts) VALUES (gen_random_uuid(), $1, DATE '2026-11-21', $2, jsonb_build_array(jsonb_build_object('template_id', $3::text)))`, employmentID, templateID, extraID.String()); err != nil {
		t.Fatal(err)
	}
	repo := RosterRepository{DB: pool}
	_, err := repo.UpsertRoster(ctx, api.CreateRosterRequest{EmploymentID: employmentID, Date: "2026-11-21"})
	if !errors.Is(err, api.ErrRosterConflict) {
		t.Fatalf("single upsert error=%v, want roster conflict", err)
	}
	err = repo.BulkUpsertRoster(ctx, employmentID, []api.RosterItem{{Date: "2026-11-20"}, {Date: "2026-11-21"}})
	if !errors.Is(err, api.ErrRosterConflict) {
		t.Fatalf("bulk upsert error=%v, want roster conflict", err)
	}
	var count, extras int
	var saved uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT count(*), max(jsonb_array_length(additional_shifts)), (array_agg(template_id))[1] FROM shift_rosters WHERE employment_id = $1`, employmentID).Scan(&count, &extras, &saved); err != nil {
		t.Fatal(err)
	}
	if count != 1 || extras != 1 || saved != templateID {
		t.Fatalf("roster changed after rejected writes: count=%d extras=%d template=%s", count, extras, saved)
	}
}
