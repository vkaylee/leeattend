package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
	"github.com/vkaylee/leeattend/apiserver/internal/service"
)

type EmployeeAssignmentRepository struct {
	DB DBTX
}

func scanEmployeeAssignment(row interface{ Scan(...any) error }) (api.EmployeeAssignment, error) {
	var item api.EmployeeAssignment
	var created, updated time.Time
	var status string
	if err := row.Scan(&item.ID, &item.HomeLocationID, &item.HostLocationID, &item.StartDate, &item.EndDate, &item.Reason, &status, &created, &updated, &item.EmploymentID); err != nil {
		return api.EmployeeAssignment{}, err
	}
	item.Status = api.AssignmentStatus(status)
	item.CreatedAt = created.UTC().Format(time.RFC3339)
	item.UpdatedAt = updated.UTC().Format(time.RFC3339)
	return item, nil
}

const employeeAssignmentColumns = `ea.id, ea.home_location_id, ea.host_location_id,
	ea.start_date::text, ea.end_date::text, ea.reason, ea.status::text,
	ea.created_at, ea.updated_at, ea.employment_id`

func (r EmployeeAssignmentRepository) ListAssignments(ctx context.Context) ([]api.EmployeeAssignmentWithEmployee, error) {
	db, err := requireDB(r.DB, "employee assignment repository")
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT `+employeeAssignmentColumns+`,
		e.id, e.full_name, COALESCE(t.employee_number, ''),
		COALESCE(hl.name, ''), COALESCE(hostl.name, '')
		FROM employment_location_assignments ea
		JOIN employment_segments em ON em.id = ea.employment_id
		JOIN employees e ON e.id = em.employee_id
		LEFT JOIN employment_relationships er ON er.id = em.relationship_id AND er.employee_id = em.employee_id
		LEFT JOIN employee_tenures t ON t.id = er.tenure_id AND t.employee_id = e.id AND t.deleted_at IS NULL AND t.start_date <= ea.start_date AND (t.end_date IS NULL OR t.end_date >= ea.start_date)
		LEFT JOIN work_locations hl ON hl.id = ea.home_location_id
		LEFT JOIN work_locations hostl ON hostl.id = ea.host_location_id
		WHERE em.deleted_at IS NULL AND e.deleted_at IS NULL
		ORDER BY ea.start_date DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]api.EmployeeAssignmentWithEmployee, 0)
	for rows.Next() {
		var item api.EmployeeAssignmentWithEmployee
		var created, updated time.Time
		var status string
		if err := rows.Scan(
			&item.ID, &item.HomeLocationID, &item.HostLocationID,
			&item.StartDate, &item.EndDate, &item.Reason, &status,
			&created, &updated, &item.EmploymentID,
			&item.EmployeeID, &item.EmployeeName, &item.EmployeeCode,
			&item.HomeLocationName, &item.HostLocationName,
		); err != nil {
			return nil, err
		}
		item.Status = api.AssignmentStatus(status)
		item.CreatedAt = created.UTC().Format(time.RFC3339)
		item.UpdatedAt = updated.UTC().Format(time.RFC3339)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r EmployeeAssignmentRepository) ListEmployeeAssignments(ctx context.Context, employeeID uuid.UUID) ([]api.EmployeeAssignment, error) {
	db, err := requireDB(r.DB, "employee assignment repository")
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT `+employeeAssignmentColumns+` FROM employment_location_assignments ea
		JOIN employment_segments em ON em.id = ea.employment_id
		WHERE em.employee_id = $1
		ORDER BY em.start_date DESC, ea.start_date DESC`, employeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]api.EmployeeAssignment, 0)
	for rows.Next() {
		item, err := scanEmployeeAssignment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r EmployeeAssignmentRepository) GetEmployeeAssignment(ctx context.Context, employeeID, assignmentID uuid.UUID) (api.EmployeeAssignment, error) {
	db, err := requireDB(r.DB, "employee assignment repository")
	if err != nil {
		return api.EmployeeAssignment{}, err
	}
	item, err := scanEmployeeAssignment(db.QueryRow(ctx, `SELECT `+employeeAssignmentColumns+` FROM employment_location_assignments ea
		JOIN employment_segments em ON em.id = ea.employment_id
		WHERE ea.id = $1 AND em.employee_id = $2`, assignmentID, employeeID))
	if errors.Is(err, pgx.ErrNoRows) {
		return api.EmployeeAssignment{}, api.ErrEmployeeAssignmentNotFound
	}
	return item, err
}

func (r EmployeeAssignmentRepository) GetActiveEmployment(ctx context.Context, employeeID uuid.UUID, onDate string) (api.ActiveEmployment, error) {
	db, err := requireDB(r.DB, "employee assignment repository")
	if err != nil {
		return api.ActiveEmployment{}, err
	}
	var item api.ActiveEmployment
	err = db.QueryRow(ctx, `SELECT id, primary_location_id FROM employment_segments
		WHERE employee_id = $1 AND status = 'active' AND deleted_at IS NULL
		AND start_date <= $2::date AND (end_date IS NULL OR end_date >= $2::date)
		ORDER BY start_date DESC, id LIMIT 1`, employeeID, onDate).Scan(&item.ID, &item.PrimaryLocationID)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ActiveEmployment{}, api.ErrNoActiveEmployment
	}
	return item, err
}

func (r EmployeeAssignmentRepository) CreateEmployeeAssignment(ctx context.Context, employmentID, homeLocationID uuid.UUID, req api.CreateEmployeeAssignmentRequest) (api.EmployeeAssignment, error) {
	db, err := requireDB(r.DB, "employee assignment repository")
	if err != nil {
		return api.EmployeeAssignment{}, err
	}
	if err := guardLifecycleDateRange(ctx, db, []uuid.UUID{employmentID}, req.StartDate, patternEndDate(req.StartDate, req.EndDate)); err != nil {
		return api.EmployeeAssignment{}, finishLifecycleMutationDB(ctx, db, err)
	}
	id := uuid.New()
	item, err := scanEmployeeAssignment(db.QueryRow(ctx, `INSERT INTO employment_location_assignments
		(id, home_location_id, host_location_id, start_date, end_date, reason, status, created_at, updated_at, employment_id)
		VALUES ($1, $2, $3, $4::date, $5::date, $6, 'active', NOW(), NOW(), $7)
		RETURNING id, home_location_id, host_location_id, start_date::text, end_date::text, reason, status::text, created_at, updated_at, employment_id`, id, homeLocationID, req.HostLocationID, req.StartDate, nullableDate(req.EndDate), req.Reason, employmentID))
	if err != nil {
		return api.EmployeeAssignment{}, mapConstraintError(err)
	}
	return item, nil
}

func (r EmployeeAssignmentRepository) UpdateEmployeeAssignment(ctx context.Context, employeeID, assignmentID uuid.UUID, req api.UpdateEmployeeAssignmentRequest) (api.EmployeeAssignment, error) {
	db, err := requireDB(r.DB, "employee assignment repository")
	if err != nil {
		return api.EmployeeAssignment{}, err
	}
	var assignmentEmploymentID uuid.UUID
	var startDate, endDate string
	if err := db.QueryRow(ctx, `SELECT employment_id, start_date::text, COALESCE(end_date::text, '') FROM employment_location_assignments WHERE id = $1`, assignmentID).Scan(&assignmentEmploymentID, &startDate, &endDate); err != nil {
		return api.EmployeeAssignment{}, err
	}
	if err := guardLifecycleDateRange(ctx, db, []uuid.UUID{assignmentEmploymentID}, startDate, endDate); err != nil {
		return api.EmployeeAssignment{}, finishLifecycleMutationDB(ctx, db, err)
	}
	sets := []string{"ea.updated_at = NOW()"}
	args := make([]any, 0, 5)
	add := func(col string, value any) {
		args = append(args, value)
		sets = append(sets, fmt.Sprintf("ea.%s = $%d", col, len(args)))
	}
	if req.EndDatePresent {
		if req.EndDate == nil || *req.EndDate == nil {
			sets = append(sets, "ea.end_date = NULL")
		} else {
			add("end_date", **req.EndDate)
		}
	}
	if req.Status != nil {
		add("status", string(*req.Status))
	}
	if req.ReasonPresent {
		if req.Reason == nil || *req.Reason == nil {
			sets = append(sets, "ea.reason = NULL")
		} else {
			add("reason", **req.Reason)
		}
	}
	args = append(args, assignmentID, employeeID)
	query := fmt.Sprintf(`UPDATE employment_location_assignments ea SET %s
		FROM employment_segments em
		WHERE ea.employment_id = em.id AND ea.id = $%d
		AND em.employee_id = $%d
		RETURNING ea.id, ea.home_location_id, ea.host_location_id, ea.start_date::text, ea.end_date::text, ea.reason, ea.status::text, ea.created_at, ea.updated_at, ea.employment_id`, strings.Join(sets, ", "), len(args)-1, len(args))
	item, err := scanEmployeeAssignment(db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return api.EmployeeAssignment{}, api.ErrEmployeeAssignmentNotFound
	}
	return item, err
}

func (r EmployeeAssignmentRepository) DeleteEmployeeAssignment(ctx context.Context, employeeID, assignmentID uuid.UUID) error {
	db, err := requireDB(r.DB, "employee assignment repository")
	if err != nil {
		return err
	}
	var assignmentEmploymentID uuid.UUID
	var startDate, endDate string
	if err := db.QueryRow(ctx, `SELECT employment_id, start_date::text, COALESCE(end_date::text, '') FROM employment_location_assignments WHERE id = $1`, assignmentID).Scan(&assignmentEmploymentID, &startDate, &endDate); err != nil {
		return err
	}
	if err := guardLifecycleDateRange(ctx, db, []uuid.UUID{assignmentEmploymentID}, startDate, endDate); err != nil {
		return finishLifecycleMutationDB(ctx, db, err)
	}
	result, err := db.Exec(ctx, `DELETE FROM employment_location_assignments ea USING employment_segments em
		WHERE ea.employment_id = em.id AND ea.id = $1
		AND em.employee_id = $2`, assignmentID, employeeID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return api.ErrEmployeeAssignmentNotFound
	}
	return nil
}

type AssignmentRuleRepository struct {
	DB      DBTX
	BeginTx func(context.Context) (TxBeginner, error)
}

func (r AssignmentRuleRepository) begin(ctx context.Context) (TxBeginner, error) {
	if r.BeginTx != nil {
		return r.BeginTx(ctx)
	}
	db, err := requireDB(r.DB, "assignment rule repository")
	if err != nil {
		return nil, err
	}
	beginner, ok := db.(TxBeginner)
	if !ok {
		return nil, errors.New("assignment rule repository: database does not support transactions")
	}
	return beginner, nil
}

const defaultRuleEffectiveFrom = "1970-01-01"

type ruleActionPayload struct {
	TemplateIDs []uuid.UUID `json:"template_ids,omitempty"`
}

func marshalRuleActionPayload(actionType string, templateIDs []uuid.UUID) ([]byte, error) {
	if actionType != "fixed_shift" {
		return []byte(`{}`), nil
	}
	return json.Marshal(ruleActionPayload{TemplateIDs: templateIDs})
}

func unmarshalRuleActionPayload(raw []byte) ([]uuid.UUID, error) {
	if len(raw) == 0 {
		return []uuid.UUID{}, nil
	}
	var payload ruleActionPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	if payload.TemplateIDs == nil {
		return []uuid.UUID{}, nil
	}
	return payload.TemplateIDs, nil
}

func scanAssignmentRule(row interface{ Scan(...any) error }) (api.AssignmentRule, error) {
	var item api.AssignmentRule
	var selectorRaw, actionRaw []byte
	var effFrom string
	var effTo *string
	var created, updated *time.Time
	if err := row.Scan(
		&item.ID, &item.VersionID, &item.VersionNumber,
		&item.ScopeTier, &item.SelectorType, &item.EmploymentID,
		&item.ActionType, &actionRaw, &item.PatternID, &item.AnchorDate,
		&item.Name, &item.Priority, &selectorRaw,
		&item.IsActive, &item.Reason, &created, &updated,
		&effFrom, &effTo,
	); err != nil {
		return api.AssignmentRule{}, err
	}
	if len(selectorRaw) > 0 {
		if err := json.Unmarshal(selectorRaw, &item.Conditions); err != nil {
			return api.AssignmentRule{}, err
		}
	}
	templateIDs, err := unmarshalRuleActionPayload(actionRaw)
	if err != nil {
		return api.AssignmentRule{}, err
	}
	item.TemplateIDs = templateIDs
	if effFrom != "" {
		f := effFrom
		item.StartDate = &f
	}
	item.EndDate = effTo
	if created != nil {
		item.CreatedAt = created.UTC().Format(time.RFC3339)
	}
	if updated != nil {
		item.UpdatedAt = updated.UTC().Format(time.RFC3339)
	}
	return item, nil
}

func scanAssignmentRuleVersion(row interface{ Scan(...any) error }) (api.AssignmentRuleVersion, error) {
	var item api.AssignmentRuleVersion
	var selectorRaw, actionRaw []byte
	var created time.Time
	if err := row.Scan(
		&item.ID, &item.RuleID, &item.VersionNumber,
		&item.EffectiveFrom, &item.EffectiveTo, &item.Priority,
		&item.SelectorType, &item.EmploymentID, &selectorRaw,
		&item.ActionType, &actionRaw, &item.PatternID, &item.AnchorDate,
		&item.Status, &item.CreatedBy, &item.Reason, &created,
	); err != nil {
		return api.AssignmentRuleVersion{}, err
	}
	if len(selectorRaw) > 0 {
		if err := json.Unmarshal(selectorRaw, &item.Conditions); err != nil {
			return api.AssignmentRuleVersion{}, err
		}
	}
	templateIDs, err := unmarshalRuleActionPayload(actionRaw)
	if err != nil {
		return api.AssignmentRuleVersion{}, err
	}
	item.TemplateIDs = templateIDs
	item.CreatedAt = created.UTC().Format(time.RFC3339)
	return item, nil
}

const latestRuleSelectSQL = `
	SELECT r.id, v.id, v.version_number,
		r.scope_tier, v.selector_type, v.employment_id,
		v.action_type, v.action_payload, v.pattern_id, v.anchor_date::text,
		r.name, v.priority, v.selector_payload,
		r.is_active, v.reason, r.created_at, r.updated_at,
		v.effective_from::text, v.effective_to::text
	FROM schedule_assignment_rules r
	JOIN LATERAL (
		SELECT *
		FROM schedule_assignment_rule_versions v
		WHERE v.rule_id = r.id
		ORDER BY (v.status = 'active') DESC, v.effective_from DESC, v.version_number DESC
		LIMIT 1
	) v ON true`

func (r AssignmentRuleRepository) ListAssignmentRules(ctx context.Context, filter api.AssignmentRuleFilter) ([]api.AssignmentRule, error) {
	db, err := requireDB(r.DB, "assignment rule repository")
	if err != nil {
		return nil, err
	}
	var scopeTier *string
	if filter.ScopeTier != "" {
		s := filter.ScopeTier
		scopeTier = &s
	}
	rows, err := db.Query(ctx, latestRuleSelectSQL+`
		WHERE r.archived_at IS NULL
		  AND ($1::text IS NULL OR r.scope_tier = $1)
		  AND ($2::uuid IS NULL OR v.employment_id = $2)
		ORDER BY v.priority DESC, r.created_at ASC`, scopeTier, filter.EmploymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]api.AssignmentRule, 0)
	for rows.Next() {
		item, err := scanAssignmentRule(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r AssignmentRuleRepository) ListAssignmentRuleVersions(ctx context.Context, ruleID uuid.UUID) ([]api.AssignmentRuleVersion, error) {
	db, err := requireDB(r.DB, "assignment rule repository")
	if err != nil {
		return nil, err
	}
	var exists bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schedule_assignment_rules WHERE id = $1)`, ruleID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, api.ErrAssignmentRuleNotFound
	}
	rows, err := db.Query(ctx, `SELECT id, rule_id, version_number,
		effective_from::text, effective_to::text, priority,
		selector_type, employment_id, selector_payload,
		action_type, action_payload, pattern_id, anchor_date::text,
		status, created_by, reason, created_at
		FROM schedule_assignment_rule_versions
		WHERE rule_id = $1
		ORDER BY version_number DESC`, ruleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	versions := make([]api.AssignmentRuleVersion, 0)
	for rows.Next() {
		v, err := scanAssignmentRuleVersion(rows)
		if err != nil {
			return nil, err
		}
		versions = append(versions, v)
	}
	return versions, rows.Err()
}

