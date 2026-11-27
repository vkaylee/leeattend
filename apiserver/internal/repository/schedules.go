package repository

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

type ScheduleRepository struct {
	DB      DBTX
	BeginTx func(context.Context) (TxBeginner, error)
}

func (r ScheduleRepository) begin(ctx context.Context) (TxBeginner, error) {
	if r.BeginTx != nil {
		return r.BeginTx(ctx)
	}
	db, err := requireDB(r.DB, "schedule repository")
	if err != nil {
		return nil, err
	}
	beginner, ok := db.(TxBeginner)
	if !ok {
		return nil, errors.New("schedule repository: database does not support transactions")
	}
	return beginner, nil
}

type employeeRow struct {
	employmentID      uuid.UUID
	employerID        uuid.UUID
	departmentID      *uuid.UUID
	fullName          string
	employeeIDNumber  string
	tags              []string
	primaryLocationID *uuid.UUID
	employeeID        uuid.UUID
	startDate         time.Time
	endDate           *time.Time
}

type shiftTemplateInfo struct {
	name     string
	versions []shiftVersionInfo
}

type shiftVersionInfo struct {
	id            uuid.UUID
	reportSymbol  *string
	effectiveFrom time.Time
	effectiveTo   *time.Time
	intervals     []shiftIntervalInfo
}

type shiftIntervalInfo struct {
	sortOrder             int
	startTime             *string
	endTime               *string
	startDayOffset        int
	endDayOffset          int
	startUTCOffsetMinutes *int
	endUTCOffsetMinutes   *int
	breakDurationMinutes  *int
	breakStart            *string
	breakEnd              *string
	breakPunchMode        *string
}

func primaryShiftInterval(version shiftVersionInfo) *shiftIntervalInfo {
	if len(version.intervals) == 0 {
		return nil
	}
	return &version.intervals[0]
}

func selectEffectiveShiftVersion(shifts map[uuid.UUID]shiftTemplateInfo, templateID uuid.UUID, date time.Time) (shiftVersionInfo, bool, bool) {
	meta, ok := shifts[templateID]
	if !ok {
		return shiftVersionInfo{}, false, false
	}
	var selected shiftVersionInfo
	matches := 0
	for _, version := range meta.versions {
		if date.Before(version.effectiveFrom) || (version.effectiveTo != nil && date.After(*version.effectiveTo)) {
			continue
		}
		selected = version
		matches++
	}
	return selected, matches == 1, matches > 1
}

func calendarDayDifference(date, anchor time.Time) int {
	dateDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	anchorDay := time.Date(anchor.Year(), anchor.Month(), anchor.Day(), 0, 0, 0, 0, time.UTC)
	return int(dateDay.Sub(anchorDay) / (24 * time.Hour))
}

func normalizedCycleDay(day, cycleLength int) int {
	day %= cycleLength
	if day < 0 {
		day += cycleLength
	}
	return day
}

type contractEntry struct {
	employerID uuid.UUID
	startDate  time.Time
	endDate    *time.Time
}

type assignmentEntry struct {
	hostLocationID uuid.UUID
	startDate      time.Time
	endDate        *time.Time
}

type deptHistoryEntry struct {
	departmentID  uuid.UUID
	effectiveDate time.Time
}

type holidayEntry struct {
	name   string
	isPaid bool
}

type patternDayDetail struct {
	explicitOff bool
	templateIDs []uuid.UUID
}

type unifiedScheduleRule struct {
	ruleID          uuid.UUID
	ruleVersionID   *uuid.UUID
	name            string
	scopeTier       string // "personal" or "group"
	priority        int
	effectiveFrom   *time.Time
	effectiveTo     *time.Time
	employmentID    *uuid.UUID
	cond            api.AssignmentRuleConditions
	actionType      string // "fixed_shift", "pattern", "explicit_off"
	templateIDs     []uuid.UUID
	patternID       *uuid.UUID
	anchorDate      *time.Time
	patternType     string // "weekly" or "rotation"
	cycleLengthDays *int
	patternDetails  map[int]patternDayDetail
}

type resolvedOrgContext struct {
	employerID   *uuid.UUID
	locationID   *uuid.UUID
	departmentID *uuid.UUID
}

type resolvedShiftResult struct {
	outcome               string // "work", "explicit_off", "missing", "conflict"
	source                string // "roster", "assignment_rule", "pattern", "fixed", "conflict", "none"
	shiftIDs              []*uuid.UUID
	pinnedShiftVersionIDs []*uuid.UUID
	ruleID                *uuid.UUID
	ruleVersionID         *uuid.UUID
	patternID             *uuid.UUID
	rosterID              *uuid.UUID
	traces                []api.ScheduleTrace
}

type resolvedScheduleDay struct {
	employmentID          uuid.UUID
	date                  string
	outcome               string
	shiftIDs              []*uuid.UUID
	pinnedShiftVersionIDs []*uuid.UUID
	breakWorkedOverrides  []api.ScheduleBreakWorkedOverride
	source                string
	ruleID                *uuid.UUID
	ruleVersionID         *uuid.UUID
	patternID             *uuid.UUID
	rosterID              *uuid.UUID
	orgContext            resolvedOrgContext
	traces                []api.ScheduleTrace
	isHoliday             bool
	holidayPaid           bool
	holidayName           *string
	timezone              string
}

type scheduleDayKey struct {
	employmentID uuid.UUID
	date         string
}

type resolvedEmployeeSchedule struct {
	employmentID     uuid.UUID
	employeeID       uuid.UUID
	employeeIDNumber string
	fullName         string
	days             []resolvedScheduleDay
}

type scheduleResolution struct {
	employees []resolvedEmployeeSchedule
	shifts    map[uuid.UUID]shiftTemplateInfo
}

