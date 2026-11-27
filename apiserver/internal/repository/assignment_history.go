package repository

import (
	"context"
	"time"

	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

type AssignmentHistoryRepository struct {
	DB DBTX
}

func scanAssignmentHistory(row interface{ Scan(...any) error }) (api.AssignmentHistory, error) {
	var item api.AssignmentHistory
	var created time.Time
	if err := row.Scan(&item.ID, &item.EmployeeID, &item.EmployeeName, &item.AssignmentType, &item.ShiftName, &item.DateRange, &created); err != nil {
		return api.AssignmentHistory{}, err
	}
	item.CreatedAt = created.UTC().Format(time.RFC3339)
	return item, nil
}

const assignmentHistoryQuery = `
	SELECT id, employee_id, employee_name, assignment_type, shift_name, date_range, created_at
	FROM (
		SELECT v.id, emp.employee_id,
			COALESCE((SELECT full_name FROM employees WHERE id = emp.employee_id), '') AS employee_name,
			CASE v.action_type WHEN 'pattern' THEN 'pattern' WHEN 'explicit_off' THEN 'explicit_off' ELSE 'fixed' END AS assignment_type,
			CASE WHEN v.action_type = 'pattern' THEN wp.name
				WHEN v.action_type = 'fixed_shift' THEN (
					SELECT string_agg(st.name, ', ' ORDER BY ids.ordinality)
					FROM jsonb_array_elements_text(v.action_payload->'template_ids') WITH ORDINALITY AS ids(id, ordinality)
					JOIN shift_templates st ON st.id::text = ids.id
				)
			END AS shift_name,
			TO_CHAR(v.effective_from, 'YYYY-MM-DD') || CASE WHEN v.effective_to IS NULL THEN ' -> ∞' ELSE ' -> ' || TO_CHAR(v.effective_to, 'YYYY-MM-DD') END AS date_range,
			v.created_at
		FROM schedule_assignment_rule_versions v
		JOIN employment_segments emp ON emp.id = v.employment_id
		LEFT JOIN working_patterns wp ON wp.id = v.pattern_id
		UNION ALL
		SELECT sr.id, emp.employee_id,
			COALESCE((SELECT full_name FROM employees WHERE id = emp.employee_id), '') AS employee_name,
			'roster' AS assignment_type,
			CASE WHEN sr.template_id IS NULL THEN 'OFF' ELSE st.name END AS shift_name,
			TO_CHAR(sr.date, 'YYYY-MM-DD') AS date_range,
			sr.created_at
		FROM shift_rosters sr
		LEFT JOIN shift_templates st ON st.id = sr.template_id
		JOIN employment_segments emp ON emp.id = sr.employment_id
	) history
`

func (r AssignmentHistoryRepository) ListAssignmentHistory(ctx context.Context, page, limit int) ([]api.AssignmentHistory, int64, error) {
	db, err := requireDB(r.DB, "assignment history repository")
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM (`+assignmentHistoryQuery+`) history`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := db.Query(ctx, assignmentHistoryQuery+` ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]api.AssignmentHistory, 0)
	for rows.Next() {
		item, err := scanAssignmentHistory(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}
