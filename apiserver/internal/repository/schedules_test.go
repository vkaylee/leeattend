package repository

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestGetOfficialSchedulesQueryUsesCurrentRevisionAndOfficialSegments(t *testing.T) {
	queries := make([]string, 0, 2)
	db := &fakeDBTX{
		queryRowFn: func(_ context.Context, query string, _ ...any) pgx.Row {
			queries = append(queries, query)
			return fakeRow{scanFn: func(dest ...any) error { *(dest[0].(*int64)) = 0; return nil }}
		},
		queryFn: func(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
			queries = append(queries, query)
			return &fakeRows{}, nil
		},
	}
	if _, err := (ScheduleRepository{DB: db}).GetOfficialSchedules(context.Background(), time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC), nil, 1, 50); err != nil {
		t.Fatalf("official schedules: %v", err)
	}
	if len(queries) != 2 || !strings.Contains(queries[1], "schedule_day_revisions") || !strings.Contains(queries[1], "state IN ('published', 'explicit_off')") || !strings.Contains(queries[1], "ws.schedule_revision_id = r.id") || !strings.Contains(queries[1], "sv.id = ws.selected_shift_version_id") {
		t.Fatalf("official query missing current revision joins: %v", queries)
	}
	if strings.Contains(queries[1], "shift_rosters") || strings.Contains(queries[1], "working_pattern_assignment_rules") {
		t.Fatalf("official query must not resolve legacy sources: %s", queries[1])
	}
}

func TestLoadDeptHistory_UsesEmploymentSegments(t *testing.T) {
	employeeID := uuid.New()
	departmentID := uuid.New()
	var query string
	db := &fakeDBTX{
		queryFn: func(_ context.Context, sql string, args ...any) (pgx.Rows, error) {
			query = sql
			if len(args) != 1 || args[0].([]uuid.UUID)[0] != employeeID {
				t.Fatalf("unexpected employee IDs: %v", args)
			}
			return &fakeRows{rows: [][]any{{employeeID, departmentID, "2026-01-01"}}}, nil
		},
	}

	history, err := loadDeptHistory(context.Background(), db, []uuid.UUID{employeeID})
	if err != nil {
		t.Fatalf("load department history: %v", err)
	}
	if strings.Contains(query, "employee_department_history") {
		t.Fatalf("stale department history table query: %s", query)
	}
	if !strings.Contains(query, "FROM employment_segments") || !strings.Contains(query, "deleted_at IS NULL") {
		t.Fatalf("expected active employment segments query, got %s", query)
	}
	entries := history[employeeID]
	if len(entries) != 1 || entries[0].departmentID != departmentID {
		t.Fatalf("unexpected department history: %+v", entries)
	}
}

func TestLoadBreakWorkedOverridesUsesApprovedRows(t *testing.T) {
	queries := make([]string, 0, 1)
	employmentID, segmentID, overrideID := uuid.New(), uuid.New(), uuid.New()
	start := time.Date(2026, 11, 20, 12, 15, 0, 0, time.UTC)
	end := time.Date(2026, 11, 20, 12, 45, 0, 0, time.UTC)
	db := &fakeDBTX{queryFn: func(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
		queries = append(queries, query)
		return &fakeRows{rows: [][]any{{overrideID, employmentID, "2026-11-20", segmentID, start, end, 30, "approved"}}}, nil
	}}
	overrides, err := loadBreakWorkedOverrides(context.Background(), db, []uuid.UUID{employmentID}, "2026-11-20", "2026-11-20")
	if err != nil {
		t.Fatalf("load break worked overrides: %v", err)
	}
	items := overrides[scheduleDayKey{employmentID: employmentID, date: "2026-11-20"}]
	if len(items) != 1 || items[0].ID != overrideID || items[0].SegmentID != segmentID || items[0].Minutes != 30 || items[0].Status != "approved" {
		t.Fatalf("unexpected overrides: %+v", overrides)
	}
	if len(queries) != 1 || !strings.Contains(queries[0], "status = 'approved'") || !strings.Contains(queries[0], "override_type = 'break_worked'") {
		t.Fatalf("query missing approved typed filter: %v", queries)
	}
}

