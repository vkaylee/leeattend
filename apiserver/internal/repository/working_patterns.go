package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
	"github.com/vkaylee/leeattend/apiserver/internal/service"
)

type WorkingPatternRepository struct {
	DB      DBTX
	BeginTx func(context.Context) (TxBeginner, error)
}

func (r WorkingPatternRepository) begin(ctx context.Context) (TxBeginner, error) {
	if r.BeginTx != nil {
		return r.BeginTx(ctx)
	}
	db, err := requireDB(r.DB, "working pattern repository")
	if err != nil {
		return nil, err
	}
	beginner, ok := db.(TxBeginner)
	if !ok {
		return nil, errors.New("working pattern repository: database does not support transactions")
	}
	return beginner, nil
}

func (r WorkingPatternRepository) CreatePattern(ctx context.Context, req api.CreateWorkingPatternRequest) (api.WorkingPattern, error) {
	tx, err := r.begin(ctx)
	if err != nil {
		return api.WorkingPattern{}, err
	}
	patternID := uuid.New()
	now := time.Now().UTC()
	patternType := req.PatternType
	if patternType == "" {
		patternType = "weekly"
	}
	var pattern api.WorkingPattern
	err = service.WithTx(ctx, tx, func(ctx context.Context, db pgx.Tx) error {
		_, err := db.Exec(ctx, `INSERT INTO working_patterns (id, name, description, is_active, pattern_type, cycle_length_days, created_at, updated_at) VALUES ($1, $2, $3, true, $4, $5, $6, $6)`, patternID, req.Name, req.Description, patternType, req.CycleLengthDays, now)
		if err != nil {
			return err
		}
		daySortOrder := make(map[int]int)
		for _, d := range req.Details {
			sortOrder := daySortOrder[d.ScheduleDay]
			daySortOrder[d.ScheduleDay] = sortOrder + 1
			_, err := db.Exec(ctx, `INSERT INTO working_pattern_details (id, pattern_id, schedule_day, template_id, sort_order) VALUES ($1, $2, $3, $4, $5)`, uuid.New(), patternID, d.ScheduleDay, d.ShiftID, sortOrder)
			if err != nil {
				return err
			}
		}
		pattern = api.WorkingPattern{
			ID:              patternID,
			Name:            req.Name,
			Description:     req.Description,
			IsActive:        true,
			PatternType:     patternType,
			CycleLengthDays: req.CycleLengthDays,
			CreatedAt:       now.Format(time.RFC3339),
			UpdatedAt:       now.Format(time.RFC3339),
		}
		return nil
	})
	if err != nil {
		return api.WorkingPattern{}, err
	}
	return pattern, nil
}

func (r WorkingPatternRepository) ListPatterns(ctx context.Context) ([]api.WorkingPattern, error) {
	db, err := requireDB(r.DB, "working pattern repository")
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT id, name, description, is_active, pattern_type, cycle_length_days, created_at, updated_at FROM working_patterns WHERE is_active = true AND deleted_at IS NULL ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	patterns := make([]api.WorkingPattern, 0)
	for rows.Next() {
		var p api.WorkingPattern
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.IsActive, &p.PatternType, &p.CycleLengthDays, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		p.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		p.UpdatedAt = updatedAt.UTC().Format(time.RFC3339)
		patterns = append(patterns, p)
	}
	return patterns, rows.Err()
}

