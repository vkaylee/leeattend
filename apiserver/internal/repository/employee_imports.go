package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

type EmployeeImportRepository struct {
	DB      DBTX
	BeginTx func(context.Context) (TxBeginner, error)
}

func (r EmployeeImportRepository) begin(ctx context.Context) (TxBeginner, error) {
	if r.BeginTx != nil {
		return r.BeginTx(ctx)
	}
	db, err := requireDB(r.DB, "employee import repository")
	if err != nil {
		return nil, err
	}
	beginner, ok := db.(TxBeginner)
	if !ok {
		return nil, errors.New("employee import repository: database does not support transactions")
	}
	return beginner, nil
}

func (r EmployeeImportRepository) CreateEmployeeImportJob(ctx context.Context, userID uuid.UUID, filePath string, jobID uuid.UUID) error {
	db, err := requireDB(r.DB, "employee import repository")
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `INSERT INTO attendance_import_jobs
		(id, user_id, status, total_rows, processed_rows, file_path, target_type, created_at, updated_at)
		VALUES ($1, $2, 'pending', 0, 0, $3, 'employee', NOW(), NOW())`,
		jobID, userID, filePath)
	return err
}

func (r EmployeeImportRepository) GetEmployeeImportStatus(ctx context.Context, id, userID uuid.UUID) (string, int, error) {
	db, err := requireDB(r.DB, "employee import repository")
	if err != nil {
		return "", 0, err
	}
	var status string
	var count int
	err = db.QueryRow(ctx, `SELECT status::text, processed_rows FROM attendance_import_jobs WHERE id=$1 AND user_id=$2 AND target_type IN ('employee_import','bulk_termination')`, id, userID).Scan(&status, &count)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, api.ErrNotFound
	}
	return status, count, err
}

func (r EmployeeImportRepository) TerminationCandidates(ctx context.Context, codes []string) ([]api.TerminationCandidate, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	db, err := requireDB(r.DB, "employee import repository")
	if err != nil {
		return nil, err
	}
	upperCodes := make([]string, len(codes))
	for i, c := range codes {
		upperCodes[i] = strings.ToUpper(strings.TrimSpace(c))
	}

	empRows, err := db.Query(ctx, `SELECT DISTINCT t.employee_id, t.employee_number, e.full_name
		FROM employee_tenures t
		JOIN employees e ON e.id = t.employee_id
		WHERE t.deleted_at IS NULL
		  AND e.deleted_at IS NULL
		  AND UPPER(t.employee_number) = ANY($1)`,
		upperCodes)
	if err != nil {
		return nil, err
	}
	defer empRows.Close()

	candidatesByEmpID := make(map[uuid.UUID]*api.TerminationCandidate)
	candidateList := make([]*api.TerminationCandidate, 0)
	empIDs := make([]uuid.UUID, 0)

	for empRows.Next() {
		var (
			id   uuid.UUID
			code string
			name string
		)
		if err := empRows.Scan(&id, &code, &name); err != nil {
			return nil, err
		}
		candidate := &api.TerminationCandidate{
			EmployeeID:   id,
			EmployeeCode: code,
			FullName:     name,
			Employments:  make([]api.TerminationEmployment, 0),
			Balances:     make(map[int][]api.TerminationLeaveBalance),
		}
		candidatesByEmpID[id] = candidate
		candidateList = append(candidateList, candidate)
		empIDs = append(empIDs, id)
	}
	if err := empRows.Err(); err != nil {
		return nil, err
	}
	if len(empIDs) == 0 {
		return nil, nil
	}

	employmentsRows, err := db.Query(ctx, `SELECT id, employee_id, status, start_date
		FROM employment_segments
		WHERE employee_id = ANY($1) AND deleted_at IS NULL
		ORDER BY start_date DESC`,
		empIDs)
	if err != nil {
		return nil, err
	}
	defer employmentsRows.Close()

	employmentToCandidate := make(map[uuid.UUID]*api.TerminationCandidate)
	employmentIDs := make([]uuid.UUID, 0)

	for employmentsRows.Next() {
		var (
			empID      uuid.UUID
			employeeID uuid.UUID
			status     string
			startDate  time.Time
		)
		if err := employmentsRows.Scan(&empID, &employeeID, &status, &startDate); err != nil {
			return nil, err
		}
		if cand, ok := candidatesByEmpID[employeeID]; ok {
			cand.Employments = append(cand.Employments, api.TerminationEmployment{
				ID:        empID,
				Status:    status,
				StartDate: startDate,
			})
			employmentToCandidate[empID] = cand
			employmentIDs = append(employmentIDs, empID)
		}
	}
	if err := employmentsRows.Err(); err != nil {
		return nil, err
	}

	if len(employmentIDs) > 0 {
		balanceRows, err := db.Query(ctx, `SELECT lb.employment_id, lb.year, lb.entitlement, lt.id, lt.code, lt.name
			FROM leave_balances lb
			JOIN leave_types lt ON lt.id = lb.leave_type_id
			WHERE lb.employment_id = ANY($1)`,
			employmentIDs)
		if err != nil {
			return nil, err
		}
		defer balanceRows.Close()

		for balanceRows.Next() {
			var (
				employmentID uuid.UUID
				year         int
				entitlement  int
				typeID       uuid.UUID
				typeCode     string
				typeName     string
			)
			if err := balanceRows.Scan(&employmentID, &year, &entitlement, &typeID, &typeCode, &typeName); err != nil {
				return nil, err
			}
			if cand, ok := employmentToCandidate[employmentID]; ok {
				cand.Balances[year] = append(cand.Balances[year], api.TerminationLeaveBalance{
					LeaveTypeID:   typeID,
					LeaveTypeCode: typeCode,
					LeaveTypeName: typeName,
					Entitlement:   entitlement,
				})
			}
		}
		if err := balanceRows.Err(); err != nil {
			return nil, err
		}
	}

	result := make([]api.TerminationCandidate, len(candidateList))
	for i, c := range candidateList {
		result[i] = *c
	}
	return result, nil
}