func (r ScheduleRepository) GetOfficialSchedules(ctx context.Context, startDate, endDate time.Time, employmentIDs []uuid.UUID, page, limit int) (api.PaginatedEmployeeSchedules, error) {
	db, err := requireDB(r.DB, "schedule repository")
	if err != nil {
		return api.PaginatedEmployeeSchedules{}, err
	}
	page, limit = normalizedPage(page), normalizedLimit(limit)
	start, end := startDate.Format("2006-01-02"), endDate.Format("2006-01-02")
	var total int64
	if err := db.QueryRow(ctx, `SELECT count(*) FROM employees e JOIN employment_segments emp ON emp.employee_id = e.id WHERE emp.deleted_at IS NULL AND emp.start_date <= $2::date AND (emp.end_date IS NULL OR emp.end_date >= $1::date) AND (COALESCE(cardinality($3::uuid[]), 0) = 0 OR emp.id = ANY($3::uuid[]))`, start, end, employmentIDs).Scan(&total); err != nil {
		return api.PaginatedEmployeeSchedules{}, err
	}
	rows, err := db.Query(ctx, `WITH eligible_employments AS (
		SELECT emp.id AS employment_id, e.id AS employee_id, e.full_name,
			COALESCE(t.employee_number, '') AS employee_id_number,
			emp.start_date, emp.end_date
		FROM employment_segments emp
		JOIN employees e ON e.id = emp.employee_id
		LEFT JOIN employment_relationships er ON er.id = emp.relationship_id AND er.employee_id = emp.employee_id
		LEFT JOIN employee_tenures t ON t.id = er.tenure_id AND t.employee_id = e.id AND t.deleted_at IS NULL
			AND t.start_date <= emp.start_date AND (t.end_date IS NULL OR t.end_date >= emp.start_date)
		WHERE emp.deleted_at IS NULL AND emp.start_date <= $2::date AND (emp.end_date IS NULL OR emp.end_date >= $1::date)
			AND (COALESCE(cardinality($3::uuid[]), 0) = 0 OR emp.id = ANY($3::uuid[]))
		ORDER BY emp.start_date DESC, emp.id
		LIMIT $4 OFFSET $5
	), eligible_days AS (
		SELECT ee.*, days.day::date AS business_date
		FROM eligible_employments ee
		CROSS JOIN LATERAL generate_series(GREATEST(ee.start_date, $1::date), LEAST(COALESCE(ee.end_date, $2::date), $2::date), interval '1 day') AS days(day)
	)
	SELECT ed.employment_id, ed.employee_id, ed.full_name, ed.employee_id_number, ed.business_date::text,
		r.id, r.revision_number, r.state, r.timezone, r.published_at, r.source,
		(array_agg(ws.template_id ORDER BY ws.sort_order, ws.id) FILTER (WHERE ws.id IS NOT NULL))[1],
		(array_agg(st.name ORDER BY ws.sort_order, ws.id) FILTER (WHERE ws.id IS NOT NULL))[1],
		(array_agg(sv.report_symbol ORDER BY ws.sort_order, ws.id) FILTER (WHERE ws.id IS NOT NULL))[1],
		(array_agg(ws.scheduled_start::text ORDER BY ws.sort_order, ws.id) FILTER (WHERE ws.id IS NOT NULL))[1],
		(array_agg(ws.scheduled_end::text ORDER BY ws.sort_order, ws.id) FILTER (WHERE ws.id IS NOT NULL))[1],
		COALESCE(jsonb_agg(jsonb_build_object(
			'shift_id', sv.template_id,
			'shift_version_id', ws.selected_shift_version_id,
			'sort_order', ws.sort_order,
			'start_time', ws.scheduled_start::text,
			'end_time', ws.scheduled_end::text,
			'scheduled_start_at', ws.scheduled_start_at,
			'scheduled_end_at', ws.scheduled_end_at,
			'breaks', ws.breaks_snapshot,
			'shift_name', st.name,
			'shift_symbol', sv.report_symbol
		) ORDER BY ws.sort_order, ws.id) FILTER (WHERE ws.id IS NOT NULL), '[]'::jsonb)
	FROM eligible_days ed
	LEFT JOIN schedule_day_revisions r ON r.employment_id = ed.employment_id AND r.business_date = ed.business_date AND r.state IN ('published', 'explicit_off')
	LEFT JOIN work_segments ws ON ws.schedule_revision_id = r.id
	LEFT JOIN shift_versions sv ON sv.id = ws.selected_shift_version_id
	LEFT JOIN shift_templates st ON st.id = ws.template_id
	GROUP BY ed.employment_id, ed.employee_id, ed.full_name, ed.employee_id_number, ed.start_date, ed.business_date, r.id, r.revision_number, r.state, r.timezone, r.published_at, r.source
	ORDER BY ed.start_date DESC, ed.employment_id, ed.business_date
	`, start, end, employmentIDs, limit, (page-1)*limit)
	if err != nil {
		return api.PaginatedEmployeeSchedules{}, err
	}
	defer rows.Close()
	result := make([]api.EmployeeSchedule, 0)
	index := make(map[uuid.UUID]int)
	for rows.Next() {
		var employmentID, employeeID uuid.UUID
		var fullName, employeeNumber, date string
		var revisionID, templateID *uuid.UUID
		var revisionNumber *int64
		var state, timezone, source, shiftName, shiftSymbol, startTime, endTime *string
		var publishedAt *time.Time
		var intervalsJSON []byte
		if err := rows.Scan(&employmentID, &employeeID, &fullName, &employeeNumber, &date, &revisionID, &revisionNumber, &state, &timezone, &publishedAt, &source, &templateID, &shiftName, &shiftSymbol, &startTime, &endTime, &intervalsJSON); err != nil {
			return api.PaginatedEmployeeSchedules{}, err
		}
		status := "missing"
		if state != nil {
			status = "work"
			if *state == "explicit_off" {
				status = "explicit_off"
			}
		}
		intervals := make([]json.RawMessage, 0)
		if len(intervalsJSON) > 0 {
			if err := json.Unmarshal(intervalsJSON, &intervals); err != nil {
				return api.PaginatedEmployeeSchedules{}, err
			}
		}
		zone := timezone
		day := api.EffectiveSchedule{Date: date, RevisionID: revisionID, RevisionNumber: revisionNumber, ScheduleStatus: status, Provisional: false, Timezone: zone, PublishedAt: publishedAt, Intervals: intervals, ShiftID: templateID, Source: "", ShiftName: shiftName, ShiftSymbol: shiftSymbol, StartTime: startTime, EndTime: endTime, Traces: []api.ScheduleTrace{}}
		if source != nil {
			day.Source = *source
		}
		position, ok := index[employmentID]
		if !ok {
			position = len(result)
			index[employmentID] = position
			result = append(result, api.EmployeeSchedule{EmploymentID: employmentID, EmployeeID: employeeID, EmployeeIDNumber: employeeNumber, FullName: fullName, Schedules: make([]api.EffectiveSchedule, 0)})
		}
		result[position].Schedules = append(result[position].Schedules, day)
	}
	if err := rows.Err(); err != nil {
		return api.PaginatedEmployeeSchedules{}, err
	}
	if len(result) > 0 {
		ids := make([]uuid.UUID, 0, len(result))
		for _, employee := range result {
			ids = append(ids, employee.EmploymentID)
		}
		overrides, err := loadBreakWorkedOverrides(ctx, db, ids, start, end)
		if err != nil {
			return api.PaginatedEmployeeSchedules{}, err
		}
		for i := range result {
			for j := range result[i].Schedules {
				key := scheduleDayKey{employmentID: result[i].EmploymentID, date: result[i].Schedules[j].Date}
				result[i].Schedules[j].BreakWorkedOverrides = overrides[key]
			}
		}
	}
	return api.PaginatedEmployeeSchedules{Data: result, Total: total, Page: page, Limit: limit}, nil
}

