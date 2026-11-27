package repository

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

func TestXLSXBytesSyncProducesValidEscapedWorkbook(t *testing.T) {
	data, filename, err := encodeReportRowsSync([]map[string]any{{"name": `A & <B>`, "minutes": 480}}, "daily")
	if err != nil {
		t.Fatalf("unexpected encoding error: %v", err)
	}
	if filename != "attendance-daily.xlsx" {
		t.Fatalf("unexpected filename: %q", filename)
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("invalid xlsx zip: %v", err)
	}
	var sheet []byte
	for _, file := range reader.File {
		if file.Name == "xl/worksheets/sheet1.xml" {
			body, readErr := file.Open()
			if readErr != nil {
				t.Fatal(readErr)
			}
			sheet, readErr = io.ReadAll(body)
			_ = body.Close()
			if readErr != nil {
				t.Fatal(readErr)
			}
		}
	}
	if !bytes.Contains(sheet, []byte("A &amp; &lt;B&gt;")) {
		t.Fatalf("sheet did not escape XML value: %s", sheet)
	}
}

func TestReportRepository_RequiresDatabase(t *testing.T) {
	repo := ReportRepository{}
	if _, err := repo.GetAttendanceReport(context.Background(), api.AttendanceReportFilter{}); err == nil {
		t.Fatal("expected error when database is not configured")
	}
	if _, err := repo.GetNoShowReport(context.Background(), api.NoShowReportFilter{}); err == nil {
		t.Fatal("expected error when database is not configured")
	}
	if _, err := repo.ResolveBehalfEmployeeIDs(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error when database is not configured")
	}
}

func TestReportRepository_GetAttendanceReportEmploymentNotFound(t *testing.T) {
	employmentID := uuid.New()
	db := &fakeDBTX{
		queryRowFn: func(ctx context.Context, sql string, args ...any) pgx.Row {
			return fakeRow{
				scanFn: func(dest ...any) error {
					*(dest[0].(*bool)) = false
					return nil
				},
			}
		},
	}

	repo := ReportRepository{DB: db}
	_, err := repo.GetAttendanceReport(context.Background(), api.AttendanceReportFilter{
		EmploymentID: &employmentID,
		Page:         1,
		Limit:        10,
	})
	if err == nil {
		t.Fatal("expected missing employment error")
	}
}

