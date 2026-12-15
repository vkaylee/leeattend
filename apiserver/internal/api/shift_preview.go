package api

import (
	"net/http"

	"github.com/vkaylee/leeattend/apiserver/internal/apperror"
)

const maxShiftPreviewIntervals = 100
const maxShiftPreviewDayOffset = 366

type ShiftPreviewRequest struct {
	Intervals []ShiftIntervalRequest `json:"intervals"`
}

type ShiftIntervalPreview struct {
	DurationMinutes int    `json:"duration_minutes"`
	BreakMinutes    *int   `json:"break_minutes"`
	WorkMinutes     *int   `json:"work_minutes"`
	ExpectedPunches int    `json:"expected_punches"`
	BreakLabel      string `json:"break_label"`
}

type ShiftPreviewResponse struct {
	ExpectedPunches      int                    `json:"expected_punches"`
	TotalDurationMinutes int                    `json:"total_duration_minutes"`
	TotalBreakMinutes    *int                   `json:"total_break_minutes"`
	TotalWorkMinutes     *int                   `json:"total_work_minutes"`
	Intervals            []ShiftIntervalPreview `json:"intervals"`
}

func (h *ShiftHandler) Preview(w http.ResponseWriter, r *http.Request) {
	if !hasAnyPermission(r, h.Authorizer, "shifts:create", "shifts:update") {
		writeForbidden(w, r)
		return
	}
	request, err := DecodeJSON[ShiftPreviewRequest](r, 1<<20)
	if err != nil || len(request.Intervals) == 0 || len(request.Intervals) > maxShiftPreviewIntervals {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	if !validShiftPreviewOffsets(request.Intervals) {
		apperror.WriteError(w, r, apperror.New(apperror.CodeValidationError, http.StatusUnprocessableEntity, apperror.KeyValidation))
		return
	}
	if validateIntervals(request.Intervals) != nil {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	apperror.WriteJSON(w, http.StatusOK, calculateShiftPreview(request.Intervals))
}

func validShiftPreviewOffsets(intervals []ShiftIntervalRequest) bool {
	for _, interval := range intervals {
		if interval.StartDayOffset < 0 || interval.EndDayOffset < 0 || interval.StartDayOffset > maxShiftPreviewDayOffset || interval.EndDayOffset > maxShiftPreviewDayOffset {
			return false
		}
	}
	return true
}

func calculateShiftPreview(intervals []ShiftIntervalRequest) ShiftPreviewResponse {
	response := ShiftPreviewResponse{Intervals: make([]ShiftIntervalPreview, 0, len(intervals))}
	totalBreak, totalWork := 0, 0
	known := true
	for _, interval := range intervals {
		start, _ := parseClock(interval.StartTime)
		end, _ := parseClock(interval.EndTime)
		startMinute := interval.StartDayOffset*24*60 + start.Hour()*60 + start.Minute()
		endMinute := interval.EndDayOffset*24*60 + end.Hour()*60 + end.Minute()
		preview := ShiftIntervalPreview{DurationMinutes: endMinute - startMinute, ExpectedPunches: 2, BreakLabel: "scheduled"}
		if interval.BreakPunchModeValue() == "required" {
			preview.ExpectedPunches = 4
			preview.BreakLabel = "actual"
			known = false
		} else {
			breakMinutes := interval.BreakDurationMinutes
			if interval.BreakStart != nil {
				breakStart, _ := breakClockInInterval(*interval.BreakStart, startMinute, endMinute)
				breakEnd, _ := breakClockInInterval(*interval.BreakEnd, startMinute, endMinute)
				breakMinutes = breakEnd - breakStart
			}
			workMinutes := preview.DurationMinutes - breakMinutes
			preview.BreakMinutes = &breakMinutes
			preview.WorkMinutes = &workMinutes
			totalBreak += breakMinutes
			totalWork += workMinutes
		}
		response.ExpectedPunches += preview.ExpectedPunches
		response.TotalDurationMinutes += preview.DurationMinutes
		response.Intervals = append(response.Intervals, preview)
	}
	if known {
		response.TotalBreakMinutes = &totalBreak
		response.TotalWorkMinutes = &totalWork
	}
	return response
}