func (r ScheduleRepository) GetOfficialSchedulesWithCoverage(ctx context.Context, startDate, endDate time.Time, employmentIDs []uuid.UUID, page, limit int, coverage string) (api.PaginatedEmployeeSchedules, error) {
	db, err := requireDB(r.DB, "schedule repository")
	if err != nil {
		return api.PaginatedEmployeeSchedules{}, err
	}
	start, end := startDate.Format("2006-01-02"), endDate.Format("2006-01-02")
	rows, err := db.Query(ctx, `
		WITH eligible AS (
			SELECT emp.id AS employment_id, emp.start_date, emp.end_date
			FROM employment_segments emp
			WHERE emp.deleted_at IS NULL
			  AND emp.start_date <= $2::date
			  AND (emp.end_date IS NULL OR emp.end_date >= $1::date)
			  AND (COALESCE(cardinality($3::uuid[]), 0) = 0 OR emp.id = ANY($3::uuid[]))
		), days AS (
			SELECT e.employment_id, gs.day::date AS business_date
			FROM eligible e CROSS JOIN LATERAL generate_series(GREATEST(e.start_date, $1::date), LEAST(COALESCE(e.end_date, $2::date), $2::date), interval '1 day') gs(day)
		), states AS (
			SELECT d.employment_id, d.business_date, r.state
			FROM days d
			LEFT JOIN schedule_day_revisions r
			  ON r.employment_id = d.employment_id
			 AND r.business_date = d.business_date
			 AND r.state IN ('published', 'explicit_off')
		), coverage AS (
			SELECT employment_id,
				count(*) AS expected_days,
				count(*) FILTER (WHERE state = 'published') AS published_work_days,
				count(*) FILTER (WHERE state = 'explicit_off') AS published_off_days,
				count(*) FILTER (WHERE state IS NULL) AS missing_official_days
			FROM states GROUP BY employment_id
		)
		SELECT employment_id, expected_days, published_work_days, published_off_days, missing_official_days
		FROM coverage
		WHERE ($4 = 'all')
		   OR ($4 = 'missing' AND missing_official_days > 0)
		   OR ($4 = 'complete' AND missing_official_days = 0)
		ORDER BY employment_id`, start, end, employmentIDs, coverage)
	if err != nil {
		return api.PaginatedEmployeeSchedules{}, err
	}
	defer rows.Close()
	ids := make([]uuid.UUID, 0)
	counts := make(map[uuid.UUID]api.ScheduleCoverage)
	for rows.Next() {
		var id uuid.UUID
		var expected, work, off, missing int64
		if err := rows.Scan(&id, &expected, &work, &off, &missing); err != nil {
			return api.PaginatedEmployeeSchedules{}, err
		}
		ids = append(ids, id)
		counts[id] = api.ScheduleCoverage{ExpectedDays: expected, PublishedWorkDays: work, PublishedOffDays: off, MissingOfficialDays: missing, Complete: missing == 0}
	}
	if err := rows.Err(); err != nil {
		return api.PaginatedEmployeeSchedules{}, err
	}
	if len(ids) == 0 {
		return api.PaginatedEmployeeSchedules{Data: []api.EmployeeSchedule{}, Total: 0, Page: normalizedPage(page), Limit: normalizedLimit(limit)}, nil
	}
	result, err := r.GetOfficialSchedules(ctx, startDate, endDate, ids, page, limit)
	if err != nil {
		return api.PaginatedEmployeeSchedules{}, err
	}
	for i := range result.Data {
		result.Data[i].Coverage = counts[result.Data[i].EmploymentID]
	}
	result.Total = int64(len(ids))
	return result, nil
}

