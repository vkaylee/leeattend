package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/apperror"
)

func decodeMonitorJob(metaStr string, fallbackTime time.Time) (MonitorJob, bool) {
	var m struct {
		JobID            uuid.UUID `json:"job_id"`
		Status           string    `json:"status"`
		TotalBatches     uint32    `json:"total_batches"`
		CompletedBatches uint32    `json:"completed_batches"`
		FailedBatches    uint32    `json:"failed_batches"`
		ErrorMessage     *string   `json:"error_message"`
		CreatedAt        *string   `json:"created_at"`
		CompletedAt      *string   `json:"completed_at"`
		TaskType         *string   `json:"task_type"`
	}
	if json.Unmarshal([]byte(metaStr), &m) != nil {
		return MonitorJob{}, false
	}
	createdAt := fallbackTime
	if m.CreatedAt != nil {
		if t, err := time.Parse(time.RFC3339, *m.CreatedAt); err == nil {
			createdAt = t
		}
	}
	var completedAt *time.Time
	if m.CompletedAt != nil {
		if t, err := time.Parse(time.RFC3339, *m.CompletedAt); err == nil {
			completedAt = &t
		}
	}
	return MonitorJob{
		JobID:            m.JobID,
		Status:           m.Status,
		TotalBatches:     m.TotalBatches,
		CompletedBatches: m.CompletedBatches,
		FailedBatches:    m.FailedBatches,
		Error:            m.ErrorMessage,
		CreatedAt:        createdAt,
		CompletedAt:      completedAt,
		TaskType:         m.TaskType,
	}, true
}

type monitorJobsQuery struct {
	limit         int
	status        string
	taskType      *string
	state         *string
	search        *string
	legacyCursor  string
	durableCursor *string
	jobID         *uuid.UUID
}

var validMonitorJobStatuses = map[string]bool{
	"pending": true, "processing": true, "completed": true, "failed": true,
}

var validMonitorJobStates = map[string]bool{
	"dispatching": true, "queued": true, "processing": true, "completed": true,
	"failed": true, "retryable": true, "dead_letter": true, "lost": true,
}

func optionalRawParam(raw string) *string {
	if raw == "" {
		return nil
	}
	return &raw
}

func parseMonitorJobsQuery(r *http.Request) (monitorJobsQuery, bool) {
	q := r.URL.Query()
	status := strings.TrimSpace(strings.ToLower(q.Get("status")))
	if status != "" && !validMonitorJobStatuses[status] {
		return monitorJobsQuery{}, false
	}
	search := strings.TrimSpace(q.Get("search"))
	if len([]rune(search)) > 64 {
		return monitorJobsQuery{}, false
	}
	state := strings.TrimSpace(strings.ToLower(q.Get("state")))
	if state != "" && !validMonitorJobStates[state] {
		return monitorJobsQuery{}, false
	}
	var jobIDPtr *uuid.UUID
	if id, err := uuid.Parse(q.Get("job_id")); err == nil {
		jobIDPtr = &id
	}
	return monitorJobsQuery{
		limit:         parseMonitorLimit(q.Get("limit"), 20, 100),
		status:        status,
		taskType:      optionalTrimmedParam(q.Get("task_type")),
		state:         optionalTrimmedParam(state),
		search:        optionalTrimmedParam(search),
		legacyCursor:  q.Get("cursor"),
		durableCursor: optionalRawParam(q.Get("durable_cursor")),
		jobID:         jobIDPtr,
	}, true
}

func matchesMonitorJobFilter(job MonitorJob, status string, taskType *string) bool {
	if status != "" && !strings.EqualFold(job.Status, status) {
		return false
	}
	if taskType != nil && (job.TaskType == nil || !strings.EqualFold(*job.TaskType, *taskType)) {
		return false
	}
	return true
}

// 2. GET /api/v1/monitor/jobs
func (h *MonitorHandler) GetMonitorJobs(w http.ResponseWriter, r *http.Request) {
	if _, appErr := h.requireInfraMonitor(r); appErr != nil {
		apperror.WriteError(w, r, appErr)
		return
	}
	query, ok := parseMonitorJobsQuery(r)
	if !ok {
		writeValidation(w, r)
		return
	}

	jobs := make([]MonitorJob, 0)
	var nextCursor *int64
	snapshot, _ := h.buildOperationalSnapshot(r.Context())
	for _, job := range snapshot.RecentJobs {
		if matchesMonitorJobFilter(job, query.status, query.taskType) {
			jobs = append(jobs, job)
		}
	}
	durableJobs := h.fetchDurableJobsSection(r.Context(), ListDurableJobsParams{
		JobID:    query.jobID,
		State:    query.state,
		TaskType: query.taskType,
		Search:   query.search,
		Cursor:   query.durableCursor,
		Limit:    query.limit,
	})

	apperror.WriteJSON(w, http.StatusOK, MonitorJobsResponse{
		Jobs:        jobs,
		NextCursor:  nextCursor,
		DurableJobs: durableJobs,
		Quality:     snapshot.Quality,
	})
}