func (r WorkingPatternRepository) GetPatternDetails(ctx context.Context, patternID uuid.UUID) ([]api.WorkingPatternDetail, error) {
	db, err := requireDB(r.DB, "working pattern repository")
	if err != nil {
		return nil, err
	}
	var exists bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM working_patterns WHERE id = $1 AND deleted_at IS NULL)`, patternID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, api.ErrPatternNotFound
	}
	rows, err := db.Query(ctx, `SELECT id, pattern_id, schedule_day, template_id FROM working_pattern_details WHERE pattern_id = $1 ORDER BY schedule_day ASC, sort_order ASC, id ASC`, patternID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	details := make([]api.WorkingPatternDetail, 0)
	for rows.Next() {
		var d api.WorkingPatternDetail
		if err := rows.Scan(&d.ID, &d.PatternID, &d.ScheduleDay, &d.ShiftID); err != nil {
			return nil, err
		}
		details = append(details, d)
	}
	return details, rows.Err()
}

func (r WorkingPatternRepository) UpdatePattern(ctx context.Context, patternID uuid.UUID, req api.CreateWorkingPatternRequest) (api.WorkingPattern, error) {
	tx, err := r.begin(ctx)
	if err != nil {
		return api.WorkingPattern{}, err
	}
	now := time.Now().UTC()
	patternType := req.PatternType
	if patternType == "" {
		patternType = "weekly"
	}
	var pattern api.WorkingPattern
	err = service.WithTx(ctx, tx, func(ctx context.Context, db pgx.Tx) error {
		if err := guardLifecyclePatternMutation(ctx, db, patternID); err != nil {
			return err
		}
		tag, err := db.Exec(ctx, `UPDATE working_patterns SET name = $1, description = $2, pattern_type = $3, cycle_length_days = $4, updated_at = $5 WHERE id = $6 AND deleted_at IS NULL`, req.Name, req.Description, patternType, req.CycleLengthDays, now, patternID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return api.ErrPatternNotFound
		}
		if _, err := db.Exec(ctx, `DELETE FROM working_pattern_details WHERE pattern_id = $1`, patternID); err != nil {
			return err
		}
		daySortOrder := make(map[int]int)
		for _, d := range req.Details {
			sortOrder := daySortOrder[d.ScheduleDay]
			daySortOrder[d.ScheduleDay] = sortOrder + 1
			if _, err := db.Exec(ctx, `INSERT INTO working_pattern_details (id, pattern_id, schedule_day, template_id, sort_order) VALUES ($1, $2, $3, $4, $5)`, uuid.New(), patternID, d.ScheduleDay, d.ShiftID, sortOrder); err != nil {
				return err
			}
		}
		pattern = api.WorkingPattern{
			ID:              patternID,
			Name:            req.Name,
			Description:     req.Description,
			IsActive:        true,
			PatternType:     patternType,
			CycleLengthDays: req.CycleLengthDays,
			UpdatedAt:       now.Format(time.RFC3339),
		}
		return nil
	})
	err = finishLifecycleMutation(ctx, tx, err)
	if err != nil {
		return api.WorkingPattern{}, err
	}
	return pattern, nil
}

func (r WorkingPatternRepository) DeletePattern(ctx context.Context, patternID uuid.UUID) error {
	db, err := requireDB(r.DB, "working pattern repository")
	if err != nil {
		return err
	}
	if err := guardLifecyclePatternMutation(ctx, db, patternID); err != nil {
		return finishLifecycleMutationDB(ctx, db, err)
	}
	tag, err := db.Exec(ctx, `UPDATE working_patterns SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`, patternID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return api.ErrPatternNotFound
	}
	return nil
}

func (r WorkingPatternRepository) AssignPattern(ctx context.Context, employmentID uuid.UUID, req api.AssignPatternRequest) (api.EmployeeWorkingPattern, error) {
	tx, err := r.begin(ctx)
	if err != nil {
		return api.EmployeeWorkingPattern{}, err
	}
	now := time.Now().UTC()
	var assignment api.EmployeeWorkingPattern
	err = service.WithTx(ctx, tx, func(ctx context.Context, db pgx.Tx) error {
		var exists bool
		if err := lockScheduleRevisionTargets(ctx, db, []scheduleRevisionLockKey{{employmentID: employmentID, businessDate: req.StartDate}}); err != nil {
			return err
		}
		if err := guardLifecycleDateRange(ctx, db, []uuid.UUID{employmentID}, req.StartDate, patternEndDate(req.StartDate, req.EndDate)); err != nil {
			return err
		}
		if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM employment_segments WHERE id = $1 AND deleted_at IS NULL)`, employmentID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return api.ErrEmploymentNotFound
		}
		if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM working_patterns WHERE id = $1 AND deleted_at IS NULL)`, req.PatternID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return api.ErrPatternNotFound
		}
		if err := patternComplianceValidator(ctx, db, employmentID, req); err != nil {
			return err
		}
		id, err := insertPersonalPatternRule(ctx, db, employmentID, req.PatternID, req.StartDate, req.EndDate, req.AnchorDate)
		if err != nil {
			return err
		}
		assignment = api.EmployeeWorkingPattern{
			ID:           id,
			EmploymentID: employmentID,
			PatternID:    req.PatternID,
			StartDate:    req.StartDate,
			EndDate:      req.EndDate,
			AnchorDate:   req.AnchorDate,
			CreatedAt:    now.Format(time.RFC3339),
			UpdatedAt:    now.Format(time.RFC3339),
		}
		return nil
	})
	err = finishLifecycleMutation(ctx, tx, err)
	if err != nil {
		return api.EmployeeWorkingPattern{}, err
	}
	return assignment, nil
}

func (r WorkingPatternRepository) BulkAssignPattern(ctx context.Context, req api.BulkAssignPatternRequest) (api.BulkAssignPatternResponse, error) {
	tx, err := r.begin(ctx)
	if err != nil {
		return api.BulkAssignPatternResponse{}, err
	}
	var response api.BulkAssignPatternResponse
	err = service.WithTx(ctx, tx, func(ctx context.Context, db pgx.Tx) error {
		keys := make([]scheduleRevisionLockKey, 0, len(req.EmploymentIDs))
		for _, employmentID := range req.EmploymentIDs {
			keys = append(keys, scheduleRevisionLockKey{employmentID: employmentID, businessDate: req.StartDate})
		}
		if err := lockScheduleRevisionTargets(ctx, db, keys); err != nil {
			return err
		}
		if err := guardLifecycleDateRange(ctx, db, req.EmploymentIDs, req.StartDate, patternEndDate(req.StartDate, req.EndDate)); err != nil {
			return err
		}
		var validCount int64
		if err := db.QueryRow(ctx, `SELECT count(*) FROM employment_segments WHERE id = ANY($1) AND deleted_at IS NULL`, req.EmploymentIDs).Scan(&validCount); err != nil {
			return err
		}
		if validCount != int64(len(req.EmploymentIDs)) {
			return api.ErrEmploymentNotFound
		}
		var exists bool
		if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM working_patterns WHERE id = $1 AND deleted_at IS NULL)`, req.PatternID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return api.ErrPatternNotFound
		}
		rows, err := db.Query(ctx, `SELECT DISTINCT v.employment_id FROM schedule_assignment_rule_versions v JOIN schedule_assignment_rules r ON r.id = v.rule_id WHERE v.effective_from = $1::date AND v.employment_id = ANY($2) AND v.action_type = 'pattern' AND v.status = 'active' AND r.is_active AND r.archived_at IS NULL`, req.StartDate, req.EmploymentIDs)
		if err != nil {
			return err
		}
		defer rows.Close()
		conflicts := make([]uuid.UUID, 0)
		for rows.Next() {
			var empID uuid.UUID
			if err := rows.Scan(&empID); err != nil {
				return err
			}
			conflicts = append(conflicts, empID)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(conflicts) > 0 {
			response = api.BulkAssignPatternResponse{
				SuccessCount:    0,
				FailedEmployees: conflicts,
			}
			return nil
		}
		for _, empID := range req.EmploymentIDs {
			assignReq := api.AssignPatternRequest{PatternID: req.PatternID, StartDate: req.StartDate, EndDate: req.EndDate, AnchorDate: req.AnchorDate, AllowWarnings: req.AllowWarnings, OverrideReason: req.OverrideReason}
			if err := patternComplianceValidator(ctx, db, empID, assignReq); err != nil {
				return err
			}
			_, err := insertPersonalPatternRule(ctx, db, empID, req.PatternID, req.StartDate, req.EndDate, req.AnchorDate)
			if err != nil {
				return err
			}
		}
		response = api.BulkAssignPatternResponse{
			SuccessCount:    len(req.EmploymentIDs),
			FailedEmployees: []uuid.UUID{},
		}
		return nil
	})
	err = finishLifecycleMutation(ctx, tx, err)
	if err != nil {
		return api.BulkAssignPatternResponse{}, err
	}
	return response, nil
}

