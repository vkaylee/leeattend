package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestHorizonCoversTodayThroughNextCalendarMonth(t *testing.T) {
	start, end := horizon(time.Date(2026, 12, 15, 10, 30, 0, 0, time.FixedZone("test", 7*60*60)))
	if got := start.Format("2006-01-02"); got != "2026-12-15" {
		t.Fatalf("start = %s", got)
	}
	if got := end.Format("2006-01-02"); got != "2027-01-31" {
		t.Fatalf("end = %s", got)
	}
}

func TestScheduleOfficeLocalHorizonAtMonthBoundary(t *testing.T) {
	now := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC) // Kiritimati: Feb 1 02:00; Honolulu: Jan 31 02:00.
	start, end := horizon(now)
	if start.Format("2006-01-02") != "2026-01-31" || end.Format("2006-01-02") != "2026-03-31" {
		t.Fatalf("broad horizon = %s..%s, want 2026-01-31..2026-03-31", start.Format("2006-01-02"), end.Format("2006-01-02"))
	}
	for _, tc := range []struct {
		date, zone string
		want       bool
	}{
		{"2026-02-01", "Pacific/Kiritimati", false},
		{"2026-02-02", "Pacific/Kiritimati", true},
		{"2026-03-31", "Pacific/Kiritimati", true},
		{"2026-04-01", "Pacific/Kiritimati", false},
		{"2026-02-01", "Pacific/Honolulu", true},
		{"2026-02-28", "Pacific/Honolulu", true},
		{"2026-03-01", "Pacific/Honolulu", false},
	} {
		got, err := isWithinLocalFutureHorizon(tc.date, tc.zone, now)
		if err != nil || got != tc.want {
			t.Errorf("%s %s: got %v err=%v, want %v", tc.date, tc.zone, got, err, tc.want)
		}
	}
}

func TestUnsupportedScheduleOfficePolicySourceFailsClosed(t *testing.T) {
	_, err := (UnsupportedScheduleOfficePolicySource{}).ApprovedEmployers(context.Background(), nil, time.Now())
	if !errors.Is(err, ErrScheduleOfficePolicyUnavailable) {
		t.Fatalf("expected typed unavailable error, got %v", err)
	}
}

func TestApprovedScheduleOfficePolicySourceMapsMissingSchema(t *testing.T) {
	db := &fakeDBTX{queryFn: func(context.Context, string, ...any) (pgx.Rows, error) {
		return nil, errors.New(`relation "schedule_office_policies" does not exist`)
	}}
	_, err := (ApprovedScheduleOfficePolicySource{}).ApprovedEmployers(context.Background(), db, time.Now())
	if !errors.Is(err, ErrScheduleOfficePolicyUnavailable) {
		t.Fatalf("expected typed unavailable error, got %v", err)
	}
}

func TestValidateScheduleOfficeEventRejectsNonOfficeAndMalformedDate(t *testing.T) {
	event := ScheduleOfficeCoverageEvent{ApprovalInstanceID: uuid.New(), EmployerID: uuid.New(), EmploymentID: uuid.New(), BusinessDate: "2026-02-30", Mode: "office"}
	if err := validateScheduleOfficeEvent(event); err == nil {
		t.Fatal("expected invalid date error")
	}
	event.BusinessDate = "2026-02-01"
	event.Mode = "rotating"
	if err := validateScheduleOfficeEvent(event); err == nil {
		t.Fatal("expected non-office error")
	}
}