func resolveScheduleData(ctx context.Context, db DBTX, startDate, endDate time.Time, employmentIDs []uuid.UUID, page, limit int) (scheduleResolution, int64, error) {
	page, limit = normalizedPage(page), normalizedLimit(limit)
	offset := (page - 1) * limit
	startStr, endStr := startDate.Format("2006-01-02"), endDate.Format("2006-01-02")
	var total int64
	var empRows []employeeRow
	if len(employmentIDs) > 0 {
		if err := db.QueryRow(ctx, `SELECT count(*) FROM employees e JOIN employment_segments emp ON emp.employee_id = e.id WHERE emp.deleted_at IS NULL AND emp.id = ANY($1)`, employmentIDs).Scan(&total); err != nil {
			return scheduleResolution{}, 0, err
		}
		rows, err := db.Query(ctx, `SELECT emp.id, emp.employer_id, emp.department_id, e.full_name, COALESCE(t.employee_number, ''), e.tags, emp.primary_location_id, e.id, emp.start_date::text, emp.end_date::text FROM employees e JOIN employment_segments emp ON emp.employee_id = e.id LEFT JOIN employment_relationships er ON er.id = emp.relationship_id AND er.employee_id = emp.employee_id LEFT JOIN employee_tenures t ON t.id = er.tenure_id AND t.employee_id = e.id AND t.deleted_at IS NULL AND t.start_date <= emp.start_date AND (t.end_date IS NULL OR t.end_date >= emp.start_date) WHERE emp.deleted_at IS NULL AND emp.id = ANY($1) ORDER BY emp.start_date DESC, emp.id ASC LIMIT $2 OFFSET $3`, employmentIDs, limit, offset)
		if err != nil {
			return scheduleResolution{}, 0, err
		}
		empRows, err = scanEmployeeRows(rows)
		rows.Close()
		if err != nil {
			return scheduleResolution{}, 0, err
		}
	} else {
		if err := db.QueryRow(ctx, `SELECT count(*) FROM employees e JOIN employment_segments emp ON emp.employee_id = e.id WHERE emp.deleted_at IS NULL AND emp.start_date <= $1::date AND (emp.end_date IS NULL OR emp.end_date >= $2::date)`, endStr, startStr).Scan(&total); err != nil {
			return scheduleResolution{}, 0, err
		}
		rows, err := db.Query(ctx, `SELECT emp.id, emp.employer_id, emp.department_id, e.full_name, COALESCE(t.employee_number, ''), e.tags, emp.primary_location_id, e.id, emp.start_date::text, emp.end_date::text FROM employees e JOIN employment_segments emp ON emp.employee_id = e.id LEFT JOIN employment_relationships er ON er.id = emp.relationship_id AND er.employee_id = emp.employee_id LEFT JOIN employee_tenures t ON t.id = er.tenure_id AND t.employee_id = e.id AND t.deleted_at IS NULL AND t.start_date <= $1::date AND (t.end_date IS NULL OR t.end_date >= $2::date) WHERE emp.deleted_at IS NULL AND emp.start_date <= $1::date AND (emp.end_date IS NULL OR emp.end_date >= $2::date) ORDER BY emp.start_date DESC, emp.id ASC LIMIT $3 OFFSET $4`, endStr, startStr, limit, offset)
		if err != nil {
			return scheduleResolution{}, 0, err
		}
		empRows, err = scanEmployeeRows(rows)
		rows.Close()
		if err != nil {
			return scheduleResolution{}, 0, err
		}
	}
	if len(empRows) == 0 {
		return scheduleResolution{employees: []resolvedEmployeeSchedule{}, shifts: map[uuid.UUID]shiftTemplateInfo{}}, total, nil
	}
	employmentIDsForLoad := make([]uuid.UUID, len(empRows))
	employeeIDs := make([]uuid.UUID, len(empRows))
	locationIDs := make([]uuid.UUID, 0, len(empRows))
	for i, employee := range empRows {
		employmentIDsForLoad[i], employeeIDs[i] = employee.employmentID, employee.employeeID
		if employee.primaryLocationID != nil {
			locationIDs = append(locationIDs, *employee.primaryLocationID)
		}
	}
	contracts, err := loadContracts(ctx, db, employmentIDsForLoad, startStr, endStr)
	if err != nil {
		return scheduleResolution{}, 0, err
	}
	assignments, err := loadAssignments(ctx, db, employmentIDsForLoad, startStr, endStr)
	if err != nil {
		return scheduleResolution{}, 0, err
	}
	for _, values := range assignments {
		for _, value := range values {
			locationIDs = append(locationIDs, value.hostLocationID)
		}
	}
	locationTimezones, err := loadLocationTimezones(ctx, db, locationIDs)
	if err != nil {
		return scheduleResolution{}, 0, err
	}
	holidays, err := loadHolidays(ctx, db, startStr, endStr)
	if err != nil {
		return scheduleResolution{}, 0, err
	}
	rosters, err := loadShiftRosters(ctx, db, employmentIDsForLoad, startStr, endStr)
	if err != nil {
		return scheduleResolution{}, 0, err
	}
	unifiedRules, err := loadUnifiedScheduleRules(ctx, db, employmentIDsForLoad, startStr, endStr)
	if err != nil {
		return scheduleResolution{}, 0, err
	}
	deptHistory, err := loadDeptHistory(ctx, db, employeeIDs)
	if err != nil {
		return scheduleResolution{}, 0, err
	}
	shifts, err := loadShifts(ctx, db)
	if err != nil {
		return scheduleResolution{}, 0, err
	}
	overrides, err := loadBreakWorkedOverrides(ctx, db, employmentIDsForLoad, startStr, endStr)
	if err != nil {
		return scheduleResolution{}, 0, err
	}
	result := scheduleResolution{employees: make([]resolvedEmployeeSchedule, 0, len(empRows)), shifts: shifts}
	for _, employee := range empRows {
		schedStart, schedEnd := startDate, endDate
		if employee.startDate.After(schedStart) {
			schedStart = employee.startDate
		}
		if employee.endDate != nil && employee.endDate.Before(schedEnd) {
			schedEnd = *employee.endDate
		}
		if schedStart.After(schedEnd) {
			continue
		}
		resolved := resolvedEmployeeSchedule{employmentID: employee.employmentID, employeeID: employee.employeeID, employeeIDNumber: employee.employeeIDNumber, fullName: employee.fullName}
		for current := schedStart; !current.After(schedEnd); current = current.AddDate(0, 0, 1) {
			dateStr := current.Format("2006-01-02")
			var employerID, locationID *uuid.UUID
			for _, value := range contracts[employee.employmentID] {
				if !current.Before(value.startDate) && (value.endDate == nil || !current.After(*value.endDate)) {
					id := value.employerID
					employerID = &id
					break
				}
			}
			if employerID == nil && employee.employerID != uuid.Nil {
				id := employee.employerID
				employerID = &id
			}
			locationID = employee.primaryLocationID
			for _, value := range assignments[employee.employmentID] {
				if !current.Before(value.startDate) && (value.endDate == nil || !current.After(*value.endDate)) {
					id := value.hostLocationID
					locationID = &id
					break
				}
			}
			activeDeptID := resolveEffectiveDepartmentID(current, employee.departmentID, deptHistory[employee.employeeID])
			holiday, isHoliday := holidays[dateStr]
			dayRes := resolveUnifiedScheduleDay(
				employee.employmentID, employee.employeeID, employee.employeeIDNumber, employee.tags,
				current, int(current.Weekday()),
				locationID, employerID, activeDeptID,
				rosters, unifiedRules,
			)
			resolved.days = append(resolved.days, resolvedScheduleDay{
				employmentID:          employee.employmentID,
				date:                  dateStr,
				outcome:               dayRes.outcome,
				shiftIDs:              dayRes.shiftIDs,
				pinnedShiftVersionIDs: dayRes.pinnedShiftVersionIDs,
				breakWorkedOverrides:  overrides[scheduleDayKey{employmentID: employee.employmentID, date: dateStr}],
				source:                dayRes.source,
				ruleID:                dayRes.ruleID,
				ruleVersionID:         dayRes.ruleVersionID,
				patternID:             dayRes.patternID,
				rosterID:              dayRes.rosterID,
				orgContext:            resolvedOrgContext{employerID: employerID, locationID: locationID, departmentID: activeDeptID},
				traces:                dayRes.traces,
				isHoliday:             isHoliday,
				holidayPaid:           holiday.isPaid,
				holidayName:           stringPtr(holiday.name),
				timezone:              resolvedTimezone(locationID, locationTimezones),
			})
		}
		result.employees = append(result.employees, resolved)
	}
	return result, total, nil
}

func normalizedPage(page int) int {
	if page < 1 {
		return 1
	}
	return page
}
func normalizedLimit(limit int) int {
	if limit < 1 {
		return 50
	}
	if limit > api.MaxLimit {
		return api.MaxLimit
	}
	return limit
}
func parseScheduleDate(value string) time.Time {
	parsed, _ := time.Parse("2006-01-02", value)
	return parsed
}
func resolvedTimezone(locationID *uuid.UUID, timezones map[uuid.UUID]string) string {
	if locationID != nil && timezones[*locationID] != "" {
		return timezones[*locationID]
	}
	return "UTC"
}