func TestSelectEffectiveShiftVersion(t *testing.T) {
	templateID, firstVersion, secondVersion := uuid.New(), uuid.New(), uuid.New()
	firstFrom := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	firstTo := time.Date(2026, time.June, 30, 0, 0, 0, 0, time.UTC)
	secondFrom := time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)
	shifts := map[uuid.UUID]shiftTemplateInfo{templateID: {versions: []shiftVersionInfo{{id: firstVersion, effectiveFrom: firstFrom, effectiveTo: &firstTo}, {id: secondVersion, effectiveFrom: secondFrom}}}}

	version, selected, conflict := selectEffectiveShiftVersion(shifts, templateID, time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC))
	if !selected || conflict || version.id != secondVersion {
		t.Fatalf("expected effective successor version, got selected=%t conflict=%t version=%v", selected, conflict, version.id)
	}
}

func TestResolveUnifiedScheduleDay_F1_PersonalFixedBeatsHighPriorityGroupRule(t *testing.T) {
	employmentID, employeeID, personalShift, groupShift := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	personalVersionID, groupVersionID := uuid.New(), uuid.New()
	date := time.Date(2026, time.October, 20, 0, 0, 0, 0, time.UTC)
	rules := []unifiedScheduleRule{
		{
			ruleID: uuid.New(), ruleVersionID: &groupVersionID, name: "High Priority Group",
			scopeTier: "group", priority: 100, actionType: "fixed_shift", templateIDs: []uuid.UUID{groupShift},
		},
		{
			ruleID: uuid.New(), ruleVersionID: &personalVersionID, name: "Personal Fixed",
			scopeTier: "personal", priority: 1, employmentID: &employmentID, actionType: "fixed_shift", templateIDs: []uuid.UUID{personalShift},
		},
	}

	res := resolveUnifiedScheduleDay(employmentID, employeeID, "E-1", nil, date, int(date.Weekday()), nil, nil, nil, nil, rules)
	if res.outcome != "work" || res.source != "assignment_rule" || len(res.shiftIDs) != 1 || *res.shiftIDs[0] != personalShift {
		t.Fatalf("F1 failed: got outcome=%q source=%q shifts=%v", res.outcome, res.source, res.shiftIDs)
	}
	if res.ruleVersionID == nil || *res.ruleVersionID != personalVersionID {
		t.Fatalf("F1 failed: expected personalVersionID=%s got %v", personalVersionID, res.ruleVersionID)
	}
}

func TestResolveUnifiedScheduleDay_F2_RosterExplicitOffBeatsPersonalRule(t *testing.T) {
	employmentID, employeeID, personalShift, rosterID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	date := time.Date(2026, time.October, 20, 0, 0, 0, 0, time.UTC)
	key := employmentID.String() + ":2026-10-20"
	rosters := map[string]rosterAssignment{key: {id: rosterID, shiftID: nil}}
	rules := []unifiedScheduleRule{{
		ruleID: uuid.New(), name: "Personal Fixed", scopeTier: "personal", priority: 50,
		employmentID: &employmentID, actionType: "fixed_shift", templateIDs: []uuid.UUID{personalShift},
	}}

	res := resolveUnifiedScheduleDay(employmentID, employeeID, "E-1", nil, date, int(date.Weekday()), nil, nil, nil, rosters, rules)
	if res.outcome != "explicit_off" || res.source != "roster" || res.rosterID == nil || *res.rosterID != rosterID {
		t.Fatalf("F2 failed: got %+v", res)
	}
}

