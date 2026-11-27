package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/vkaylee/leeattend/apiserver/internal/service"
)

var (
	ErrScheduleOfficePublisherUnavailable = errors.New("schedule office publisher is unavailable")
	ErrScheduleOfficeNotFutureDate        = errors.New("schedule office auto-publication only permits strictly future local dates")
)

type ScheduleOfficeCoverageCandidate struct {
	ApprovalInstanceID uuid.UUID
	EmployerID         uuid.UUID
	EmploymentID       uuid.UUID
	BusinessDate       string
	Mode               string
}

type ScheduleOfficeCoverageSource interface {
	ApprovedEmployers(context.Context, DBTX, time.Time) ([]uuid.UUID, error)
	Coverage(context.Context, DBTX, uuid.UUID, time.Time, time.Time) ([]ScheduleOfficeCoverageCandidate, error)
}

type ScheduleOfficeProducer struct {
	DB     DBTX
	Source ScheduleOfficeCoverageSource
	Shadow func(context.Context, uuid.UUID, time.Time, time.Time) (ScheduleShadowRunResult, error)
	Now    func() time.Time
	Logger *slog.Logger
}

func (p ScheduleOfficeProducer) logWarn(msg string, args ...any) {
	if p.Logger != nil {
		p.Logger.Warn(msg, args...)
	}
}

func (p ScheduleOfficeProducer) Scan(ctx context.Context) (int, error) {
	if p.DB == nil || p.Source == nil {
		return 0, ErrScheduleOfficePolicyUnavailable
	}
	now := time.Now().UTC()
	if p.Now != nil {
		now = p.Now().UTC()
	}
	employers, err := p.Source.ApprovedEmployers(ctx, p.DB, now)
	if err != nil {
		return 0, err
	}
	created := 0
	var errs []error
	for _, employerID := range employers {
		if p.Shadow != nil {
			shadowStart := now.AddDate(0, 0, -1)
			shadowEnd := now.AddDate(0, 1, 0)
			if _, err := p.Shadow(ctx, employerID, shadowStart, shadowEnd); err != nil {
				p.logWarn("schedule office shadow comparison failed; continuing enqueue", "employer_id", employerID, "error", err)
				errs = append(errs, fmt.Errorf("employer %s shadow: %w", employerID, err))
			}
		}
		count, err := p.scanEmployer(ctx, employerID, now)
		if err != nil {
			p.logWarn("schedule office employer scan failed; continuing remaining employers", "employer_id", employerID, "error", err)
			errs = append(errs, fmt.Errorf("employer %s scan: %w", employerID, err))
			continue
		}
		created += count
	}
	return created, errors.Join(errs...)
}