func marshalConditions(conditions api.AssignmentRuleConditions) ([]byte, error) {
	return json.Marshal(conditions)
}

func nullableActorID(actorID uuid.UUID) *uuid.UUID {
	if actorID == uuid.Nil {
		return nil
	}
	id := actorID
	return &id
}

func validateRuleTargetReferences(ctx context.Context, db DBTX, scopeTier string, employmentID *uuid.UUID, actionType string, patternID *uuid.UUID, templateIDs []uuid.UUID) error {
	if scopeTier == "personal" {
		if employmentID == nil || *employmentID == uuid.Nil {
			return api.ErrAssignmentRuleValidation
		}
		var exists bool
		if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM employment_segments WHERE id = $1 AND deleted_at IS NULL)`, *employmentID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return api.ErrAssignmentRuleValidation
		}
	}
	switch actionType {
	case "pattern":
		if patternID == nil || *patternID == uuid.Nil {
			return api.ErrAssignmentRuleValidation
		}
		var exists bool
		if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM working_patterns WHERE id = $1 AND deleted_at IS NULL)`, *patternID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return api.ErrAssignmentRuleValidation
		}
	case "fixed_shift":
		if len(templateIDs) == 0 {
			return api.ErrAssignmentRuleValidation
		}
		unique := make(map[uuid.UUID]struct{}, len(templateIDs))
		for _, id := range templateIDs {
			if id == uuid.Nil {
				return api.ErrAssignmentRuleValidation
			}
			unique[id] = struct{}{}
		}
		uniqueSlice := make([]uuid.UUID, 0, len(unique))
		for id := range unique {
			uniqueSlice = append(uniqueSlice, id)
		}
		var count int64
		if err := db.QueryRow(ctx, `SELECT count(*) FROM shift_templates WHERE id = ANY($1)`, uniqueSlice).Scan(&count); err != nil {
			return err
		}
		if count != int64(len(uniqueSlice)) {
			return api.ErrAssignmentRuleValidation
		}
	case "explicit_off":
		// no external references required
	default:
		return api.ErrAssignmentRuleValidation
	}
	return nil
}