func TestResolveUnifiedScheduleDay_F3_SamePriorityGroupRulesConflict(t *testing.T) {
	employmentID, employeeID, s1, s2 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	date := time.Date(2026, time.October, 20, 0, 0, 0, 0, time.UTC)
	rules := []unifiedScheduleRule{
		{ruleID: uuid.New(), name: "Group A", scopeTier: "group", priority: 50, actionType: "fixed_shift", templateIDs: []uuid.UUID{s1}},
		{ruleID: uuid.New(), name: "Group B", scopeTier: "group", priority: 50, actionType: "fixed_shift", templateIDs: []uuid.UUID{s2}},
	}

	res := resolveUnifiedScheduleDay(employmentID, employeeID, "E-1", nil, date, int(date.Weekday()), nil, nil, nil, nil, rules)
	if res.outcome != "conflict" || res.source != "conflict" {
		t.Fatalf("F3 failed: expected conflict got %+v", res)
	}
}

func TestResolveUnifiedScheduleDay_F4_WinningRuleNoMatchFallsThrough(t *testing.T) {
	employmentID, employeeID, s1, s2 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	sunday := time.Date(2026, time.October, 25, 0, 0, 0, 0, time.UTC) // Sunday = 0
	vLow := uuid.New()
	rules := []unifiedScheduleRule{
		{
			ruleID: uuid.New(), name: "Mon-Fri Pattern", scopeTier: "group", priority: 50,
			actionType: "pattern", patternType: "weekly",
			patternDetails: map[int]patternDayDetail{1: {templateIDs: []uuid.UUID{s1}}}, // Sunday omitted -> no_match
		},
		{
			ruleID: uuid.New(), ruleVersionID: &vLow, name: "Sunday Fallback", scopeTier: "group", priority: 10,
			actionType: "pattern", patternType: "weekly",
			patternDetails: map[int]patternDayDetail{0: {templateIDs: []uuid.UUID{s2}}},
		},
	}

	res := resolveUnifiedScheduleDay(employmentID, employeeID, "E-1", nil, sunday, int(sunday.Weekday()), nil, nil, nil, nil, rules)
	if res.outcome != "work" || len(res.shiftIDs) != 1 || *res.shiftIDs[0] != s2 || res.ruleVersionID == nil || *res.ruleVersionID != vLow {
		t.Fatalf("F4 failed: expected fallback work s2 got %+v", res)
	}
}

func TestResolveUnifiedScheduleDay_F5_WinningRuleExplicitOffBlocksFallback(t *testing.T) {
	employmentID, employeeID, s2 := uuid.New(), uuid.New(), uuid.New()
	sunday := time.Date(2026, time.October, 25, 0, 0, 0, 0, time.UTC) // Sunday = 0
	vHigh := uuid.New()
	rules := []unifiedScheduleRule{
		{
			ruleID: uuid.New(), ruleVersionID: &vHigh, name: "Sunday Explicit Off", scopeTier: "group", priority: 50,
			actionType: "pattern", patternType: "weekly",
			patternDetails: map[int]patternDayDetail{0: {explicitOff: true}},
		},
		{
			ruleID: uuid.New(), name: "Fallback Shift", scopeTier: "group", priority: 10,
			actionType: "fixed_shift", templateIDs: []uuid.UUID{s2},
		},
	}

	res := resolveUnifiedScheduleDay(employmentID, employeeID, "E-1", nil, sunday, int(sunday.Weekday()), nil, nil, nil, nil, rules)
	if res.outcome != "explicit_off" || res.ruleVersionID == nil || *res.ruleVersionID != vHigh {
		t.Fatalf("F5 failed: expected explicit_off blocking fallback got %+v", res)
	}
}