func insertPersonalPatternRule(ctx context.Context, db DBTX, employmentID, patternID uuid.UUID, startDate string, endDate, anchorDate *string) (uuid.UUID, error) {
	ruleID, versionID := uuid.New(), uuid.New()
	if _, err := db.Exec(ctx, `INSERT INTO schedule_assignment_rules (id, name, scope_tier) VALUES ($1, 'Individual Pattern', 'personal')`, ruleID); err != nil {
		return uuid.Nil, err
	}
	_, err := db.Exec(ctx, `INSERT INTO schedule_assignment_rule_versions (id, rule_id, version_number, effective_from, effective_to, priority, selector_type, employment_id, action_type, pattern_id, anchor_date) VALUES ($1, $2, 1, $3::date, $4::date, 80, 'employment', $5, 'pattern', $6, $7::date)`, versionID, ruleID, startDate, endDate, employmentID, patternID, anchorDate)
	return versionID, err
}

func patternEndDate(_ string, endDate *string) string {
	if endDate == nil || *endDate == "" {
		return ""
	}
	return *endDate
}

func (r WorkingPatternRepository) EmploymentPatternHistory(ctx context.Context, employmentID uuid.UUID) ([]api.EmployeeWorkingPattern, error) {
	db, err := requireDB(r.DB, "working pattern repository")
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT v.id, v.employment_id, v.pattern_id, v.effective_from::text, v.effective_to::text, v.anchor_date::text, v.created_at, v.created_at FROM schedule_assignment_rule_versions v WHERE v.employment_id = $1 AND v.action_type = 'pattern' ORDER BY v.effective_from DESC, v.created_at DESC, v.id DESC`, employmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	history := make([]api.EmployeeWorkingPattern, 0)
	for rows.Next() {
		var h api.EmployeeWorkingPattern
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&h.ID, &h.EmploymentID, &h.PatternID, &h.StartDate, &h.EndDate, &h.AnchorDate, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		h.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		h.UpdatedAt = updatedAt.UTC().Format(time.RFC3339)
		history = append(history, h)
	}
	return history, rows.Err()
}
