//go:build integration

package repository

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

func TestIntegrationUnifiedResolverVersionedRulesAndMultiShift(t *testing.T) {
	pool, ctx := requireIntegrationDatabase(t)
	employerID, employeeID, employmentID, actorID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	morningTpl, morningVer := uuid.New(), uuid.New()
	eveningTpl, eveningVer := uuid.New(), uuid.New()
	overlapTpl, overlapVer := uuid.New(), uuid.New()
	nightTpl, nightVer := uuid.New(), uuid.New()
	weeklyPat, rotPat := uuid.New(), uuid.New()

	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatalf("fixture exec failed: %v", err)
		}
	}

	mustExec(`INSERT INTO employers (id, name) VALUES ($1, 'unified-resolver-emp')`, employerID)
	seedIntegrationEmployeeGraphWithRange(t, ctx, pool, employeeID, employerID, employmentID, "EMP-"+employeeID.String()[:8], "Unified Resolver Person", "2026-01-01", "2026-01-01", "2026-12-31")
	mustExec(`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'hash')`, actorID, actorID.String()+"@invalid.test")

	seedShift := func(tplID, verID uuid.UUID, name, start, end string, startOff, endOff int) {
		mustExec(`INSERT INTO shift_templates (id, name) VALUES ($1, $2)`, tplID, name)
		mustExec(`INSERT INTO shift_versions (id, template_id, version_number, name, effective_from, change_type, created_by) VALUES ($1, $2, 1, $3, DATE '2026-01-01', 'create', $4)`, verID, tplID, name, actorID)
		mustExec(`INSERT INTO shift_default_intervals (id, version_id, sort_order, start_time, end_time, start_day_offset, end_day_offset) VALUES (gen_random_uuid(), $1, 0, $2::time, $3::time, $4, $5)`, verID, start, end, startOff, endOff)
	}
	seedShift(morningTpl, morningVer, "Morning 06-10", "06:00", "10:00", 0, 0)
	seedShift(eveningTpl, eveningVer, "Evening 16-20", "16:00", "20:00", 0, 0)
	seedShift(overlapTpl, overlapVer, "Overlap 08-17", "08:00", "17:00", 0, 0)
	seedShift(nightTpl, nightVer, "Night 22-07", "22:00", "07:00", 0, 1)

	// Weekly pattern: Mon(1)=Morning, Sun(0)=explicit_off, Sat(6)=omitted (no_match).
	mustExec(`INSERT INTO working_patterns (id, name, pattern_type) VALUES ($1, 'Unified Weekly', 'weekly')`, weeklyPat)
	mustExec(`INSERT INTO working_pattern_details (id, pattern_id, schedule_day, template_id, sort_order) VALUES
		(gen_random_uuid(), $1, 1, $2, 0),
		(gen_random_uuid(), $1, 0, NULL, 0)`, weeklyPat, morningTpl)

	// 4-day rotation pattern: day 0=Morning, day 2=Evening.
	mustExec(`INSERT INTO working_patterns (id, name, pattern_type, cycle_length_days) VALUES ($1, 'Unified Rotation', 'rotation', 4)`, rotPat)
	mustExec(`INSERT INTO working_pattern_details (id, pattern_id, schedule_day, template_id, sort_order) VALUES
		(gen_random_uuid(), $1, 0, $2, 0),
		(gen_random_uuid(), $1, 2, $3, 0)`, rotPat, morningTpl, eveningTpl)

	ruleRepo := AssignmentRuleRepository{DB: pool}
	scheduleRepo := ScheduleRepository{DB: pool}
	strPtr := func(s string) *string { return &s }

	// F6: Create open-ended group rule v1 (2026-01-01..NULL -> weeklyPat), publish Jan 5 (Mon),
	// then update effective 2026-02-01..NULL -> Evening fixed_shift.
	// Verify Jan 5 revision stays pinned to v1 (Morning) and Feb 2 resolves v3 (Evening) with zero guard block!
	groupRule, err := ruleRepo.CreateAssignmentRule(ctx, actorID, api.CreateAssignmentRuleRequest{
		Name:       "Employer Group Weekly",
		ScopeTier:  "group",
		ActionType: "pattern",
		PatternID:  &weeklyPat,
		Priority:   50,
		Conditions: api.AssignmentRuleConditions{EmployerID: &employerID},
		StartDate:  strPtr("2026-01-01"),
		Reason:     strPtr("Initial rule v1"),
	})
	if err != nil {
		t.Fatalf("create group rule v1: %v", err)
	}
	t.Cleanup(func() { _ = ruleRepo.DeleteAssignmentRule(ctx, groupRule.ID) })

	janDay := "2026-01-05" // Monday
	janKey := employmentID.String() + ":" + janDay
	janPreview, err := scheduleRepo.CreatePreview(ctx, actorID, api.SchedulePreviewRequest{
		EmploymentIDs: []uuid.UUID{employmentID}, StartDate: janDay, EndDate: janDay, Timezone: "UTC",
		Mode: "rotating", Reason: "publish Jan v1", ExpectedRevisions: map[string]int64{janKey: 0},
	})
	if err != nil {
		t.Fatalf("preview Jan v1: %v", err)
	}
	janPub, err := scheduleRepo.Publish(ctx, actorID, "unified-f6-jan-"+uuid.NewString(), api.SchedulePublishRequest{
		Mode: "rotating", EmploymentIDs: []uuid.UUID{employmentID}, StartDate: janDay, EndDate: janDay, Timezone: "UTC",
		PreviewID: janPreview.PreviewID, PreviewHash: janPreview.PreviewHash, Reason: "publish Jan v1",
		ExpectedRevisions: map[string]int64{janKey: 0},
	})
	if err != nil || len(janPub.RevisionIDs) != 1 {
		t.Fatalf("publish Jan v1: resp=%+v err=%v", janPub, err)
	}

	var pinnedRuleVerID *uuid.UUID
	var sourceSnapshotRaw []byte
	if err := pool.QueryRow(ctx, `SELECT rule_version_id, source_snapshot FROM schedule_day_revisions WHERE id = $1`, janPub.RevisionIDs[0]).Scan(&pinnedRuleVerID, &sourceSnapshotRaw); err != nil {
		t.Fatalf("read Jan revision provenance: %v", err)
	}
	if pinnedRuleVerID == nil || *pinnedRuleVerID != groupRule.VersionID {
		t.Fatalf("F6 provenance: rule_version_id=%v want %s", pinnedRuleVerID, groupRule.VersionID)
	}
	if strings.Contains(string(sourceSnapshotRaw), "Unified Resolver Person") {
		t.Fatalf("PII leaked into source_snapshot: %s", string(sourceSnapshotRaw))
	}
	var snap map[string]any
	if err := json.Unmarshal(sourceSnapshotRaw, &snap); err != nil || snap["rule_version_id"] != groupRule.VersionID.String() || snap["pattern_id"] != weeklyPat.String() {
		t.Fatalf("unexpected source_snapshot: %s", string(sourceSnapshotRaw))
	}

	// Update open-ended rule effective 2026-02-01..NULL -> Evening fixed_shift. Must NOT be blocked by lifecycle guard.
	febStart := strPtr("2026-02-01")
	actionFixed := "fixed_shift"
	updatedRule, err := ruleRepo.UpdateAssignmentRule(ctx, groupRule.ID, actorID, api.UpdateAssignmentRuleRequest{
		ActionType:         &actionFixed,
		TemplateIDs:        []uuid.UUID{eveningTpl},
		TemplateIDsPresent: true,
		StartDate:          &febStart,
		StartDatePresent:   true,
	})
	if err != nil {
		t.Fatalf("F6 update rule after publish failed: %v", err)
	}
	if updatedRule.VersionID == groupRule.VersionID || updatedRule.VersionNumber < 2 {
		t.Fatalf("F6 expected new rule version, got %+v", updatedRule)
	}
	versions, err := ruleRepo.ListAssignmentRuleVersions(ctx, groupRule.ID)
	if err != nil || len(versions) != 3 { // v1 superseded, v2 auto-closed Jan range, v3 active Feb range
		t.Fatalf("F6 expected 3 versions (v1 superseded, v2 Jan prefix, v3 Feb active), got len=%d err=%v", len(versions), err)
	}

	// Confirm Jan 5 revision & segment remain completely unchanged.
	var janSegVerID uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT selected_shift_version_id FROM work_segments WHERE schedule_revision_id = $1`, janPub.RevisionIDs[0]).Scan(&janSegVerID); err != nil || janSegVerID != morningVer {
		t.Fatalf("F6 Jan segment mutated: got %v err=%v want %s", janSegVerID, err, morningVer)
	}

	// Feb 2 resolves Evening shift pinned to updatedRule.VersionID.
	febDay := "2026-02-02"
	febKey := employmentID.String() + ":" + febDay
	febPreview, err := scheduleRepo.CreatePreview(ctx, actorID, api.SchedulePreviewRequest{
		EmploymentIDs: []uuid.UUID{employmentID}, StartDate: febDay, EndDate: febDay, Timezone: "UTC",
		Mode: "rotating", Reason: "preview Feb v3", ExpectedRevisions: map[string]int64{febKey: 0},
	})
	if err != nil || len(febPreview.Data) != 1 {
		t.Fatalf("F6 preview Feb: %+v err=%v", febPreview, err)
	}
	var febPreviewDay map[string]any
	_ = json.Unmarshal(febPreview.Data[0], &febPreviewDay)
	if febPreviewDay["status"] != "work" || febPreviewDay["shift_version_id"] != eveningVer.String() || febPreviewDay["rule_version_id"] != updatedRule.VersionID.String() {
		t.Fatalf("F6 Feb preview mismatch: %+v", febPreviewDay)
	}

	// F4 & F5: On Jan 10 (Sat, omitted -> no_match) and Jan 11 (Sun, explicit_off -> blocks fallback),
	// add lower-priority fallback group rule (prio 10 -> Evening).
	fallbackRule, err := ruleRepo.CreateAssignmentRule(ctx, actorID, api.CreateAssignmentRuleRequest{
		Name:        "Low Priority Fallback",
		ScopeTier:   "group",
		ActionType:  "fixed_shift",
		TemplateIDs: []uuid.UUID{eveningTpl},
		Priority:    10,
		Conditions:  api.AssignmentRuleConditions{EmployerID: &employerID},
		StartDate:   strPtr("2026-01-01"),
		EndDate:     strPtr("2026-01-31"),
	})
	if err != nil {
		t.Fatalf("create fallback rule: %v", err)
	}
	t.Cleanup(func() { _ = ruleRepo.DeleteAssignmentRule(ctx, fallbackRule.ID) })

	satSunPreview, err := scheduleRepo.CreatePreview(ctx, actorID, api.SchedulePreviewRequest{
		EmploymentIDs: []uuid.UUID{employmentID}, StartDate: "2026-01-10", EndDate: "2026-01-11", Timezone: "UTC",
		Mode: "rotating", Reason: "check F4/F5", ExpectedRevisions: map[string]int64{
			employmentID.String() + ":2026-01-10": 0,
			employmentID.String() + ":2026-01-11": 0,
		},
	})
	if err != nil || len(satSunPreview.Data) != 2 {
		t.Fatalf("F4/F5 preview err=%v data=%d", err, len(satSunPreview.Data))
	}
	var satDay, sunDay map[string]any
	_ = json.Unmarshal(satSunPreview.Data[0], &satDay)
	_ = json.Unmarshal(satSunPreview.Data[1], &sunDay)
	if satDay["status"] != "work" || satDay["shift_version_id"] != eveningVer.String() {
		t.Fatalf("F4 failed: Saturday no_match should fall through to Evening, got %+v", satDay)
	}
	if sunDay["status"] != "explicit_off" {
		t.Fatalf("F5 failed: Sunday explicit_off should block fallback, got %+v", sunDay)
	}

	// F1 + F7: Personal multi-shift fixed_shift rule (prio 1, [Morning, Evening]) beats group rule (prio 50),
	// publishes single schedule_day_revision with 2 work_segments and distinct shift_group_keys.
	personalMulti, err := ruleRepo.CreateAssignmentRule(ctx, actorID, api.CreateAssignmentRuleRequest{
		Name:         "Personal Split Day",
		ScopeTier:    "personal",
		EmploymentID: &employmentID,
		ActionType:   "fixed_shift",
		TemplateIDs:  []uuid.UUID{morningTpl, eveningTpl},
		Priority:     1,
		StartDate:    strPtr("2026-02-10"),
		EndDate:      strPtr("2026-02-10"),
	})
	if err != nil {
		t.Fatalf("create personal multi-shift rule: %v", err)
	}
	t.Cleanup(func() { _ = ruleRepo.DeleteAssignmentRule(ctx, personalMulti.ID) })

	f7Day := "2026-02-10"
	f7Key := employmentID.String() + ":" + f7Day
	f7Preview, err := scheduleRepo.CreatePreview(ctx, actorID, api.SchedulePreviewRequest{
		EmploymentIDs: []uuid.UUID{employmentID}, StartDate: f7Day, EndDate: f7Day, Timezone: "UTC",
		Mode: "rotating", Reason: "publish F7 multi-shift", ExpectedRevisions: map[string]int64{f7Key: 0},
	})
	if err != nil {
		t.Fatalf("F7 preview err: %v", err)
	}
	f7Pub, err := scheduleRepo.Publish(ctx, actorID, "unified-f7-"+uuid.NewString(), api.SchedulePublishRequest{
		Mode: "rotating", EmploymentIDs: []uuid.UUID{employmentID}, StartDate: f7Day, EndDate: f7Day, Timezone: "UTC",
		PreviewID: f7Preview.PreviewID, PreviewHash: f7Preview.PreviewHash, Reason: "publish F7 multi-shift",
		ExpectedRevisions: map[string]int64{f7Key: 0},
	})
	if err != nil || len(f7Pub.RevisionIDs) != 1 {
		t.Fatalf("F7 publish err=%v resp=%+v", err, f7Pub)
	}
	var segCount, distinctGroupKeys int
	if err := pool.QueryRow(ctx, `SELECT count(*), count(DISTINCT shift_group_key) FROM work_segments WHERE schedule_revision_id = $1`, f7Pub.RevisionIDs[0]).Scan(&segCount, &distinctGroupKeys); err != nil {
		t.Fatalf("F7 count segments: %v", err)
	}
	if segCount != 2 || distinctGroupKeys != 2 {
		t.Fatalf("F7 expected 2 segments with 2 distinct shift_group_keys, got segs=%d keys=%d", segCount, distinctGroupKeys)
	}

	// F8a: Overlapping same-day multi-shift returns conflict in preview.
	personalOverlap, err := ruleRepo.CreateAssignmentRule(ctx, actorID, api.CreateAssignmentRuleRequest{
		Name:         "Personal Overlap Day",
		ScopeTier:    "personal",
		EmploymentID: &employmentID,
		ActionType:   "fixed_shift",
		TemplateIDs:  []uuid.UUID{morningTpl, overlapTpl},
		Priority:     5,
		StartDate:    strPtr("2026-02-11"),
		EndDate:      strPtr("2026-02-11"),
	})
	if err != nil {
		t.Fatalf("create personal overlap rule: %v", err)
	}
	t.Cleanup(func() { _ = ruleRepo.DeleteAssignmentRule(ctx, personalOverlap.ID) })

	f8aPreview, err := scheduleRepo.CreatePreview(ctx, actorID, api.SchedulePreviewRequest{
		EmploymentIDs: []uuid.UUID{employmentID}, StartDate: "2026-02-11", EndDate: "2026-02-11", Timezone: "UTC",
		Mode: "rotating", Reason: "check F8a", ExpectedRevisions: map[string]int64{employmentID.String() + ":2026-02-11": 0},
	})
	if err != nil || len(f8aPreview.Data) != 1 {
		t.Fatalf("F8a preview err=%v", err)
	}
	var f8aDay map[string]any
	_ = json.Unmarshal(f8aPreview.Data[0], &f8aDay)
	if f8aDay["status"] != "conflict" {
		t.Fatalf("F8a expected status=conflict got %+v", f8aDay)
	}

	// F8b: Overnight shift published on 2026-02-14 (22:00-07:00+1) conflicts with 2026-02-15 Morning (06:00-10:00) in preview.
	nightRule, err := ruleRepo.CreateAssignmentRule(ctx, actorID, api.CreateAssignmentRuleRequest{
		Name:         "Night Shift",
		ScopeTier:    "personal",
		EmploymentID: &employmentID,
		ActionType:   "fixed_shift",
		TemplateIDs:  []uuid.UUID{nightTpl},
		Priority:     5,
		StartDate:    strPtr("2026-02-14"),
		EndDate:      strPtr("2026-02-14"),
	})
	if err != nil {
		t.Fatalf("create night rule: %v", err)
	}
	t.Cleanup(func() { _ = ruleRepo.DeleteAssignmentRule(ctx, nightRule.ID) })

	nextMorningRule, err := ruleRepo.CreateAssignmentRule(ctx, actorID, api.CreateAssignmentRuleRequest{
		Name:         "Next Morning",
		ScopeTier:    "personal",
		EmploymentID: &employmentID,
		ActionType:   "fixed_shift",
		TemplateIDs:  []uuid.UUID{morningTpl},
		Priority:     5,
		StartDate:    strPtr("2026-02-15"),
		EndDate:      strPtr("2026-02-15"),
	})
	if err != nil {
		t.Fatalf("create next morning rule: %v", err)
	}
	t.Cleanup(func() { _ = ruleRepo.DeleteAssignmentRule(ctx, nextMorningRule.ID) })

	nightPrev, err := scheduleRepo.CreatePreview(ctx, actorID, api.SchedulePreviewRequest{
		EmploymentIDs: []uuid.UUID{employmentID}, StartDate: "2026-02-14", EndDate: "2026-02-14", Timezone: "UTC",
		Mode: "rotating", Reason: "publish night", ExpectedRevisions: map[string]int64{employmentID.String() + ":2026-02-14": 0},
	})
	if err != nil {
		t.Fatalf("preview night: %v", err)
	}
	if _, err := scheduleRepo.Publish(ctx, actorID, "unified-f8b-night-"+uuid.NewString(), api.SchedulePublishRequest{
		Mode: "rotating", EmploymentIDs: []uuid.UUID{employmentID}, StartDate: "2026-02-14", EndDate: "2026-02-14", Timezone: "UTC",
		PreviewID: nightPrev.PreviewID, PreviewHash: nightPrev.PreviewHash, Reason: "publish night",
		ExpectedRevisions: map[string]int64{employmentID.String() + ":2026-02-14": 0},
	}); err != nil {
		t.Fatalf("publish night: %v", err)
	}
	f8bPreview, err := scheduleRepo.CreatePreview(ctx, actorID, api.SchedulePreviewRequest{
		EmploymentIDs: []uuid.UUID{employmentID}, StartDate: "2026-02-15", EndDate: "2026-02-15", Timezone: "UTC",
		Mode: "rotating", Reason: "check F8b overnight conflict", ExpectedRevisions: map[string]int64{employmentID.String() + ":2026-02-15": 0},
	})
	if err != nil || len(f8bPreview.Data) != 1 {
		t.Fatalf("F8b preview err=%v", err)
	}
	var f8bDay map[string]any
	_ = json.Unmarshal(f8bPreview.Data[0], &f8bDay)
	if f8bDay["status"] != "conflict" {
		t.Fatalf("F8b expected overnight cross-day conflict in preview, got %+v", f8bDay)
	}

	// F9: Group rule with 4-day rotation pattern (anchor 2026-03-01): Mar 3 (day 2) -> Evening.
	rotRule, err := ruleRepo.CreateAssignmentRule(ctx, actorID, api.CreateAssignmentRuleRequest{
		Name:       "Rotation Group",
		ScopeTier:  "group",
		ActionType: "pattern",
		PatternID:  &rotPat,
		AnchorDate: strPtr("2026-03-01"),
		Priority:   80,
		Conditions: api.AssignmentRuleConditions{EmployerID: &employerID},
		StartDate:  strPtr("2026-03-01"),
		EndDate:    strPtr("2026-03-31"),
	})
	if err != nil {
		t.Fatalf("create rotation rule: %v", err)
	}
	t.Cleanup(func() { _ = ruleRepo.DeleteAssignmentRule(ctx, rotRule.ID) })

	f9Preview, err := scheduleRepo.CreatePreview(ctx, actorID, api.SchedulePreviewRequest{
		EmploymentIDs: []uuid.UUID{employmentID}, StartDate: "2026-03-03", EndDate: "2026-03-03", Timezone: "UTC",
		Mode: "rotating", Reason: "check F9 rotation", ExpectedRevisions: map[string]int64{employmentID.String() + ":2026-03-03": 0},
	})
	if err != nil || len(f9Preview.Data) != 1 {
		t.Fatalf("F9 preview err=%v", err)
	}
	var f9Day map[string]any
	_ = json.Unmarshal(f9Preview.Data[0], &f9Day)
	if f9Day["status"] != "work" || f9Day["shift_version_id"] != eveningVer.String() {
		t.Fatalf("F9 expected cycle day 2 Evening, got %+v", f9Day)
	}

	// Splitting an implicit-anchor rotation must preserve its original cycle phase.
	implicitRotation, err := ruleRepo.CreateAssignmentRule(ctx, actorID, api.CreateAssignmentRuleRequest{
		Name: "Implicit Rotation", ScopeTier: "personal", EmploymentID: &employmentID,
		ActionType: "pattern", PatternID: &rotPat, StartDate: strPtr("2026-04-01"),
	})
	if err != nil {
		t.Fatalf("create implicit rotation: %v", err)
	}
	apr2 := strPtr("2026-04-02")
	offAction := "explicit_off"
	if _, err := ruleRepo.UpdateAssignmentRule(ctx, implicitRotation.ID, actorID, api.UpdateAssignmentRuleRequest{
		StartDate: &apr2, StartDatePresent: true, EndDate: &apr2, EndDatePresent: true, ActionType: &offAction,
	}); err != nil {
		t.Fatalf("split implicit rotation: %v", err)
	}
	var suffixAnchor string
	if err := pool.QueryRow(ctx, `SELECT anchor_date::text FROM schedule_assignment_rule_versions WHERE rule_id = $1 AND status = 'active' AND effective_from = DATE '2026-04-03'`, implicitRotation.ID).Scan(&suffixAnchor); err != nil || suffixAnchor != "2026-04-01" {
		t.Fatalf("rotation suffix anchor=%q err=%v", suffixAnchor, err)
	}

	// Updating a past interval must inherit the version active on that date, not a later version.
	jan15 := strPtr("2026-01-15")
	priority := 51
	if _, err := ruleRepo.UpdateAssignmentRule(ctx, groupRule.ID, actorID, api.UpdateAssignmentRuleRequest{
		StartDate: &jan15, StartDatePresent: true, Priority: &priority,
	}); err != nil {
		t.Fatalf("update historical interval: %v", err)
	}
	var janPattern *uuid.UUID
	var janAction, febAction string
	if err := pool.QueryRow(ctx, `SELECT action_type, pattern_id FROM schedule_assignment_rule_versions WHERE rule_id = $1 AND status = 'active' AND effective_from <= DATE '2026-01-15' AND (effective_to IS NULL OR effective_to >= DATE '2026-01-15')`, groupRule.ID).Scan(&janAction, &janPattern); err != nil || janAction != "pattern" || janPattern == nil || *janPattern != weeklyPat {
		t.Fatalf("historical version changed action: action=%s pattern=%v err=%v", janAction, janPattern, err)
	}
	if err := pool.QueryRow(ctx, `SELECT action_type FROM schedule_assignment_rule_versions WHERE rule_id = $1 AND status = 'active' AND effective_from <= DATE '2026-02-02' AND (effective_to IS NULL OR effective_to >= DATE '2026-02-02')`, groupRule.ID).Scan(&febAction); err != nil || febAction != "fixed_shift" {
		t.Fatalf("future version changed: action=%s err=%v", febAction, err)
	}

	// Archiving groupRule referenced by published Jan revision succeeds and preserves revision.
	if err := ruleRepo.DeleteAssignmentRule(ctx, groupRule.ID); err != nil {
		t.Fatalf("archive published-referenced rule failed: %v", err)
	}
	var stillPinned *uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT rule_version_id FROM schedule_day_revisions WHERE id = $1`, janPub.RevisionIDs[0]).Scan(&stillPinned); err != nil || stillPinned == nil || *stillPinned != groupRule.VersionID {
		t.Fatalf("archive broke published revision pin: got %v err=%v", stillPinned, err)
	}
}
