package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/vkaylee/leeattend/apiserver/internal/apperror"
)

type WorkSegment struct {
	ID                        uuid.UUID       `json:"id"`
	EmploymentID              uuid.UUID       `json:"employment_id"`
	Date                      string          `json:"date"`
	TemplateID                uuid.UUID       `json:"template_id"`
	IntervalID                *uuid.UUID      `json:"interval_id"`
	SortOrder                 int             `json:"sort_order"`
	ScheduledStart            string          `json:"scheduled_start"`
	ScheduledEnd              string          `json:"scheduled_end"`
	SegmentType               string          `json:"segment_type"`
	SegmentStatus             string          `json:"segment_status"`
	CompensationRate          decimal.Decimal `json:"compensation_rate"`
	GapCompensationBefore     string          `json:"gap_compensation_before"`
	GapCompensationRateBefore decimal.Decimal `json:"gap_compensation_rate_before"`
	BreakConfigOverride       json.RawMessage `json:"break_config_override,omitempty"`
	OTConfigOverride          json.RawMessage `json:"ot_config_override,omitempty"`
	Source                    string          `json:"source"`
	SourceDetail              json.RawMessage `json:"source_detail"`
	Notes                     *string         `json:"notes"`
	GenerationMetadata        json.RawMessage `json:"generation_metadata,omitempty"`
	CreatedAt                 string          `json:"created_at"`
	UpdatedAt                 string          `json:"updated_at"`
}

type WorkSegmentFilter struct {
	EmploymentIDs []uuid.UUID
	StartDate     *string
	EndDate       *string
	SegmentType   string
	SegmentStatus string
	Source        string
}

type WorkSegmentListResponse struct {
	Segments   []WorkSegment `json:"segments"`
	TotalCount int64         `json:"total_count"`
}

var (
	ErrWorkSegmentValidation = errors.New("work segment: validation failed")
	ErrWorkSegmentNotFound   = errors.New("work segment: not found")
	ErrWorkSegmentConflict   = errors.New("work segment: conflict")
)

type WorkSegmentRepository interface {
	ListSegments(context.Context, WorkSegmentFilter, int, int) (WorkSegmentListResponse, error)
	GetSegment(context.Context, uuid.UUID) (WorkSegment, error)
}

type WorkSegmentHandler struct {
	Repository WorkSegmentRepository
	Authorizer Authorizer
}

func (h *WorkSegmentHandler) List(w http.ResponseWriter, r *http.Request) {
	if !hasPermission(r, h.Authorizer, "rosters:read") {
		writeForbidden(w, r)
		return
	}
	page, limit, err := parseSegmentPagination(r)
	if err != nil {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	filter, err := parseSegmentFilter(r)
	if err != nil {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	result, err := h.Repository.ListSegments(r.Context(), filter, page, limit)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, result)
}

func (h *WorkSegmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	segmentID, segmentOK := pathUUID(r, "segment_id")
	if !segmentOK || !hasPermission(r, h.Authorizer, "rosters:read") {
		writeForbidden(w, r)
		return
	}
	segment, err := h.Repository.GetSegment(r.Context(), segmentID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, segment)
}

func parseSegmentPagination(r *http.Request) (int, int, error) {
	pagination, err := ParsePagination(r.URL.Query())
	if err != nil {
		return 0, 0, err
	}
	return pagination.Page, minInt(pagination.Limit, 3000), nil
}

func parseSegmentFilter(r *http.Request) (WorkSegmentFilter, error) {
	query := r.URL.Query()
	filter := WorkSegmentFilter{
		StartDate:     optionalDateString(query.Get("start_date")),
		EndDate:       optionalDateString(query.Get("end_date")),
		SegmentType:   query.Get("segment_type"),
		SegmentStatus: query.Get("segment_status"),
		Source:        query.Get("source"),
	}
	if filter.StartDate == nil && query.Get("start_date") != "" || filter.EndDate == nil && query.Get("end_date") != "" {
		return WorkSegmentFilter{}, ErrWorkSegmentValidation
	}
	if raw := query.Get("employment_ids"); raw != "" {
		for _, value := range splitComma(raw) {
			id, err := uuid.Parse(value)
			if err != nil {
				return WorkSegmentFilter{}, ErrWorkSegmentValidation
			}
			filter.EmploymentIDs = append(filter.EmploymentIDs, id)
		}
	}
	return filter, nil
}

func optionalDateString(value string) *string {
	if value == "" {
		return nil
	}
	if _, err := time.Parse("2006-01-02", value); err != nil {
		return nil
	}
	return &value
}

func (h *WorkSegmentHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	if mapped := mapLifecycleGuardError(err); mapped != nil {
		apperror.WriteError(w, r, mapped)
		return
	}
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrWorkSegmentNotFound) || errors.Is(err, ErrEmploymentNotFound) || errors.Is(err, ErrShiftNotFound) {
		apperror.WriteError(w, r, apperror.NotFound(apperror.KeyNotFound))
		return
	}
	if errors.Is(err, ErrWorkSegmentValidation) {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	if errors.Is(err, ErrWorkSegmentConflict) {
		apperror.WriteError(w, r, apperror.Conflict(apperror.KeyConflict))
		return
	}
	apperror.WriteError(w, r, apperror.Internal(err))
}

func minInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}

func splitComma(value string) []string {
	parts := make([]string, 0)
	start := 0
	for index := 0; index <= len(value); index++ {
		if index == len(value) || value[index] == ',' {
			if index > start {
				parts = append(parts, value[start:index])
			}
			start = index + 1
		}
	}
	return parts
}