func (r AssignmentRuleRepository) CreateAssignmentRule(ctx context.Context, actorID uuid.UUID, req api.CreateAssignmentRuleRequest) (api.AssignmentRule, error) {
	tx, err := r.begin(ctx)
	if err != nil {
		return api.AssignmentRule{}, err
	}
	scopeTier := req.ScopeTier
	if scopeTier == "" {
		if req.EmploymentID != nil {
			scopeTier = "personal"
		} else {
			scopeTier = "group"
		}
	}
	selectorType := "group_filter"
	if scopeTier == "personal" {
		selectorType = "employment"
	}
	actionType := req.ActionType
	if actionType == "" {
		if req.PatternID != nil {
			actionType = "pattern"
		} else if len(req.TemplateIDs) > 0 {
			actionType = "fixed_shift"
		}
	}
	effFrom := defaultRuleEffectiveFrom
	if req.StartDate != nil && *req.StartDate != "" {
		effFrom = *req.StartDate
	}
	var effTo *string
	if req.EndDate != nil && *req.EndDate != "" {
		v := *req.EndDate
		effTo = &v
	}
	if effTo != nil && *effTo < effFrom {
		return api.AssignmentRule{}, api.ErrAssignmentRuleValidation
	}
	selectorPayload := []byte(`{}`)
	if scopeTier == "group" {
		selectorPayload, err = marshalConditions(req.Conditions)
		if err != nil {
			return api.AssignmentRule{}, err
		}
	}
	actionPayload, err := marshalRuleActionPayload(actionType, req.TemplateIDs)
	if err != nil {
		return api.AssignmentRule{}, err
	}

	ruleID := uuid.New()
	versionID := uuid.New()
	var item api.AssignmentRule
	err = service.WithTx(ctx, tx, func(ctx context.Context, db pgx.Tx) error {
		if err := validateRuleTargetReferences(ctx, db, scopeTier, req.EmploymentID, actionType, req.PatternID, req.TemplateIDs); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `INSERT INTO schedule_assignment_rules (id, name, scope_tier, is_active) VALUES ($1, $2, $3, TRUE)`, ruleID, strings.TrimSpace(req.Name), scopeTier); err != nil {
			return mapConstraintError(err)
		}
		if _, err := db.Exec(ctx, `INSERT INTO schedule_assignment_rule_versions (
			id, rule_id, version_number, effective_from, effective_to, priority,
			selector_type, employment_id, selector_payload,
			action_type, pattern_id, anchor_date, action_payload,
			status, created_by, reason
		) VALUES ($1, $2, 1, $3::date, $4::date, $5, $6, $7, $8::jsonb, $9, $10, $11::date, $12::jsonb, 'active', $13, $14)`,
			versionID, ruleID, effFrom, effTo, req.Priority,
			selectorType, req.EmploymentID, selectorPayload,
			actionType, req.PatternID, nullableDate(req.AnchorDate), actionPayload,
			nullableActorID(actorID), req.Reason,
		); err != nil {
			return mapConstraintError(err)
		}
		scanned, scanErr := scanAssignmentRule(db.QueryRow(ctx, latestRuleSelectSQL+` WHERE r.id = $1`, ruleID))
		if scanErr != nil {
			return scanErr
		}
		item = scanned
		return nil
	})
	if err != nil {
		return api.AssignmentRule{}, err
	}
	return item, nil
}

