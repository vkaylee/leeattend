package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
	"github.com/vkaylee/leeattend/apiserver/internal/api"
)

type WorkSegmentRepository struct {
	DB DBTX
}

const segmentSelect = `SELECT id, employment_id, date::text, template_id, interval_id, sort_order, scheduled_start::text, scheduled_end::text, segment_type::text, segment_status::text, compensation_rate::text, gap_compensation_before::text, gap_compensation_rate_before::text, break_config_override, ot_config_override, source, source_detail, notes, generation_metadata, created_at, updated_at FROM work_segments`

func (r WorkSegmentRepository) ListSegments(ctx context.Context, filter api.WorkSegmentFilter, page, limit int) (api.WorkSegmentListResponse, error) {
	db, err := requireDB(r.DB, "work segment repository")
	if err != nil {
		return api.WorkSegmentListResponse{}, err
	}
	where, args := segmentWhere(filter)
	var total int64
	if err := db.QueryRow(ctx, `SELECT count(*) FROM work_segments `+where, args...).Scan(&total); err != nil {
		return api.WorkSegmentListResponse{}, err
	}
	args = append(args, limit, (page-1)*limit)
	rows, err := db.Query(ctx, segmentSelect+` `+where+` ORDER BY date ASC, employment_id, sort_order ASC, id ASC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return api.WorkSegmentListResponse{}, err
	}
	defer rows.Close()
	segments := make([]api.WorkSegment, 0)
	for rows.Next() {
		segment, err := scanWorkSegment(rows)
		if err != nil {
			return api.WorkSegmentListResponse{}, err
		}
		segments = append(segments, segment)
	}
	return api.WorkSegmentListResponse{Segments: segments, TotalCount: total}, rows.Err()
}

func (r WorkSegmentRepository) GetSegment(ctx context.Context, segmentID uuid.UUID) (api.WorkSegment, error) {
	db, err := requireDB(r.DB, "work segment repository")
	if err != nil {
		return api.WorkSegment{}, err
	}
	segment, err := scanWorkSegment(db.QueryRow(ctx, segmentSelect+` WHERE id = $1 AND EXISTS (SELECT 1 FROM schedule_day_revisions r WHERE r.id = work_segments.schedule_revision_id AND r.state = 'published')`, segmentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return api.WorkSegment{}, api.ErrWorkSegmentNotFound
	}
	return segment, err
}

func scanWorkSegment(row pgx.Row) (api.WorkSegment, error) {
	var segment api.WorkSegment
	var compensation, gapRate string
	var createdAt, updatedAt time.Time
	if err := row.Scan(&segment.ID, &segment.EmploymentID, &segment.Date, &segment.TemplateID, &segment.IntervalID, &segment.SortOrder, &segment.ScheduledStart, &segment.ScheduledEnd, &segment.SegmentType, &segment.SegmentStatus, &compensation, &segment.GapCompensationBefore, &gapRate, &segment.BreakConfigOverride, &segment.OTConfigOverride, &segment.Source, &segment.SourceDetail, &segment.Notes, &segment.GenerationMetadata, &createdAt, &updatedAt); err != nil {
		return api.WorkSegment{}, err
	}
	var err error
	segment.CompensationRate, err = decimal.NewFromString(compensation)
	if err != nil {
		return api.WorkSegment{}, err
	}
	segment.GapCompensationRateBefore, err = decimal.NewFromString(gapRate)
	if err != nil {
		return api.WorkSegment{}, err
	}
	segment.CreatedAt = createdAt.UTC().Format(time.RFC3339)
	segment.UpdatedAt = updatedAt.UTC().Format(time.RFC3339)
	return segment, nil
}

func segmentWhere(filter api.WorkSegmentFilter) (string, []any) {
	clauses := []string{"EXISTS (SELECT 1 FROM schedule_day_revisions r WHERE r.id = work_segments.schedule_revision_id AND r.state = 'published')"}
	args := make([]any, 0, 6)
	add := func(clause string, value any) {
		args = append(args, value)
		clauses = append(clauses, fmt.Sprintf(clause, len(args)))
	}
	if len(filter.EmploymentIDs) > 0 {
		add("employment_id = ANY($%d)", filter.EmploymentIDs)
	}
	if filter.StartDate != nil {
		add("date >= $%d::date", *filter.StartDate)
	}
	if filter.EndDate != nil {
		add("date <= $%d::date", *filter.EndDate)
	}
	if filter.SegmentType != "" {
		add("segment_type::text = $%d", filter.SegmentType)
	}
	if filter.SegmentStatus != "" {
		add("segment_status::text = $%d", filter.SegmentStatus)
	}
	if filter.Source != "" {
		add("source = $%d", filter.Source)
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}