func (r EmployeeImportRepository) TerminationStatuses(ctx context.Context, employmentIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	if len(employmentIDs) == 0 {
		return make(map[uuid.UUID]string), nil
	}
	db, err := requireDB(r.DB, "employee import repository")
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT id, status FROM employment_segments WHERE id = ANY($1) AND deleted_at IS NULL`,
		employmentIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[uuid.UUID]string, len(employmentIDs))
	for rows.Next() {
		var id uuid.UUID
		var status string
		if err := rows.Scan(&id, &status); err != nil {
			return nil, err
		}
		result[id] = status
	}
	return result, rows.Err()
}

func (r EmployeeImportRepository) TerminateEmploymentsTransactional(ctx context.Context, rows []api.TerminationJobRow) (int, error) {
	return r.terminateEmployments(ctx, rows, uuid.Nil, uuid.Nil)
}

func (r EmployeeImportRepository) terminateEmployments(ctx context.Context, rows []api.TerminationJobRow, jobID, lease uuid.UUID) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	txBeginner, err := r.begin(ctx)
	if err != nil {
		return 0, err
	}
	tx, err := txBeginner.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if jobID != uuid.Nil {
		if err := lockImportLease(ctx, tx, jobID, lease); err != nil {
			return 0, err
		}
	}

	if err := lockTerminationImportParents(ctx, tx, rows); err != nil {
		return 0, err
	}

	successCount, err := terminateImportRows(ctx, tx, rows)
	if err != nil {
		return successCount, err
	}

	if err := commitTerminationImport(ctx, tx, jobID, lease, successCount); err != nil {
		return 0, err
	}
	return successCount, nil
}

func commitTerminationImport(ctx context.Context, tx pgx.Tx, jobID, lease uuid.UUID, count int) error {
	if jobID != uuid.Nil {
		if err := finishImportJob(ctx, tx, jobID, lease, count); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func terminateImportRows(ctx context.Context, tx pgx.Tx, rows []api.TerminationJobRow) (int, error) {
	count := 0
	for _, row := range rows {
		terminated, err := terminateImportRow(ctx, tx, row)
		if err != nil {
			return count, err
		}
		if terminated {
			count++
		}
	}
	return count, nil
}

func lockTerminationImportParents(ctx context.Context, tx pgx.Tx, rows []api.TerminationJobRow) error {
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.EmploymentID
	}
	// Lock every parent in stable order before locking or changing its children.
	parents, err := tx.Query(ctx, `SELECT t.id FROM employee_tenures t
		WHERE t.deleted_at IS NULL AND t.id IN (
			SELECT r.tenure_id FROM employment_segments s
			JOIN employment_relationships r ON r.id=s.relationship_id AND r.deleted_at IS NULL
			WHERE s.id=ANY($1) AND s.deleted_at IS NULL
		) ORDER BY t.id FOR UPDATE`, ids)
	if err != nil {
		return err
	}
	for parents.Next() {
		var id uuid.UUID
		if err := parents.Scan(&id); err != nil {
			parents.Close()
			return err
		}
	}
	if err := parents.Err(); err != nil {
		parents.Close()
		return err
	}
	parents.Close()
	return nil
}

func terminateImportRow(ctx context.Context, tx pgx.Tx, row api.TerminationJobRow) (bool, error) {
	termDate, err := time.Parse("2006-01-02", row.TerminationDate)
	if err != nil {
		return false, fmt.Errorf("invalid termination date %s: %w", row.TerminationDate, err)
	}
	var startDate time.Time
	var currentStatus string
	var employeeID, employerID, relationshipID uuid.UUID
	err = tx.QueryRow(ctx, `SELECT employee_id, employer_id, status, start_date, relationship_id
				FROM employment_segments
				WHERE id = $1 AND deleted_at IS NULL
				FOR UPDATE`,
		row.EmploymentID).Scan(&employeeID, &employerID, &currentStatus, &startDate, &relationshipID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	if termDate.Before(startDate) {
		return false, fmt.Errorf("termination date precedes employment start date")
	}
	if currentStatus == "terminated" {
		return false, nil
	}
	if err := checkLockedPayrollForEmployeeDate(ctx, tx, employerID, row.TerminationDate); err != nil {
		return false, err
	}

	_, err = tx.Exec(ctx, `UPDATE employment_segments
			SET status = 'terminated', end_date = $1::date, termination_reason = $2, notes = $3, updated_at = NOW()
			WHERE id = $4 AND deleted_at IS NULL`,
		row.TerminationDate, row.TerminationReason, row.TerminationNotes, row.EmploymentID)
	if err != nil {
		return false, err
	}

	if err := terminateImportRelationship(ctx, tx, relationshipID, row); err != nil {
		return false, err
	}
	if err := prorateTerminationImportLeave(ctx, tx, row, startDate, termDate); err != nil {
		return false, err
	}
	return true, nil
}

func terminateImportRelationship(ctx context.Context, tx pgx.Tx, relationshipID uuid.UUID, row api.TerminationJobRow) error {
	var tenureID uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT tenure_id FROM employment_relationships WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, relationshipID).Scan(&tenureID); err != nil {
		return err
	}
	if err := closeRelationshipPolicyMemberships(ctx, tx, []uuid.UUID{relationshipID}, row.TerminationDate); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE employment_relationships
				SET status = 'terminated', end_date = $1::date, termination_reason = $2, notes = $3, updated_at = NOW()
				WHERE id = $4 AND deleted_at IS NULL`,
		row.TerminationDate, row.TerminationReason, row.TerminationNotes, relationshipID)
	if err != nil {
		return err
	}
	return closeTerminationImportTenure(ctx, tx, tenureID, row)
}