func (p ScheduleOfficeProducer) scanEmployer(ctx context.Context, employerID uuid.UUID, now time.Time) (int, error) {
	beginner, ok := p.DB.(TxBeginner)
	if !ok {
		return 0, errors.New("schedule office producer database does not support transactions")
	}
	created := 0
	err := service.WithTx(ctx, beginner, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('schedule-office-producer:' || $1::text, 0))`, employerID); err != nil {
			return err
		}
		start, end := horizon(now)
		candidates, err := p.Source.Coverage(ctx, tx, employerID, start, end)
		if err != nil {
			return err
		}
		for _, candidate := range candidates {
			if candidate.EmployerID != employerID {
				return fmt.Errorf("schedule office candidate employer mismatch: %w", ErrScheduleOfficePolicyUnavailable)
			}
			inserted, err := EnqueueScheduleOfficeCoverageRefresh(ctx, tx, ScheduleOfficeCoverageEvent(candidate))
			if err != nil {
				return err
			}
			if inserted {
				created++
			}
		}
		return nil
	})
	return created, err
}

// horizon returns the broad UTC candidate window spanning all valid IANA timezones
// (UTC-12 through UTC+14): starting at UTC today and ending at the end of the next
// calendar month in UTC+14 (so positive-offset month-end transitions include the
// new next month). Per-employment local date filtering enforces
// local_today(tz) < business_date <= end_of_next_month(local_today(tz)).
func horizon(now time.Time) (time.Time, time.Time) {
	utc := now.UTC()
	start := time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
	farEast := utc.Add(14 * time.Hour)
	end := time.Date(farEast.Year(), farEast.Month()+2, 0, 0, 0, 0, 0, time.UTC)
	return start, end
}

func isWithinLocalFutureHorizon(businessDate, timezone string, now time.Time) (bool, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return false, err
	}
	localNow := now.In(loc)
	localToday := localNow.Format("2006-01-02")
	localEnd := time.Date(localNow.Year(), localNow.Month()+2, 0, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	return businessDate > localToday && businessDate <= localEnd, nil
}

func isStrictlyFutureLocalDate(businessDate, timezone string, now time.Time) (bool, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return false, err
	}
	return businessDate > now.In(loc).Format("2006-01-02"), nil
}

type ApprovedScheduleOfficePolicySource struct {
	Now func() time.Time
}

func (s ApprovedScheduleOfficePolicySource) currentTime() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (ApprovedScheduleOfficePolicySource) ApprovedEmployers(ctx context.Context, db DBTX, now time.Time) ([]uuid.UUID, error) {
	_, horizonEnd := horizon(now)
	rows, err := db.Query(ctx, `SELECT DISTINCT p.employer_id
		FROM schedule_office_policies p
		JOIN approval_workflow_instances i ON i.id = p.approval_instance_id
		WHERE p.status = 'active'
		  AND i.entity_type = 'schedule_policy'
		  AND i.status = 'approved'
		  AND p.effective_from <= $2::date
		  AND (p.effective_to IS NULL OR p.effective_to >= $1::date)`, now, horizonEnd)
	if err != nil {
		return nil, mapScheduleOfficePolicySchemaError(err)
	}
	defer rows.Close()
	result := make([]uuid.UUID, 0)
	for rows.Next() {
		var employerID uuid.UUID
		if err := rows.Scan(&employerID); err != nil {
			return nil, err
		}
		result = append(result, employerID)
	}
	return result, rows.Err()
}

func (s ApprovedScheduleOfficePolicySource) Coverage(ctx context.Context, db DBTX, employerID uuid.UUID, start, end time.Time) ([]ScheduleOfficeCoverageCandidate, error) {
	now := s.currentTime()
	rows, err := db.Query(ctx, `SELECT p.approval_instance_id, e.employer_id, e.id, days.day::date::text, 'office',
			COALESCE((SELECT l.timezone FROM work_locations l
				WHERE l.id = COALESCE((SELECT ea.host_location_id FROM employment_location_assignments ea
					WHERE ea.employment_id = e.id AND ea.status = 'active'
					  AND ea.start_date <= days.day::date
					  AND (ea.end_date IS NULL OR ea.end_date >= days.day::date)
					ORDER BY ea.start_date DESC LIMIT 1), e.primary_location_id)
				AND l.status = 'active'), 'UTC') AS effective_tz
		FROM schedule_office_policies p
		JOIN approval_workflow_instances i ON i.id = p.approval_instance_id
		JOIN employment_segments e ON e.employer_id = p.employer_id AND e.deleted_at IS NULL
		CROSS JOIN LATERAL generate_series(GREATEST($2::date, p.effective_from), LEAST($3::date, COALESCE(p.effective_to, $3::date)), interval '1 day') days(day)
		WHERE p.employer_id = $1
		  AND p.status = 'active'
		  AND i.entity_type = 'schedule_policy'
		  AND i.status = 'approved'
		  AND e.start_date <= days.day::date
		  AND (e.end_date IS NULL OR e.end_date >= days.day::date)
		  AND NOT EXISTS (SELECT 1 FROM schedule_day_revisions r WHERE r.employment_id = e.id AND r.business_date = days.day::date AND r.state IN ('published', 'explicit_off'))
		ORDER BY days.day, e.id`, employerID, start, end)
	if err != nil {
		return nil, mapScheduleOfficePolicySchemaError(err)
	}
	defer rows.Close()
	result := make([]ScheduleOfficeCoverageCandidate, 0)
	for rows.Next() {
		var candidate ScheduleOfficeCoverageCandidate
		var effectiveTZ string
		if err := rows.Scan(&candidate.ApprovalInstanceID, &candidate.EmployerID, &candidate.EmploymentID, &candidate.BusinessDate, &candidate.Mode, &effectiveTZ); err != nil {
			return nil, err
		}
		if strings.TrimSpace(effectiveTZ) == "" {
			effectiveTZ = "UTC"
		}
		isFuture, err := isWithinLocalFutureHorizon(candidate.BusinessDate, effectiveTZ, now)
		if err != nil {
			return nil, fmt.Errorf("schedule office invalid location timezone: %w", err)
		}
		if !isFuture {
			continue
		}
		result = append(result, candidate)
	}
	return result, rows.Err()
}

func mapScheduleOfficePolicySchemaError(err error) error {
	if err == nil {
		return nil
	}
	if strings.Contains(strings.ToLower(err.Error()), "schedule_office_policies") {
		return ErrScheduleOfficePolicyUnavailable
	}
	return err
}

type UnsupportedScheduleOfficePolicySource struct{}

func (UnsupportedScheduleOfficePolicySource) ApprovedEmployers(context.Context, DBTX, time.Time) ([]uuid.UUID, error) {
	return nil, ErrScheduleOfficePolicyUnavailable
}

func (UnsupportedScheduleOfficePolicySource) Coverage(context.Context, DBTX, uuid.UUID, time.Time, time.Time) ([]ScheduleOfficeCoverageCandidate, error) {
	return nil, ErrScheduleOfficePolicyUnavailable
}

type ScheduleOfficeOutboxStore struct{ DB DBTX }

func (s ScheduleOfficeOutboxStore) ClaimScheduleOfficeJob(ctx context.Context, lease time.Duration) (string, []byte, int, string, bool, error) {
	return ClaimScheduleOfficeJob(ctx, s.DB, lease)
}

func (s ScheduleOfficeOutboxStore) HeartbeatScheduleOfficeJob(ctx context.Context, id, token string, lease time.Duration) error {
	return HeartbeatScheduleOfficeJob(ctx, s.DB, id, token, lease)
}

func (s ScheduleOfficeOutboxStore) CompleteScheduleOfficeJob(ctx context.Context, id, token, batch string) error {
	return CompleteScheduleOfficeJob(ctx, s.DB, id, token, batch)
}

func (s ScheduleOfficeOutboxStore) FailScheduleOfficeJob(ctx context.Context, id, token string, attempt int, cause error) error {
	return FailScheduleOfficeJob(ctx, s.DB, id, token, attempt, cause)
}

// ScheduleOfficePublisher fails closed until policy and lifecycle repositories expose
// the approved system-publication service. It never fabricates a batch or revision.
type ScheduleOfficePublisher struct {
	Publisher interface {
		PublishSystemScheduleOffice(context.Context, []byte, string) (string, error)
	}
}

func (p ScheduleOfficePublisher) PublishScheduleOffice(ctx context.Context, payload []byte, jobID string) (string, error) {
	if p.Publisher == nil {
		return "", ErrScheduleOfficePublisherUnavailable
	}
	return p.Publisher.PublishSystemScheduleOffice(ctx, payload, jobID)
}

func (p ScheduleOfficePublisher) PublishScheduleOfficeFenced(ctx context.Context, payload []byte, jobID, leaseToken string) (string, error) {
	fenced, ok := p.Publisher.(interface {
		PublishSystemScheduleOfficeFenced(context.Context, []byte, string, string) (string, error)
	})
	if !ok {
		return "", ErrScheduleOfficePublisherUnavailable
	}
	return fenced.PublishSystemScheduleOfficeFenced(ctx, payload, jobID, leaseToken)
}