type ruleVersionRow struct {
	id              uuid.UUID
	versionNumber   int
	effectiveFrom   time.Time
	effectiveTo     *time.Time
	priority        int
	selectorType    string
	employmentID    *uuid.UUID
	selectorPayload []byte
	actionType      string
	patternID       *uuid.UUID
	anchorDate      *string
	actionPayload   []byte
	createdBy       *uuid.UUID
	reason          *string
}

func ruleRangesOverlap(aFrom time.Time, aTo *time.Time, bFrom time.Time, bTo *time.Time) bool {
	if aTo != nil && bFrom.After(*aTo) {
		return false
	}
	if bTo != nil && aFrom.After(*bTo) {
		return false
	}
	return true
}

func hasVersionedRuleChanges(req api.UpdateAssignmentRuleRequest) bool {
	return req.Priority != nil ||
		req.Conditions != nil ||
		req.EmploymentIDPresent ||
		req.ActionType != nil ||
		req.PatternIDPresent ||
		req.TemplateIDsPresent ||
		req.AnchorDatePresent ||
		req.StartDatePresent ||
		req.EndDatePresent ||
		req.ReasonPresent
}

func (r AssignmentRuleRepository) UpdateAssignmentRule(ctx context.Context, ruleID, actorID uuid.UUID, req api.UpdateAssignmentRuleRequest) (api.AssignmentRule, error) {
	tx, err := r.begin(ctx)
	if err != nil {
		return api.AssignmentRule{}, err
	}
	var item api.AssignmentRule
	err = service.WithTx(ctx, tx, func(ctx context.Context, db pgx.Tx) error {
		var scopeTier, curName string
		var curActive bool
		if err := db.QueryRow(ctx, `SELECT scope_tier, name, is_active FROM schedule_assignment_rules WHERE id = $1 AND archived_at IS NULL FOR UPDATE`, ruleID).Scan(&scopeTier, &curName, &curActive); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return api.ErrAssignmentRuleNotFound
			}
			return err
		}

		newName := curName
		if req.Name != nil {
			newName = strings.TrimSpace(*req.Name)
		}
		newActive := curActive
		if req.IsActive != nil {
			newActive = *req.IsActive
		}
		if newName != curName || newActive != curActive {
			if _, err := db.Exec(ctx, `UPDATE schedule_assignment_rules SET name = $2, is_active = $3, updated_at = NOW() WHERE id = $1`, ruleID, newName, newActive); err != nil {
				return mapConstraintError(err)
			}
		}

		if hasVersionedRuleChanges(req) {
			if err := createUpdatedRuleVersion(ctx, db, ruleID, scopeTier, actorID, req); err != nil {
				return err
			}
		}

		scanned, scanErr := scanAssignmentRule(db.QueryRow(ctx, latestRuleSelectSQL+` WHERE r.id = $1`, ruleID))
		if scanErr != nil {
			return scanErr
		}
		item = scanned
		return nil
	})
	if err != nil {
		return api.AssignmentRule{}, err
	}
	return item, nil
}