func closeTerminationImportTenure(ctx context.Context, tx pgx.Tx, tenureID uuid.UUID, row api.TerminationJobRow) error {
	// Close parent tenure when its last open relationship ends, and revoke active sessions.
	var remainingOpen int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM employment_relationships WHERE tenure_id = $1 AND deleted_at IS NULL AND end_date IS NULL`, tenureID).Scan(&remainingOpen); err != nil {
		return err
	}
	if remainingOpen == 0 {
		var tenureUserID *uuid.UUID
		var tenureEnd *time.Time
		if err := tx.QueryRow(ctx, `SELECT user_id, end_date FROM employee_tenures WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, tenureID).Scan(&tenureUserID, &tenureEnd); err != nil {
			return err
		}
		if tenureEnd == nil {
			var effectiveTenureEnd string
			if err := tx.QueryRow(ctx, `SELECT GREATEST($1::date, COALESCE(MAX(end_date), $1::date))::text FROM employment_relationships WHERE tenure_id = $2 AND deleted_at IS NULL`, row.TerminationDate, tenureID).Scan(&effectiveTenureEnd); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE employee_tenures SET end_date = $1::date, termination_reason = COALESCE($2, termination_reason), notes = COALESCE($3, notes), updated_at = NOW() WHERE id = $4`, effectiveTenureEnd, row.TerminationReason, row.TerminationNotes, tenureID); err != nil {
				return err
			}
			if tenureUserID != nil && *tenureUserID != uuid.Nil {
				if err := revokeUserSessionsDBTX(ctx, tx, *tenureUserID); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func prorateTerminationImportLeave(ctx context.Context, tx pgx.Tx, row api.TerminationJobRow, startDate, termDate time.Time) error {
	year := termDate.Year()
	startOfYear := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	endOfYear := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC)
	effectiveStart := startDate
	if effectiveStart.Before(startOfYear) {
		effectiveStart = startOfYear
	}
	daysWorked := int(termDate.Sub(effectiveStart).Hours()/24) + 1
	totalDays := int(endOfYear.Sub(startOfYear).Hours()/24) + 1

	balRows, err := tx.Query(ctx, `SELECT id, leave_type_id, entitlement FROM leave_balances WHERE employment_id = $1 AND year = $2`,
		row.EmploymentID, year)
	if err != nil {
		return err
	}
	type existingBal struct {
		id          uuid.UUID
		leaveTypeID uuid.UUID
		entitlement int
	}
	bals := make([]existingBal, 0)
	for balRows.Next() {
		var b existingBal
		if err := balRows.Scan(&b.id, &b.leaveTypeID, &b.entitlement); err != nil {
			balRows.Close()
			return err
		}
		bals = append(bals, b)
	}
	if err := balRows.Err(); err != nil {
		balRows.Close()
		return err
	}
	balRows.Close()

	for _, b := range bals {
		prorated := 0
		if daysWorked > 0 && totalDays > 0 {
			prorated = (b.entitlement*daysWorked + totalDays/2) / totalDays
		}
		_, err = tx.Exec(ctx, `UPDATE leave_balances
				SET entitlement = $1, updated_at = NOW()
				WHERE id = $2`,
			prorated, b.id)
		if err != nil {
			return err
		}
	}

	return nil
}