func loadLocationTimezones(ctx context.Context, db DBTX, locationIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	result := make(map[uuid.UUID]string)
	if len(locationIDs) == 0 {
		return result, nil
	}
	rows, err := db.Query(ctx, `SELECT id, timezone FROM work_locations WHERE id = ANY($1) AND status = 'active'`, locationIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var timezone string
		if err := rows.Scan(&id, &timezone); err != nil {
			return nil, err
		}
		result[id] = timezone
	}
	return result, rows.Err()
}

func resolveEffectiveDepartmentID(date time.Time, fallbackDeptID *uuid.UUID, deptHistory []deptHistoryEntry) *uuid.UUID {
	for _, d := range deptHistory {
		if !date.Before(d.effectiveDate) {
			id := d.departmentID
			return &id
		}
	}
	return fallbackDeptID
}

func resolveUnifiedScheduleDay(
	employmentID, _ uuid.UUID,
	employeeIDNumber string,
	tags []string,
	date time.Time,
	dow int,
	activeLocID, activeEmployerID, activeDeptID *uuid.UUID,
	rosters map[string]rosterAssignment,
	unifiedRules []unifiedScheduleRule,
) resolvedShiftResult {
	dateStr := date.Format("2006-01-02")
	key := employmentID.String() + ":" + dateStr

	// Tier 1: Explicit shift_rosters override (work with 1..N shifts or explicit_off).
	if assignment, exists := rosters[key]; exists {
		traces := []api.ScheduleTrace{{
			RuleName: "Manual Roster",
			Priority: 100,
			Status:   "applied",
			Reason:   new("Directly assigned via roster"),
		}}
		var rosterID *uuid.UUID
		if assignment.id != uuid.Nil {
			id := assignment.id
			rosterID = &id
		}
		if assignment.shiftID == nil {
			return resolvedShiftResult{
				outcome:  "explicit_off",
				source:   "roster",
				shiftIDs: []*uuid.UUID{nil},
				rosterID: rosterID,
				traces:   traces,
			}
		}
		shiftIDs := make([]*uuid.UUID, 0, 1+len(assignment.additionalShifts))
		pinned := make([]*uuid.UUID, 0, 1+len(assignment.additionalShifts))
		shiftIDs = append(shiftIDs, assignment.shiftID)
		pinned = append(pinned, assignment.shiftVersionID)
		for _, extra := range assignment.additionalShifts {
			if extra.TemplateID == uuid.Nil {
				continue
			}
			tid := extra.TemplateID
			shiftIDs = append(shiftIDs, &tid)
			pinned = append(pinned, extra.ShiftVersionID)
		}
		return resolvedShiftResult{
			outcome:               "work",
			source:                "roster",
			shiftIDs:              shiftIDs,
			pinnedShiftVersionIDs: pinned,
			rosterID:              rosterID,
			traces:                traces,
		}
	}

	// Tier 2: Personal rules.
	// Per ADR-020: Personal tier beats Group tier (intentional precedence change vs legacy).
	personalCandidates := make([]unifiedScheduleRule, 0, len(unifiedRules))
	for _, rule := range unifiedRules {
		if rule.scopeTier == "personal" && matchUnifiedRule(&rule, employmentID, date, activeDeptID, employeeIDNumber, tags, activeLocID, activeEmployerID) {
			personalCandidates = append(personalCandidates, rule)
		}
	}

	traces := make([]api.ScheduleTrace, 0)
	if res, matched := evaluateRuleTier(personalCandidates, date, dow, &traces); matched {
		return res
	}

	// Tier 3: Group/Org rules.
	groupCandidates := make([]unifiedScheduleRule, 0, len(unifiedRules))
	for _, rule := range unifiedRules {
		if rule.scopeTier == "group" && matchUnifiedRule(&rule, employmentID, date, activeDeptID, employeeIDNumber, tags, activeLocID, activeEmployerID) {
			groupCandidates = append(groupCandidates, rule)
		}
	}

	if res, matched := evaluateRuleTier(groupCandidates, date, dow, &traces); matched {
		return res
	}

	return resolvedShiftResult{
		outcome:  "missing",
		source:   "none",
		shiftIDs: []*uuid.UUID{nil},
		traces:   traces,
	}
}

type ruleActionOutcome struct {
	kind        string // "work", "explicit_off", "no_match"
	templateIDs []uuid.UUID
}

func evaluateRuleAction(rule *unifiedScheduleRule, date time.Time, dow int) ruleActionOutcome {
	switch rule.actionType {
	case "explicit_off":
		return ruleActionOutcome{kind: "explicit_off"}
	case "fixed_shift":
		if len(rule.templateIDs) == 0 {
			return ruleActionOutcome{kind: "no_match"}
		}
		return ruleActionOutcome{kind: "work", templateIDs: rule.templateIDs}
	case "pattern":
		targetDay := dow
		if rule.patternType == "rotation" {
			anchor := date
			if rule.anchorDate != nil {
				anchor = *rule.anchorDate
			} else if rule.effectiveFrom != nil {
				anchor = *rule.effectiveFrom
			}
			cycleLen := 7
			if rule.cycleLengthDays != nil && *rule.cycleLengthDays > 0 {
				cycleLen = *rule.cycleLengthDays
			}
			targetDay = normalizedCycleDay(calendarDayDifference(date, anchor), cycleLen)
		}
		detail, exists := rule.patternDetails[targetDay]
		if !exists {
			return ruleActionOutcome{kind: "no_match"}
		}
		if detail.explicitOff {
			return ruleActionOutcome{kind: "explicit_off"}
		}
		if len(detail.templateIDs) == 0 {
			return ruleActionOutcome{kind: "no_match"}
		}
		return ruleActionOutcome{kind: "work", templateIDs: detail.templateIDs}
	default:
		return ruleActionOutcome{kind: "no_match"}
	}
}

func ruleTraceID(rule *unifiedScheduleRule) *uuid.UUID {
	if rule.ruleID != uuid.Nil {
		id := rule.ruleID
		return &id
	}
	if rule.patternID != nil && *rule.patternID != uuid.Nil {
		id := *rule.patternID
		return &id
	}
	return nil
}