func createUpdatedRuleVersion(ctx context.Context, db pgx.Tx, ruleID uuid.UUID, scopeTier string, actorID uuid.UUID, req api.UpdateAssignmentRuleRequest) error {
	var maxVersion int
	if err := db.QueryRow(ctx, `SELECT COALESCE(MAX(version_number), 0) FROM schedule_assignment_rule_versions WHERE rule_id = $1`, ruleID).Scan(&maxVersion); err != nil {
		return err
	}
	var base ruleVersionRow
	var baseFromStr string
	var baseToStr *string
	var requestedStart *string
	if req.StartDatePresent && req.StartDate != nil && *req.StartDate != nil && **req.StartDate != "" {
		requestedStart = *req.StartDate
	}
	if err := db.QueryRow(ctx, `SELECT id, version_number, effective_from::text, effective_to::text, priority,
		selector_type, employment_id, selector_payload,
		action_type, pattern_id, anchor_date::text, action_payload, created_by, reason
		FROM schedule_assignment_rule_versions
		WHERE rule_id = $1 AND status = 'active'
		  AND ($2::date IS NULL OR (effective_from <= $2::date AND (effective_to IS NULL OR effective_to >= $2::date)))
		ORDER BY effective_from DESC, version_number DESC
		LIMIT 1`, ruleID, requestedStart).Scan(
		&base.id, &base.versionNumber, &baseFromStr, &baseToStr, &base.priority,
		&base.selectorType, &base.employmentID, &base.selectorPayload,
		&base.actionType, &base.patternID, &base.anchorDate, &base.actionPayload,
		&base.createdBy, &base.reason,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return api.ErrAssignmentRuleNotFound
		}
		return err
	}
	base.effectiveFrom, _ = time.Parse("2006-01-02", baseFromStr)
	if baseToStr != nil && *baseToStr != "" {
		if parsed, err := time.Parse("2006-01-02", *baseToStr); err == nil {
			base.effectiveTo = &parsed
		}
	}

	// Merge version fields from request onto base version.
	newFrom := base.effectiveFrom
	if req.StartDatePresent {
		if req.StartDate == nil || *req.StartDate == nil || **req.StartDate == "" {
			newFrom, _ = time.Parse("2006-01-02", defaultRuleEffectiveFrom)
		} else {
			parsed, err := time.Parse("2006-01-02", **req.StartDate)
			if err != nil {
				return api.ErrAssignmentRuleValidation
			}
			newFrom = parsed
		}
	}
	newTo := base.effectiveTo
	if req.EndDatePresent {
		if req.EndDate == nil || *req.EndDate == nil || **req.EndDate == "" {
			newTo = nil
		} else {
			parsed, err := time.Parse("2006-01-02", **req.EndDate)
			if err != nil {
				return api.ErrAssignmentRuleValidation
			}
			newTo = &parsed
		}
	}
	if newTo != nil && newTo.Before(newFrom) {
		return api.ErrAssignmentRuleValidation
	}

	newPriority := base.priority
	if req.Priority != nil {
		newPriority = *req.Priority
	}
	newEmpID := base.employmentID
	if req.EmploymentIDPresent {
		if req.EmploymentID == nil || *req.EmploymentID == nil {
			newEmpID = nil
		} else {
			id := **req.EmploymentID
			newEmpID = &id
		}
	}
	if (scopeTier == "personal" && (newEmpID == nil || *newEmpID == uuid.Nil)) || (scopeTier == "group" && newEmpID != nil) {
		return api.ErrAssignmentRuleValidation
	}

	newSelectorPayload := base.selectorPayload
	if req.Conditions != nil && scopeTier == "group" {
		encoded, err := marshalConditions(*req.Conditions)
		if err != nil {
			return err
		}
		newSelectorPayload = encoded
	}

	newActionType := base.actionType
	if req.ActionType != nil {
		newActionType = *req.ActionType
	}
	newPatternID := base.patternID
	if req.PatternIDPresent {
		if req.PatternID == nil || *req.PatternID == nil {
			newPatternID = nil
		} else {
			id := **req.PatternID
			newPatternID = &id
		}
	}
	newTemplateIDs, err := unmarshalRuleActionPayload(base.actionPayload)
	if err != nil {
		return err
	}
	if req.TemplateIDsPresent {
		newTemplateIDs = req.TemplateIDs
	}
	// Cleanly normalize action-specific fields when switching action_type.
	switch newActionType {
	case "pattern":
		newTemplateIDs = nil
		if newPatternID == nil || *newPatternID == uuid.Nil {
			return api.ErrAssignmentRuleValidation
		}
	case "fixed_shift":
		newPatternID = nil
		if len(newTemplateIDs) == 0 {
			return api.ErrAssignmentRuleValidation
		}
	case "explicit_off":
		newPatternID = nil
		newTemplateIDs = nil
	default:
		return api.ErrAssignmentRuleValidation
	}
	newAnchorDate := base.anchorDate
	if !req.AnchorDatePresent && newAnchorDate == nil && newActionType == "pattern" && base.actionType == "pattern" && !req.PatternIDPresent {
		originalStart := base.effectiveFrom.Format("2006-01-02")
		newAnchorDate = &originalStart
	}
	if req.AnchorDatePresent {
		if req.AnchorDate == nil || *req.AnchorDate == nil || **req.AnchorDate == "" {
			newAnchorDate = nil
		} else {
			v := **req.AnchorDate
			newAnchorDate = &v
		}
	}
	if newActionType != "pattern" {
		newAnchorDate = nil
	}
	newReason := base.reason
	if req.ReasonPresent {
		if req.Reason == nil || *req.Reason == nil {
			newReason = nil
		} else {
			v := **req.Reason
			newReason = &v
		}
	}

	if err := validateRuleTargetReferences(ctx, db, scopeTier, newEmpID, newActionType, newPatternID, newTemplateIDs); err != nil {
		return err
	}
	newActionPayload, err := marshalRuleActionPayload(newActionType, newTemplateIDs)
	if err != nil {
		return err
	}

	// Load all currently active versions of this rule and supersede any that overlap [newFrom, newTo].
	rows, err := db.Query(ctx, `SELECT id, version_number, effective_from::text, effective_to::text, priority,
		selector_type, employment_id, selector_payload,
		action_type, pattern_id, anchor_date::text, action_payload, created_by, reason
		FROM schedule_assignment_rule_versions
		WHERE rule_id = $1 AND status = 'active'
		ORDER BY effective_from ASC, version_number ASC`, ruleID)
	if err != nil {
		return err
	}
	activeVersions := make([]ruleVersionRow, 0)
	for rows.Next() {
		var v ruleVersionRow
		var fStr string
		var tStr *string
		if err := rows.Scan(&v.id, &v.versionNumber, &fStr, &tStr, &v.priority,
			&v.selectorType, &v.employmentID, &v.selectorPayload,
			&v.actionType, &v.patternID, &v.anchorDate, &v.actionPayload,
			&v.createdBy, &v.reason); err != nil {
			rows.Close()
			return err
		}
		v.effectiveFrom, _ = time.Parse("2006-01-02", fStr)
		if tStr != nil && *tStr != "" {
			if parsed, err := time.Parse("2006-01-02", *tStr); err == nil {
				v.effectiveTo = &parsed
			}
		}
		activeVersions = append(activeVersions, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	nextVersion := maxVersion + 1
	insertVersion := func(vFrom time.Time, vTo *time.Time, priority int, selType string, empID *uuid.UUID, selPayload []byte, actType string, patID *uuid.UUID, anchor *string, actPayload []byte, createdBy *uuid.UUID, reason *string) error {
		var toStr *string
		if vTo != nil {
			s := vTo.Format("2006-01-02")
			toStr = &s
		}
		_, insertErr := db.Exec(ctx, `INSERT INTO schedule_assignment_rule_versions (
			id, rule_id, version_number, effective_from, effective_to, priority,
			selector_type, employment_id, selector_payload,
			action_type, pattern_id, anchor_date, action_payload,
			status, created_by, reason
		) VALUES ($1, $2, $3, $4::date, $5::date, $6, $7, $8, $9::jsonb, $10, $11, $12::date, $13::jsonb, 'active', $14, $15)`,
			uuid.New(), ruleID, nextVersion, vFrom.Format("2006-01-02"), toStr, priority,
			selType, empID, selPayload,
			actType, patID, anchor, actPayload,
			createdBy, reason,
		)
		if insertErr != nil {
			return mapConstraintError(insertErr)
		}
		nextVersion++
		return nil
	}

	for _, existing := range activeVersions {
		if !ruleRangesOverlap(existing.effectiveFrom, existing.effectiveTo, newFrom, newTo) {
			continue
		}
		if _, err := db.Exec(ctx, `UPDATE schedule_assignment_rule_versions SET status = 'superseded' WHERE id = $1`, existing.id); err != nil {
			return err
		}
		// Preserve non-overlapping prefix before newFrom without mutating the superseded row.
		if existing.effectiveFrom.Before(newFrom) {
			prefixEnd := newFrom.AddDate(0, 0, -1)
			trimReason := "Auto-closed prior effective range before new rule version"
			if err := insertVersion(existing.effectiveFrom, &prefixEnd, existing.priority, existing.selectorType, existing.employmentID, existing.selectorPayload, existing.actionType, existing.patternID, existing.anchorDate, existing.actionPayload, existing.createdBy, &trimReason); err != nil {
				return err
			}
		}
		// Preserve non-overlapping suffix after newTo if new version has an end date.
		if newTo != nil && (existing.effectiveTo == nil || existing.effectiveTo.After(*newTo)) {
			suffixStart := newTo.AddDate(0, 0, 1)
			trimReason := "Auto-preserved trailing effective range after new rule version"
			anchor := existing.anchorDate
			if existing.actionType == "pattern" && anchor == nil {
				originalStart := existing.effectiveFrom.Format("2006-01-02")
				anchor = &originalStart
			}
			if err := insertVersion(suffixStart, existing.effectiveTo, existing.priority, existing.selectorType, existing.employmentID, existing.selectorPayload, existing.actionType, existing.patternID, anchor, existing.actionPayload, existing.createdBy, &trimReason); err != nil {
				return err
			}
		}
	}

	return insertVersion(newFrom, newTo, newPriority, base.selectorType, newEmpID, newSelectorPayload, newActionType, newPatternID, newAnchorDate, newActionPayload, nullableActorID(actorID), newReason)
}

func (r AssignmentRuleRepository) DeleteAssignmentRule(ctx context.Context, ruleID uuid.UUID) error {
	tx, err := r.begin(ctx)
	if err != nil {
		return err
	}
	return service.WithTx(ctx, tx, func(ctx context.Context, db pgx.Tx) error {
		tag, err := db.Exec(ctx, `UPDATE schedule_assignment_rules SET is_active = FALSE, archived_at = NOW(), updated_at = NOW() WHERE id = $1 AND archived_at IS NULL`, ruleID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return api.ErrAssignmentRuleNotFound
		}
		_, err = db.Exec(ctx, `UPDATE schedule_assignment_rule_versions SET status = 'superseded' WHERE rule_id = $1 AND status = 'active'`, ruleID)
		return err
	})
}

func nullableDate(value *string) any {
	if value == nil || *value == "" {
		return nil
	}
	return *value
}