func TestReportRepository_GetAttendanceReportSummaryGroupsByEmployment(t *testing.T) {
	var dataQuery string
	db := &fakeDBTX{
		queryRowFn: func(_ context.Context, _ string, _ ...any) pgx.Row {
			return fakeRow{scanFn: func(dest ...any) error { *(dest[0].(*int64)) = 0; return nil }}
		},
		queryFn: func(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
			dataQuery = query
			return &fakeRows{}, nil
		},
	}

	_, err := (ReportRepository{DB: db}).GetAttendanceReport(context.Background(), api.AttendanceReportFilter{
		StartDate: "2026-01-01", EndDate: "2026-01-31", ReportType: "summary", Page: 1, Limit: 20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(dataQuery, "GROUP BY emp.id, e.id") || strings.Contains(dataQuery, "config_entries") {
		t.Fatalf("summary query must group by employment without legacy config_entries: %s", dataQuery)
	}
}

func TestReportRepository_GetAttendanceReportAppliesEmployeeStatus(t *testing.T) {
	for _, reportType := range []string{"summary", "daily"} {
		t.Run(reportType, func(t *testing.T) {
			var dataQuery string
			var dataArgs []any
			db := &fakeDBTX{
				queryRowFn: func(_ context.Context, _ string, _ ...any) pgx.Row {
					return fakeRow{scanFn: func(dest ...any) error {
						*(dest[0].(*int64)) = 0
						return nil
					}}
				},
				queryFn: func(_ context.Context, query string, args ...any) (pgx.Rows, error) {
					dataQuery = query
					dataArgs = args
					return &fakeRows{}, nil
				},
			}

			status := "terminated"
			_, err := (ReportRepository{DB: db}).GetAttendanceReport(context.Background(), api.AttendanceReportFilter{
				StartDate: "2026-01-01", EndDate: "2026-01-31", ReportType: reportType, Page: 1, Limit: 20,
				EmployeeStatus: &status,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(dataQuery, "emp.status = $3") {
				t.Fatalf("%s query must filter employment status: %s", reportType, dataQuery)
			}
			if len(dataArgs) < 3 || dataArgs[2] != status {
				t.Fatalf("%s query must pass employee status as third argument, got %v", reportType, dataArgs)
			}
		})
	}
}

func TestReportRepository_GetAttendanceReportDailyMapsOTClaimStatus(t *testing.T) {
	employmentID, employeeID := uuid.New(), uuid.New()
	statuses := []string{"none", "pending_employee", "pending_manager", "approved", "rejected"}
	rows := make([][]any, 0, len(statuses))
	for _, status := range statuses {
		rows = append(rows, []any{
			"2026-01-01", employmentID, employeeID, "Alice", "EMP01",
			"", "", "", "", "",
			480, 0, 0, 0, 480, 480, false, nil, 480, 0, status,
		})
	}

	var dataQuery string
	db := &fakeDBTX{
		queryRowFn: func(_ context.Context, query string, _ ...any) pgx.Row {
			return fakeRow{scanFn: func(dest ...any) error {
				*(dest[0].(*int64)) = int64(len(rows))
				return nil
			}}
		},
		queryFn: func(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
			if strings.Contains(query, "work_policy_memberships") {
				return &fakeRows{}, nil
			}
			dataQuery = query
			return &fakeRows{rows: rows}, nil
		},
	}

	response, err := (ReportRepository{DB: db}).GetAttendanceReport(context.Background(), api.AttendanceReportFilter{
		StartDate: "2026-01-01", EndDate: "2026-01-31", ReportType: "daily", Page: 1, Limit: 20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(dataQuery, "COALESCE(ads.ot_status::text, 'none')") {
		t.Fatalf("daily query must normalize missing status to none: %s", dataQuery)
	}
	if strings.Contains(dataQuery, "OR (te.segment_id IS NOT NULL AND te_ws.date = ads.date") || !strings.Contains(dataQuery, "te_ws.schedule_revision_id = os.revision_id") || !strings.Contains(dataQuery, "te.segment_id IS NULL AND") {
		t.Fatal("daily report must use official segments while retaining unscheduled punches")
	}

	var got []api.DailyAttendanceRow
	if err := json.Unmarshal(response.Data, &got); err != nil {
		t.Fatalf("failed to decode daily rows: %v", err)
	}
	if len(got) != len(statuses) {
		t.Fatalf("expected %d daily rows, got %d", len(statuses), len(got))
	}
	for i, status := range statuses {
		if got[i].OTClaimStatus != status {
			t.Errorf("row %d: expected OT claim status %q, got %q", i, status, got[i].OTClaimStatus)
		}
	}
}

func TestReportRepository_GetAttendanceReportDailyUsesEffectiveWorkCreditPolicy(t *testing.T) {
	employmentID, employeeID, relID := uuid.New(), uuid.New(), uuid.New()
	var resolverQuery string
	db := &fakeDBTX{
		queryRowFn: func(_ context.Context, _ string, _ ...any) pgx.Row {
			return fakeRow{scanFn: func(dest ...any) error { *(dest[0].(*int64)) = 1; return nil }}
		},
		queryFn: func(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
			if strings.Contains(query, "work_policy_memberships") {
				resolverQuery = query
				return &resolvedPolicyCustomRows{empID: employmentID, relID: relID, minutesPerCredit: 450}, nil
			}
			return &reportRows{rows: [][]any{{
				"2026-01-01", employmentID, employeeID, "Employee", "EMP01",
				nil, nil, nil, nil, nil,
				480, 0, 0, 0, 480, 480, false, nil, 480, 0, "approved",
			}}}, nil
		},
	}
	response, err := (ReportRepository{DB: db}).GetAttendanceReport(context.Background(), api.AttendanceReportFilter{
		StartDate: "2026-01-01", EndDate: "2026-01-31", ReportType: "daily", Page: 1, Limit: 20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(resolverQuery, "v.status = 'published'") {
		t.Fatalf("daily report must resolve published work policy via WorkPolicyResolver: %s", resolverQuery)
	}
	var rows []api.DailyAttendanceRow
	if err := json.Unmarshal(response.Data, &rows); err != nil {
		t.Fatalf("failed to decode daily rows: %v", err)
	}
	if len(rows) != 1 || rows[0].StandardCredits != 1.07 {
		t.Fatalf("expected 1.07 policy credits, got %+v", rows)
	}
}

func TestReportRepository_GetAttendanceReportDailyUsesEffectiveHoursForUnits(t *testing.T) {
	employmentID, employeeID, relID := uuid.New(), uuid.New(), uuid.New()
	db := &fakeDBTX{
		queryRowFn: func(_ context.Context, _ string, _ ...any) pgx.Row {
			return fakeRow{scanFn: func(dest ...any) error {
				*(dest[0].(*int64)) = 1
				return nil
			}}
		},
		queryFn: func(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
			if strings.Contains(query, "work_policy_memberships") {
				return &resolvedPolicyCustomRows{empID: employmentID, relID: relID, minutesPerCredit: 360}, nil
			}
			return &reportRows{rows: [][]any{{
				"2026-01-01", employmentID, employeeID, "Employee", "EMP01",
				nil, nil, nil, nil, nil,
				480, 0, 0, 0, 480, 480, false, nil, 480, 60, "approved",
			}}}, nil
		},
	}

	response, err := (ReportRepository{DB: db}).GetAttendanceReport(context.Background(), api.AttendanceReportFilter{
		StartDate: "2026-01-01", EndDate: "2026-01-31", ReportType: "daily", Page: 1, Limit: 20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var rows []api.DailyAttendanceRow
	if err := json.Unmarshal(response.Data, &rows); err != nil {
		t.Fatalf("failed to decode daily rows: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected one daily row, got %d", len(rows))
	}
	if rows[0].StdWorkUnits != 1.33 || rows[0].OTWorkUnits != 0.17 {
		t.Fatalf("expected 6-hour denominator units 1.33 and 0.17, got %.2f and %.2f", rows[0].StdWorkUnits, rows[0].OTWorkUnits)
	}
}

func TestReportRepository_GetNoShowReportUsesLatestOfficialRevision(t *testing.T) {
	var countQuery, dataQuery string
	db := &fakeDBTX{
		queryRowFn: func(_ context.Context, query string, _ ...any) pgx.Row {
			countQuery = query
			return fakeRow{scanFn: func(dest ...any) error {
				*(dest[0].(*int64)) = 0
				return nil
			}}
		},
		queryFn: func(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
			dataQuery = query
			return &fakeRows{}, nil
		},
	}

	response, err := (ReportRepository{DB: db}).GetNoShowReport(context.Background(), api.NoShowReportFilter{
		Date: "2026-01-01", Page: 1, Limit: 20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if response.Total != 0 {
		t.Fatalf("expected empty result, got total %d", response.Total)
	}
	for name, query := range map[string]string{"count": countQuery, "data": dataQuery} {
		if !strings.Contains(query, "latest_official_revisions") || !strings.Contains(query, "DISTINCT ON (employment_id, business_date)") || !strings.Contains(query, "revision_number DESC") {
			t.Fatalf("%s query must select latest official revision: %s", name, query)
		}
		if !strings.Contains(query, "schedule_day_revisions") || !strings.Contains(query, "work_segments") {
			t.Fatalf("%s query must use official schedule tables: %s", name, query)
		}
		if strings.Contains(query, "shift_rosters") || strings.Contains(query, "09:00:00") || strings.Contains(query, "17:00:00") {
			t.Fatalf("%s query must not synthesize roster hours: %s", name, query)
		}
		if !strings.Contains(query, "explicit_off") {
			t.Fatalf("%s query must exclude explicit off: %s", name, query)
		}
	}
}

type reportRows struct {
	rows [][]any
	idx  int
}

func (r *reportRows) Close()                                       {}
func (r *reportRows) Err() error                                   { return nil }
func (r *reportRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (r *reportRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (r *reportRows) Values() ([]any, error)                       { return nil, nil }
func (r *reportRows) RawValues() [][]byte                          { return nil }
func (r *reportRows) Conn() *pgx.Conn                              { return nil }
func (r *reportRows) Next() bool {
	if r.idx >= len(r.rows) {
		return false
	}
	r.idx++
	return true
}
func (r *reportRows) Scan(dest ...any) error {
	row := r.rows[r.idx-1]
	for i, value := range row {
		switch target := dest[i].(type) {
		case **uuid.UUID:
			if value == nil {
				*target = nil
				continue
			}
			id := value.(uuid.UUID)
			*target = &id
		case *uuid.UUID:
			*target = value.(uuid.UUID)
		case **string:
			if value == nil {
				*target = nil
				continue
			}
			text := value.(string)
			*target = &text
		case *string:
			*target = value.(string)
		case *int:
			*target = value.(int)
		case *float64:
			*target = value.(float64)
		}
	}
	return nil
}

func TestReportRepository_GetNoShowReportClassifiesMissingCoverage(t *testing.T) {
	employmentID, employeeID, revisionID := uuid.New(), uuid.New(), uuid.New()
	db := &fakeDBTX{
		queryRowFn: func(_ context.Context, _ string, _ ...any) pgx.Row {
			return fakeRow{scanFn: func(dest ...any) error {
				*(dest[0].(*int64)) = 2
				return nil
			}}
		},
		queryFn: func(_ context.Context, _ string, _ ...any) (pgx.Rows, error) {
			return &reportRows{rows: [][]any{
				{nil, employmentID, employeeID, "Missing", "EMP-M", nil, nil, nil, "2026-01-01", nil},
				{revisionID, employmentID, employeeID, "Absent", "EMP-A", "Day", "08:00:00", "17:00:00", "2026-01-01", "published"},
			}}, nil
		},
	}

	response, err := (ReportRepository{DB: db}).GetNoShowReport(context.Background(), api.NoShowReportFilter{
		Date: "2026-01-01", Page: 1, Limit: 20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var rows []api.NoShowReportRow
	if err := json.Unmarshal(response.Data, &rows); err != nil {
		t.Fatalf("failed to decode no-show rows: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected two rows, got %d", len(rows))
	}
	if rows[0].Status != "absent" || rows[0].RecordingIssue != "missing_schedule" {
		t.Fatalf("missing schedule must preserve absent status and report missing coverage: %+v", rows[0])
	}
	if rows[1].Status != "absent" || rows[1].RecordingIssue != "missing_punch_in" {
		t.Fatalf("published schedule must preserve absent compatibility: %+v", rows[1])
	}
}

func TestReportRepository_GetNoShowReportAggregatesOfficialIntervals(t *testing.T) {
	var dataQuery string
	db := &fakeDBTX{
		queryRowFn: func(_ context.Context, _ string, _ ...any) pgx.Row {
			return fakeRow{scanFn: func(dest ...any) error {
				*(dest[0].(*int64)) = 0
				return nil
			}}
		},
		queryFn: func(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
			dataQuery = query
			return &fakeRows{}, nil
		},
	}

	_, err := (ReportRepository{DB: db}).GetNoShowReport(context.Background(), api.NoShowReportFilter{
		Date: "2026-01-01", Page: 1, Limit: 20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(dataQuery, "GROUP BY sdr.id, sdr.employment_id, sdr.business_date, sdr.state") {
		t.Fatalf("official intervals must be collapsed per revision: %s", dataQuery)
	}
	if !strings.Contains(dataQuery, "NOT EXISTS (SELECT 1 FROM time_entries") {
		t.Fatalf("no-show query must check punches without interval multiplication: %s", dataQuery)
	}
}

func TestReportRepository_HistoricalNumbersUseEffectiveTenureWithoutProjectionFallback(t *testing.T) {
	cases := []struct {
		name       string
		invoke     func(*ReportRepository) error
		dataMarker string
	}{
		{
			name: "daily",
			invoke: func(repo *ReportRepository) error {
				_, err := repo.GetAttendanceReport(context.Background(), api.AttendanceReportFilter{
					ReportType: "daily", StartDate: "2026-01-01", EndDate: "2026-01-31", Page: 1, Limit: 10,
				})
				return err
			},
			dataMarker: "ads.date",
		},
		{
			name: "summary",
			invoke: func(repo *ReportRepository) error {
				_, err := repo.GetAttendanceReport(context.Background(), api.AttendanceReportFilter{
					ReportType: "summary", StartDate: "2026-01-01", EndDate: "2026-01-31", Page: 1, Limit: 10,
				})
				return err
			},
			dataMarker: "$1::date",
		},
		{
			name: "no-show",
			invoke: func(repo *ReportRepository) error {
				_, err := repo.GetNoShowReport(context.Background(), api.NoShowReportFilter{
					Date: "2026-01-01", Page: 1, Limit: 10,
				})
				return err
			},
			dataMarker: "$1::date",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var dataQuery string
			db := &fakeDBTX{
				queryRowFn: func(_ context.Context, _ string, _ ...any) pgx.Row {
					return fakeRow{scanFn: func(dest ...any) error {
						*(dest[0].(*int64)) = 0
						return nil
					}}
				},
				queryFn: func(_ context.Context, query string, _ ...any) (pgx.Rows, error) {
					dataQuery = query
					return &fakeRows{}, nil
				},
			}
			if err := tc.invoke(&ReportRepository{DB: db}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, fragment := range []string{
				"LEFT JOIN employment_relationships er ON er.id = emp.relationship_id",
				"LEFT JOIN employee_tenures t ON t.id = er.tenure_id",
				"COALESCE(t.employee_number, '')",
				tc.dataMarker,
			} {
				if !strings.Contains(dataQuery, fragment) {
					t.Fatalf("historical number query missing %q: %s", fragment, dataQuery)
				}
			}
			if !strings.Contains(dataQuery, "t.start_date <=") || !strings.Contains(dataQuery, "t.end_date") {
				t.Fatalf("historical number query must be date-effective: %s", dataQuery)
			}
		})
	}
}

func TestReportRepository_ResolveBehalfEmployeeIDs(t *testing.T) {
	userID := uuid.New()
	employeeID := uuid.New()
	var capturedSQL string
	var capturedArgs []any

	db := &fakeDBTX{
		queryFn: func(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
			capturedSQL = sql
			capturedArgs = args
			return &fakeRows{rows: [][]any{{employeeID}}}, nil
		},
	}

	repo := ReportRepository{DB: db}
	ids, err := repo.ResolveBehalfEmployeeIDs(context.Background(), userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ids) != 1 || ids[0] != employeeID {
		t.Fatalf("unexpected employee ids: %v", ids)
	}
	if len(capturedArgs) != 1 || capturedArgs[0] != userID {
		t.Fatalf("expected only the assignee user argument, got %v", capturedArgs)
	}
	if capturedSQL == "" {
		t.Error("expected sql to be executed")
	}
}