func evaluateRuleTier(candidates []unifiedScheduleRule, date time.Time, dow int, traces *[]api.ScheduleTrace) (resolvedShiftResult, bool) {
	if len(candidates) == 0 {
		return resolvedShiftResult{}, false
	}
	byPriority := make(map[int][]*unifiedScheduleRule)
	priorities := make([]int, 0, len(candidates))
	for i := range candidates {
		rule := &candidates[i]
		if _, seen := byPriority[rule.priority]; !seen {
			priorities = append(priorities, rule.priority)
		}
		byPriority[rule.priority] = append(byPriority[rule.priority], rule)
	}
	sort.Slice(priorities, func(i, j int) bool { return priorities[i] > priorities[j] })

	type concreteMatch struct {
		rule    *unifiedScheduleRule
		outcome ruleActionOutcome
	}

	for idx, prio := range priorities {
		group := byPriority[prio]
		concrete := make([]concreteMatch, 0, len(group))
		for _, rule := range group {
			outcome := evaluateRuleAction(rule, date, dow)
			if outcome.kind == "no_match" {
				reason := "Rule matched scope but had no schedule detail for business date"
				*traces = append(*traces, api.ScheduleTrace{RuleID: ruleTraceID(rule), RuleName: rule.name, Priority: rule.priority, Status: "no_match", Reason: &reason})
				continue
			}
			concrete = append(concrete, concreteMatch{rule: rule, outcome: outcome})
		}
		if len(concrete) == 0 {
			continue
		}

		// Record lower-priority candidates in this tier as overridden.
		for _, lowerPrio := range priorities[idx+1:] {
			for _, lower := range byPriority[lowerPrio] {
				reason := "Overridden by higher priority rule"
				*traces = append(*traces, api.ScheduleTrace{RuleID: ruleTraceID(lower), RuleName: lower.name, Priority: lower.priority, Status: "overridden", Reason: &reason})
			}
		}

		if len(concrete) > 1 {
			for _, match := range concrete {
				reason := "Conflicts with another matching rule at same priority"
				*traces = append(*traces, api.ScheduleTrace{RuleID: ruleTraceID(match.rule), RuleName: match.rule.name, Priority: match.rule.priority, Status: "conflict", Reason: &reason})
			}
			return resolvedShiftResult{
				outcome:  "conflict",
				source:   "conflict",
				shiftIDs: []*uuid.UUID{nil},
				traces:   *traces,
			}, true
		}

		winner := concrete[0]
		reason := "Highest priority matching rule"
		*traces = append(*traces, api.ScheduleTrace{RuleID: ruleTraceID(winner.rule), RuleName: winner.rule.name, Priority: winner.rule.priority, Status: "applied", Reason: &reason})

		var ruleID *uuid.UUID
		if winner.rule.ruleID != uuid.Nil {
			id := winner.rule.ruleID
			ruleID = &id
		}
		if winner.outcome.kind == "explicit_off" {
			return resolvedShiftResult{
				outcome:       "explicit_off",
				source:        "assignment_rule",
				shiftIDs:      []*uuid.UUID{nil},
				ruleID:        ruleID,
				ruleVersionID: winner.rule.ruleVersionID,
				patternID:     winner.rule.patternID,
				traces:        *traces,
			}, true
		}

		shiftIDs := make([]*uuid.UUID, len(winner.outcome.templateIDs))
		for i := range winner.outcome.templateIDs {
			id := winner.outcome.templateIDs[i]
			shiftIDs[i] = &id
		}
		return resolvedShiftResult{
			outcome:       "work",
			source:        "assignment_rule",
			shiftIDs:      shiftIDs,
			ruleID:        ruleID,
			ruleVersionID: winner.rule.ruleVersionID,
			patternID:     winner.rule.patternID,
			traces:        *traces,
		}, true
	}

	return resolvedShiftResult{}, false
}