func isTraceIDRune(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.'
}

func isValidTraceID(traceID string) bool {
	if len(traceID) > 128 {
		return false
	}
	for _, c := range traceID {
		if !isTraceIDRune(c) {
			return false
		}
	}
	return true
}

// 3. GET /api/v1/monitor/correlations
func (h *MonitorHandler) GetMonitorCorrelations(w http.ResponseWriter, r *http.Request) {
	if _, appErr := h.requireInfraMonitor(r); appErr != nil {
		apperror.WriteError(w, r, appErr)
		return
	}

	q := r.URL.Query()
	reqIDStr := strings.TrimSpace(q.Get("request_id"))
	traceIDStr := strings.TrimSpace(q.Get("trace_id"))
	if (reqIDStr == "") == (traceIDStr == "") {
		writeValidation(w, r)
		return
	}

	var parsedReqID *uuid.UUID
	if reqIDStr != "" {
		id, err := uuid.Parse(reqIDStr)
		if err != nil {
			writeValidation(w, r)
			return
		}
		parsedReqID = &id
	}

	var parsedTraceID *string
	if traceIDStr != "" {
		if !isValidTraceID(traceIDStr) {
			writeValidation(w, r)
			return
		}
		parsedTraceID = &traceIDStr
	}

	if h.Repo == nil {
		apperror.WriteJSON(w, http.StatusOK, MonitorCorrelationsResponse{Jobs: make([]MonitorInfraJobRecord, 0)})
		return
	}

	jobs, truncated, err := h.Repo.ListCorrelations(r.Context(), parsedReqID, parsedTraceID, 25)
	if err != nil {
		apperror.WriteError(w, r, apperror.ServiceUnavailable(apperror.KeyServiceUnavailable))
		return
	}

	apperror.WriteJSON(w, http.StatusOK, MonitorCorrelationsResponse{
		Jobs:            jobs,
		EventsTruncated: truncated,
	})
}

// GetJobStatus returns durable import progress for the requesting user.
func (h *MonitorHandler) GetJobStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("job_id"))
	if err != nil {
		writeValidation(w, r)
		return
	}
	userID, appErr := h.requireMember(r)
	if appErr != nil {
		apperror.WriteError(w, r, appErr)
		return
	}
	repo, ok := h.Repo.(EmployeeImportStatusRepository)
	if !ok {
		apperror.WriteError(w, r, apperror.Internal(errors.New("job status unavailable")))
		return
	}
	status, count, err := repo.GetEmployeeImportStatus(r.Context(), id, userID)
	if errors.Is(err, ErrNotFound) {
		apperror.WriteError(w, r, apperror.NotFound(apperror.KeyJobNotFound))
		return
	}
	if err != nil {
		writeMappedError(w, r, err, nil)
		return
	}
	progress := JobProgressStatus{}
	if status == "completed" {
		progress.TotalBatches = uint32(count)
		progress.CompletedBatches = uint32(count)
		progress.Percentage = 100
	}
	apperror.WriteJSON(w, http.StatusOK, GenericJobStatusResponse{JobID: id, Status: status, Progress: progress})
}

// 12. GET /api/v1/monitor/jobs/{job_id}
func (h *MonitorHandler) GetMonitorJob(w http.ResponseWriter, r *http.Request) {
	jobID, err := uuid.Parse(r.PathValue("job_id"))
	if err != nil {
		writeValidation(w, r)
		return
	}

	if _, appErr := h.requireMember(r); appErr != nil {
		apperror.WriteError(w, r, appErr)
		return
	}

	if h.Repo == nil {
		apperror.WriteError(w, r, apperror.NotFound(apperror.KeyJobNotFound))
		return
	}

	job, err := h.Repo.GetDurableJob(r.Context(), jobID)
	if err != nil {
		if errors.Is(err, ErrMonitorNotFound) {
			apperror.WriteError(w, r, apperror.NotFound(apperror.KeyJobNotFound))
			return
		}
		apperror.WriteError(w, r, apperror.Internal(err))
		return
	}
	if job == nil {
		apperror.WriteError(w, r, apperror.NotFound(apperror.KeyJobNotFound))
		return
	}

	apperror.WriteJSON(w, http.StatusOK, job)
}