func TestResolveUnifiedScheduleDay_F9_GroupRuleRotationPatternDSTSafe(t *testing.T) {
	employmentID, employeeID, shiftA, shiftB := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("load timezone: %v", err)
	}
	anchor := time.Date(2026, time.March, 7, 0, 0, 0, 0, loc) // before US spring-forward DST
	date := time.Date(2026, time.March, 10, 0, 0, 0, 0, loc)  // 3 calendar days later -> cycle day 3
	cycleLen := 4
	rules := []unifiedScheduleRule{{
		ruleID: uuid.New(), name: "4-Day Rotation", scopeTier: "group", priority: 30,
		actionType: "pattern", patternType: "rotation", anchorDate: &anchor, cycleLengthDays: &cycleLen,
		patternDetails: map[int]patternDayDetail{
			0: {templateIDs: []uuid.UUID{shiftA}},
			3: {templateIDs: []uuid.UUID{shiftB}},
		},
	}}

	res := resolveUnifiedScheduleDay(employmentID, employeeID, "E-1", nil, date, int(date.Weekday()), nil, nil, nil, nil, rules)
	if res.outcome != "work" || len(res.shiftIDs) != 1 || *res.shiftIDs[0] != shiftB {
		t.Fatalf("F9 failed: expected rotation cycle day 3 shiftB got %+v", res)
	}
}

func TestSanitizedPreviewDay_F7AndF8_MultiShiftNonOverlapAndOverlapConflict(t *testing.T) {
	empID := uuid.New()
	morningTpl, eveningTpl, overlapTpl := uuid.New(), uuid.New(), uuid.New()
	morningVer, eveningVer, overlapVer := uuid.New(), uuid.New(), uuid.New()
	effFrom := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	str := func(v string) *string { return &v }
	shifts := map[uuid.UUID]shiftTemplateInfo{
		morningTpl: {name: "Morning", versions: []shiftVersionInfo{{id: morningVer, effectiveFrom: effFrom, intervals: []shiftIntervalInfo{{sortOrder: 0, startTime: str("06:00:00"), endTime: str("10:00:00")}}}}},
		eveningTpl: {name: "Evening", versions: []shiftVersionInfo{{id: eveningVer, effectiveFrom: effFrom, intervals: []shiftIntervalInfo{{sortOrder: 0, startTime: str("16:00:00"), endTime: str("20:00:00")}}}}},
		overlapTpl: {name: "Overlap", versions: []shiftVersionInfo{{id: overlapVer, effectiveFrom: effFrom, intervals: []shiftIntervalInfo{{sortOrder: 0, startTime: str("08:00:00"), endTime: str("17:00:00")}}}}},
	}

	// F7: Non-overlapping morning + evening shifts produce single work day with distinct shift_group_keys.
	okDay, err := sanitizedPreviewDay(resolvedScheduleDay{
		employmentID: empID, date: "2026-10-20", outcome: "work", source: "assignment_rule", timezone: "UTC",
		shiftIDs: []*uuid.UUID{&morningTpl, &eveningTpl},
	}, shifts)
	if err != nil {
		t.Fatalf("F7 sanitizedPreviewDay err: %v", err)
	}
	if okDay["status"] != "work" {
		t.Fatalf("F7 expected status=work got %+v", okDay)
	}
	intervals := okDay["intervals"].([]map[string]any)
	if len(intervals) != 2 || intervals[0]["shift_group_key"] == intervals[1]["shift_group_key"] {
		t.Fatalf("F7 expected 2 intervals with distinct shift_group_key got %+v", intervals)
	}
	versionIDs := okDay["shift_version_ids"].([]string)
	if len(versionIDs) != 2 || versionIDs[0] != morningVer.String() || versionIDs[1] != eveningVer.String() {
		t.Fatalf("F7 expected both shift_version_ids got %+v", versionIDs)
	}

	// F8: Overlapping shifts on same business date produce conflict.
	conflictDay, err := sanitizedPreviewDay(resolvedScheduleDay{
		employmentID: empID, date: "2026-10-20", outcome: "work", source: "assignment_rule", timezone: "UTC",
		shiftIDs: []*uuid.UUID{&morningTpl, &overlapTpl},
	}, shifts)
	if err != nil {
		t.Fatalf("F8 sanitizedPreviewDay err: %v", err)
	}
	if conflictDay["status"] != "conflict" {
		t.Fatalf("F8 expected status=conflict got %+v", conflictDay)
	}
}