func matchUnifiedRule(rule *unifiedScheduleRule, employmentID uuid.UUID, date time.Time, deptID *uuid.UUID, empNumber string, tags []string, locID, employerID *uuid.UUID) bool {
	if rule.effectiveFrom != nil && date.Before(*rule.effectiveFrom) {
		return false
	}
	if rule.effectiveTo != nil && date.After(*rule.effectiveTo) {
		return false
	}
	if rule.scopeTier == "personal" {
		return rule.employmentID != nil && *rule.employmentID == employmentID
	}
	if rule.cond.DepartmentID != nil {
		if deptID == nil || *deptID != *rule.cond.DepartmentID {
			return false
		}
	}
	if len(rule.cond.EmployeeIDNumbers) > 0 {
		matched := false
		for _, num := range rule.cond.EmployeeIDNumbers {
			if num == empNumber {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if len(rule.cond.Tags) > 0 {
		matched := false
		for _, rt := range rule.cond.Tags {
			for _, et := range tags {
				if rt == et {
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
		if !matched {
			return false
		}
	}
	if rule.cond.LocationID != nil {
		if locID == nil || *locID != *rule.cond.LocationID {
			return false
		}
	}
	if rule.cond.EmployerID != nil {
		if employerID == nil || *employerID != *rule.cond.EmployerID {
			return false
		}
	}
	return true
}

func scanEmployeeRows(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]employeeRow, error) {
	empRows := make([]employeeRow, 0)
	for rows.Next() {
		var r employeeRow
		var startStr string
		var endStr *string
		if err := rows.Scan(&r.employmentID, &r.employerID, &r.departmentID, &r.fullName, &r.employeeIDNumber, &r.tags, &r.primaryLocationID, &r.employeeID, &startStr, &endStr); err != nil {
			return nil, err
		}
		if parsed, err := time.Parse("2006-01-02", startStr); err == nil {
			r.startDate = parsed
		}
		if endStr != nil && *endStr != "" {
			if parsed, err := time.Parse("2006-01-02", *endStr); err == nil {
				r.endDate = &parsed
			}
		}
		empRows = append(empRows, r)
	}
	return empRows, rows.Err()
}

func loadContracts(ctx context.Context, db DBTX, empIDs []uuid.UUID, startStr, endStr string) (map[uuid.UUID][]contractEntry, error) {
	rows, err := db.Query(ctx, `SELECT ec.employment_id, emp.employer_id, ec.start_date::text, ec.end_date::text
		FROM employee_contracts ec
		JOIN employment_segments emp ON emp.id = ec.employment_id
		WHERE ec.employment_id = ANY($1) AND ec.status = 'active' AND ec.deleted_at IS NULL
		AND ec.start_date <= $2::date AND (ec.end_date IS NULL OR ec.end_date >= $3::date)
		ORDER BY ec.start_date DESC`, empIDs, endStr, startStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make(map[uuid.UUID][]contractEntry)
	for rows.Next() {
		var empID, employerID uuid.UUID
		var sStr string
		var eStr *string
		if err := rows.Scan(&empID, &employerID, &sStr, &eStr); err != nil {
			return nil, err
		}
		s, _ := time.Parse("2006-01-02", sStr)
		var e *time.Time
		if eStr != nil && *eStr != "" {
			if p, err := time.Parse("2006-01-02", *eStr); err == nil {
				e = &p
			}
		}
		res[empID] = append(res[empID], contractEntry{employerID: employerID, startDate: s, endDate: e})
	}
	return res, rows.Err()
}

func loadAssignments(ctx context.Context, db DBTX, empIDs []uuid.UUID, startStr, endStr string) (map[uuid.UUID][]assignmentEntry, error) {
	rows, err := db.Query(ctx, `SELECT ea.employment_id, ea.host_location_id, ea.start_date::text, ea.end_date::text
		FROM employment_location_assignments ea
		WHERE ea.employment_id = ANY($1) AND ea.status = 'active'
		AND ea.start_date <= $2::date AND (ea.end_date IS NULL OR ea.end_date >= $3::date)
		ORDER BY ea.start_date DESC`, empIDs, endStr, startStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make(map[uuid.UUID][]assignmentEntry)
	for rows.Next() {
		var empID, hostID uuid.UUID
		var sStr string
		var eStr *string
		if err := rows.Scan(&empID, &hostID, &sStr, &eStr); err != nil {
			return nil, err
		}
		s, _ := time.Parse("2006-01-02", sStr)
		var e *time.Time
		if eStr != nil && *eStr != "" {
			if p, err := time.Parse("2006-01-02", *eStr); err == nil {
				e = &p
			}
		}
		res[empID] = append(res[empID], assignmentEntry{hostLocationID: hostID, startDate: s, endDate: e})
	}
	return res, rows.Err()
}

func loadBreakWorkedOverrides(ctx context.Context, db DBTX, employmentIDs []uuid.UUID, startStr, endStr string) (map[scheduleDayKey][]api.ScheduleBreakWorkedOverride, error) {
	rows, err := db.Query(ctx, `SELECT id, employment_id, business_date::text, work_segment_id, start_at, end_at, minutes, status FROM schedule_day_overrides WHERE employment_id = ANY($1) AND business_date BETWEEN $2::date AND $3::date AND override_type = 'break_worked' AND status = 'approved' ORDER BY employment_id, business_date, start_at, id`, employmentIDs, startStr, endStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[scheduleDayKey][]api.ScheduleBreakWorkedOverride)
	for rows.Next() {
		var item api.ScheduleBreakWorkedOverride
		var employmentID uuid.UUID
		var date string
		if err := rows.Scan(&item.ID, &employmentID, &date, &item.SegmentID, &item.Start, &item.End, &item.Minutes, &item.Status); err != nil {
			return nil, err
		}
		key := scheduleDayKey{employmentID: employmentID, date: date}
		result[key] = append(result[key], item)
	}
	return result, rows.Err()
}

func loadHolidays(ctx context.Context, db DBTX, startStr, endStr string) (map[string]holidayEntry, error) {
	rows, err := db.Query(ctx, `SELECT date::text, name, is_paid FROM holidays WHERE date >= $1::date AND date <= $2::date`, startStr, endStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make(map[string]holidayEntry)
	for rows.Next() {
		var dateStr, name string
		var isPaid bool
		if err := rows.Scan(&dateStr, &name, &isPaid); err != nil {
			return nil, err
		}
		res[dateStr] = holidayEntry{name: name, isPaid: isPaid}
	}
	return res, rows.Err()
}

type rosterShiftSlot struct {
	TemplateID     uuid.UUID  `json:"template_id"`
	ShiftVersionID *uuid.UUID `json:"shift_version_id,omitempty"`
}

type rosterAssignment struct {
	id               uuid.UUID
	shiftID          *uuid.UUID
	shiftVersionID   *uuid.UUID
	additionalShifts []rosterShiftSlot
}

func loadShiftRosters(ctx context.Context, db DBTX, empIDs []uuid.UUID, startStr, endStr string) (map[string]rosterAssignment, error) {
	rows, err := db.Query(ctx, `SELECT id, employment_id, template_id, shift_version_id, additional_shifts, date::text FROM shift_rosters WHERE employment_id = ANY($1) AND date >= $2::date AND date <= $3::date`, empIDs, startStr, endStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make(map[string]rosterAssignment)
	for rows.Next() {
		var empID uuid.UUID
		var assignment rosterAssignment
		var additionalRaw []byte
		var dateStr string
		if err := rows.Scan(&assignment.id, &empID, &assignment.shiftID, &assignment.shiftVersionID, &additionalRaw, &dateStr); err != nil {
			return nil, err
		}
		if len(additionalRaw) > 0 {
			_ = json.Unmarshal(additionalRaw, &assignment.additionalShifts)
		}
		res[empID.String()+":"+dateStr] = assignment
	}
	return res, rows.Err()
}

func loadUnifiedScheduleRules(ctx context.Context, db DBTX, empIDs []uuid.UUID, startStr, endStr string) ([]unifiedScheduleRule, error) {
	rows, err := db.Query(ctx, `SELECT r.id, v.id, r.name, r.scope_tier, v.priority,
		v.effective_from::text, v.effective_to::text,
		v.employment_id, v.selector_payload,
		v.action_type, v.pattern_id, v.anchor_date::text, v.action_payload,
		COALESCE(wp.pattern_type, 'weekly'), wp.cycle_length_days
		FROM schedule_assignment_rules r
		JOIN schedule_assignment_rule_versions v ON v.rule_id = r.id
		LEFT JOIN working_patterns wp ON wp.id = v.pattern_id AND wp.deleted_at IS NULL AND wp.is_active = true
		WHERE r.is_active = true
		  AND r.archived_at IS NULL
		  AND v.status = 'active'
		  AND v.effective_from <= $2::date
		  AND (v.effective_to IS NULL OR v.effective_to >= $3::date)
		  AND (v.selector_type = 'group_filter' OR v.employment_id = ANY($1))
		ORDER BY v.priority DESC, r.created_at ASC, v.version_number DESC`, empIDs, endStr, startStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules := make([]unifiedScheduleRule, 0)
	patternIDSet := make(map[uuid.UUID]struct{})
	for rows.Next() {
		var ruleID, versionID uuid.UUID
		var name, scopeTier, effFromStr, actionType, patternType string
		var effToStr, anchorStr *string
		var priority int
		var empID, patternID *uuid.UUID
		var selectorRaw, actionRaw []byte
		var cycleLen *int
		if err := rows.Scan(&ruleID, &versionID, &name, &scopeTier, &priority, &effFromStr, &effToStr, &empID, &selectorRaw, &actionType, &patternID, &anchorStr, &actionRaw, &patternType, &cycleLen); err != nil {
			return nil, err
		}
		var cond api.AssignmentRuleConditions
		if len(selectorRaw) > 0 {
			_ = json.Unmarshal(selectorRaw, &cond)
		}
		var actionPayload struct {
			TemplateIDs []uuid.UUID `json:"template_ids"`
		}
		if len(actionRaw) > 0 {
			_ = json.Unmarshal(actionRaw, &actionPayload)
		}
		var effFrom, effTo, anchor *time.Time
		if parsed, parseErr := time.Parse("2006-01-02", effFromStr); parseErr == nil {
			effFrom = &parsed
		}
		if effToStr != nil && *effToStr != "" {
			if parsed, parseErr := time.Parse("2006-01-02", *effToStr); parseErr == nil {
				effTo = &parsed
			}
		}
		if anchorStr != nil && *anchorStr != "" {
			if parsed, parseErr := time.Parse("2006-01-02", *anchorStr); parseErr == nil {
				anchor = &parsed
			}
		}
		if patternID != nil {
			patternIDSet[*patternID] = struct{}{}
		}
		vid := versionID
		rules = append(rules, unifiedScheduleRule{
			ruleID:          ruleID,
			ruleVersionID:   &vid,
			name:            name,
			scopeTier:       scopeTier,
			priority:        priority,
			effectiveFrom:   effFrom,
			effectiveTo:     effTo,
			employmentID:    empID,
			cond:            cond,
			actionType:      actionType,
			templateIDs:     actionPayload.TemplateIDs,
			patternID:       patternID,
			anchorDate:      anchor,
			patternType:     patternType,
			cycleLengthDays: cycleLen,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(patternIDSet) == 0 {
		return rules, nil
	}
	patternIDs := make([]uuid.UUID, 0, len(patternIDSet))
	for pid := range patternIDSet {
		patternIDs = append(patternIDs, pid)
	}
	detailsByPattern, err := loadPatternDetailsMap(ctx, db, patternIDs)
	if err != nil {
		return nil, err
	}
	for i := range rules {
		if rules[i].patternID != nil {
			rules[i].patternDetails = detailsByPattern[*rules[i].patternID]
		}
	}
	return rules, nil
}

func loadPatternDetailsMap(ctx context.Context, db DBTX, patternIDs []uuid.UUID) (map[uuid.UUID]map[int]patternDayDetail, error) {
	rows, err := db.Query(ctx, `SELECT wpd.pattern_id, wpd.schedule_day, wpd.template_id, wpd.day_outcome
		FROM working_pattern_details wpd
		JOIN working_patterns wp ON wp.id = wpd.pattern_id
		WHERE wpd.pattern_id = ANY($1) AND wp.deleted_at IS NULL AND wp.is_active = true
		ORDER BY wpd.pattern_id, wpd.schedule_day ASC, wpd.sort_order ASC, wpd.id ASC`, patternIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[uuid.UUID]map[int]patternDayDetail, len(patternIDs))
	for rows.Next() {
		var patternID uuid.UUID
		var scheduleDay int
		var templateID *uuid.UUID
		var dayOutcome string
		if err := rows.Scan(&patternID, &scheduleDay, &templateID, &dayOutcome); err != nil {
			return nil, err
		}
		byDay := result[patternID]
		if byDay == nil {
			byDay = make(map[int]patternDayDetail)
			result[patternID] = byDay
		}
		detail := byDay[scheduleDay]
		if dayOutcome == "explicit_off" || templateID == nil {
			if len(detail.templateIDs) == 0 {
				detail.explicitOff = true
			}
		} else {
			detail.explicitOff = false
			detail.templateIDs = append(detail.templateIDs, *templateID)
		}
		byDay[scheduleDay] = detail
	}
	return result, rows.Err()
}

func loadDeptHistory(ctx context.Context, db DBTX, employeeIDs []uuid.UUID) (map[uuid.UUID][]deptHistoryEntry, error) {
	rows, err := db.Query(ctx, `SELECT employee_id, department_id, start_date::text
		FROM employment_segments
		WHERE employee_id = ANY($1) AND deleted_at IS NULL AND department_id IS NOT NULL
		ORDER BY start_date DESC, id DESC`, employeeIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make(map[uuid.UUID][]deptHistoryEntry)
	for rows.Next() {
		var empID, deptID uuid.UUID
		var effStr string
		if err := rows.Scan(&empID, &deptID, &effStr); err != nil {
			return nil, err
		}
		eff, err := time.Parse("2006-01-02", effStr)
		if err != nil {
			return nil, err
		}
		res[empID] = append(res[empID], deptHistoryEntry{departmentID: deptID, effectiveDate: eff})
	}
	return res, rows.Err()
}

func loadShifts(ctx context.Context, db DBTX) (map[uuid.UUID]shiftTemplateInfo, error) {
	rows, err := db.Query(ctx, `SELECT st.id, st.name, sv.id, sv.report_symbol, sv.effective_from, sv.effective_to,
		sdi.sort_order, sdi.start_time::text, sdi.end_time::text, sdi.break_duration_minutes, sdi.break_start::text, sdi.break_end::text, sdi.break_punch_mode,
				COALESCE(sdi.start_day_offset, 0), COALESCE(sdi.end_day_offset, 0), sdi.start_utc_offset_minutes, sdi.end_utc_offset_minutes
		FROM shift_templates st
		LEFT JOIN shift_versions sv ON sv.template_id = st.id
		LEFT JOIN shift_default_intervals sdi ON sdi.version_id = sv.id
		ORDER BY st.id, sv.effective_from, sv.id, sdi.sort_order`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make(map[uuid.UUID]shiftTemplateInfo)
	for rows.Next() {
		var templateID uuid.UUID
		var info shiftTemplateInfo
		var versionID *uuid.UUID
		var reportSymbol *string
		var effectiveFrom, effectiveTo *time.Time
		var sortOrder *int
		var interval shiftIntervalInfo
		if err := rows.Scan(&templateID, &info.name, &versionID, &reportSymbol, &effectiveFrom, &effectiveTo,
			&sortOrder, &interval.startTime, &interval.endTime, &interval.breakDurationMinutes, &interval.breakStart, &interval.breakEnd,
			&interval.breakPunchMode, &interval.startDayOffset, &interval.endDayOffset, &interval.startUTCOffsetMinutes, &interval.endUTCOffsetMinutes); err != nil {
			return nil, err
		}
		current := res[templateID]
		current.name = info.name
		if versionID != nil && effectiveFrom != nil {
			if len(current.versions) == 0 || current.versions[len(current.versions)-1].id != *versionID {
				current.versions = append(current.versions, shiftVersionInfo{id: *versionID, reportSymbol: reportSymbol, effectiveFrom: *effectiveFrom, effectiveTo: effectiveTo})
			}
			if sortOrder != nil {
				interval.sortOrder = *sortOrder
				current.versions[len(current.versions)-1].intervals = append(current.versions[len(current.versions)-1].intervals, interval)
			}
		}
		res[templateID] = current
	}
	return res, rows.Err()
}
