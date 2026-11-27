//go:build integration

package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

func TestIntegrationAssignmentHistoryIncludesPersonalRuleVersions(t *testing.T) {
	pool, ctx, employmentID, employeeID, templateID, _ := seedAttendanceSegmentFixture(t, "rule-history")
	secondTemplate := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO shift_templates (id, name) VALUES ($1, 'second-shift')`, secondTemplate); err != nil {
		t.Fatalf("insert second template: %v", err)
	}
	start := "2026-11-20"
	repo := AssignmentRuleRepository{DB: pool}
	fixed, err := repo.CreateAssignmentRule(ctx, uuid.Nil, api.CreateAssignmentRuleRequest{
		Name: "fixed history", ScopeTier: "personal", EmploymentID: &employmentID,
		ActionType: "fixed_shift", TemplateIDs: []uuid.UUID{templateID, secondTemplate}, StartDate: &start,
	})
	if err != nil {
		t.Fatalf("create fixed rule: %v", err)
	}
	off, err := repo.CreateAssignmentRule(ctx, uuid.Nil, api.CreateAssignmentRuleRequest{
		Name: "off history", ScopeTier: "personal", EmploymentID: &employmentID,
		ActionType: "explicit_off", StartDate: &start,
	})
	if err != nil {
		t.Fatalf("create off rule: %v", err)
	}
	rows, err := pool.Query(ctx, assignmentHistoryQuery+` WHERE employee_id = $1 ORDER BY created_at DESC`, employeeID)
	if err != nil {
		t.Fatalf("query history: %v", err)
	}
	defer rows.Close()
	items := make(map[uuid.UUID]api.AssignmentHistory)
	for rows.Next() {
		item, err := scanAssignmentHistory(rows)
		if err != nil {
			t.Fatalf("scan history: %v", err)
		}
		items[item.ID] = item
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read history: %v", err)
	}
	if item, ok := items[fixed.VersionID]; !ok || item.AssignmentType != "fixed" || item.ShiftName == nil || *item.ShiftName != "rule-history-template, second-shift" || item.DateRange != "2026-11-20 -> ∞" {
		t.Fatalf("fixed version history = %+v, found=%v", item, ok)
	}
	if item, ok := items[off.VersionID]; !ok || item.AssignmentType != "explicit_off" || item.ShiftName != nil {
		t.Fatalf("off version history = %+v, found=%v", item, ok)
	}
}
