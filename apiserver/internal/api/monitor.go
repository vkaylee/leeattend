package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/apperror"
	"github.com/vkaylee/leeattend/apiserver/internal/auth"
	httpinfra "github.com/vkaylee/leeattend/apiserver/internal/infra/http"
)

var (
	ErrMonitorNotFound = errors.New("monitor: not found")
	ErrMonitorConflict = errors.New("monitor: conflict")
)

// WorkerHeartbeat is a persisted worker liveness observation.
type WorkerHeartbeat struct {
	ID                  uuid.UUID `json:"id"`
	Host                string    `json:"host"`
	Status              string    `json:"status"` // "IDLE" | "PROCESSING"
	CurrentTaskType     *string   `json:"current_task_type"`
	LastSeenAt          time.Time `json:"last_seen_at"`
	Liveness            string    `json:"liveness"` // "live" | "stale" | "offline"
	HeartbeatAgeSeconds uint64    `json:"heartbeat_age_seconds"`
}

// MonitorJob represents background job for monitor overview & list.
type MonitorJob struct {
	JobID            uuid.UUID  `json:"job_id"`
	Status           string     `json:"status"`
	TotalBatches     uint32     `json:"total_batches"`
	CompletedBatches uint32     `json:"completed_batches"`
	FailedBatches    uint32     `json:"failed_batches"`
	Error            *string    `json:"error"`
	CreatedAt        time.Time  `json:"created_at"`
	CompletedAt      *time.Time `json:"completed_at"`
	TaskType         *string    `json:"task_type"`
}

type JobTypeStats struct {
	TaskType string `json:"task_type"`
	Count    uint64 `json:"count"`
}

type MonitorInfraJobEvent struct {
	EventID      uuid.UUID  `json:"event_id"`
	JobID        uuid.UUID  `json:"job_id"`
	EventType    string     `json:"event_type"`
	FromState    *string    `json:"from_state"`
	ToState      string     `json:"to_state"`
	AttemptCount int32      `json:"attempt_count"`
	WorkerID     *string    `json:"worker_id"`
	RequestID    *uuid.UUID `json:"request_id"`
	TraceID      *string    `json:"trace_id"`
	ErrorCode    *string    `json:"error_code"`
	ErrorSummary *string    `json:"error_summary"`
	CreatedAt    time.Time  `json:"created_at"`
}

type MonitorInfraJobRecord struct {
	JobID        uuid.UUID              `json:"job_id"`
	ParentJobID  *uuid.UUID             `json:"parent_job_id"`
	TaskType     string                 `json:"task_type"`
	Priority     string                 `json:"priority"`
	State        string                 `json:"state"`
	AttemptCount int32                  `json:"attempt_count"`
	Worker       *string                `json:"worker"`
	RequestID    *uuid.UUID             `json:"request_id"`
	TraceID      *string                `json:"trace_id"`
	CreatedAt    time.Time              `json:"created_at"`
	QueuedAt     *time.Time             `json:"queued_at"`
	StartedAt    *time.Time             `json:"started_at"`
	FinishedAt   *time.Time             `json:"finished_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	ErrorCode    *string                `json:"error_code"`
	ErrorSummary *string                `json:"error_summary"`
	Events       []MonitorInfraJobEvent `json:"events"`
}

type MonitorDurableJobsSection struct {
	Status          string                  `json:"status"` // "available" | "degraded" | "unavailable"
	ErrorCode       *string                 `json:"error_code"`
	Jobs            []MonitorInfraJobRecord `json:"jobs"`
	NextCursorToken *string                 `json:"next_cursor_token"`
	Limit           int                     `json:"limit"`
	EventsTruncated bool                    `json:"events_truncated"`
}

type MonitorMetricWindow struct {
	Start           time.Time `json:"start"`
	End             time.Time `json:"end"`
	DurationSeconds int64     `json:"duration_seconds"`
}

type MonitorMetricUnknown struct {
	Code   string `json:"code"`
	Reason string `json:"reason"`
}

type MonitorMetric struct {
	Value      *float64              `json:"value"`
	Unit       string                `json:"unit"`
	Formula    string                `json:"formula"`
	TimeWindow MonitorMetricWindow   `json:"time_window"`
	ObservedAt time.Time             `json:"observed_at"`
	Source     string                `json:"source"`
	Unknown    *MonitorMetricUnknown `json:"unknown"`
}

type MonitorQueueHealth struct {
	DepthHigh   MonitorMetric `json:"depth_high"`
	DepthNormal MonitorMetric `json:"depth_normal"`
	DepthLow    MonitorMetric `json:"depth_low"`
	DepthTotal  MonitorMetric `json:"depth_total"`
}

type MonitorQueueThresholds struct {
	MediumAt   uint64 `json:"medium_at"`
	HighAt     uint64 `json:"high_at"`
	CriticalAt uint64 `json:"critical_at"`
	Source     string `json:"source"`
}

type MonitorUtilizationThresholds struct {
	ScaleDownBelowPercent uint64 `json:"scale_down_below_percent"`
	WarningAtPercent      uint64 `json:"warning_at_percent"`
	CriticalAtPercent     uint64 `json:"critical_at_percent"`
	Source                string `json:"source"`
}

type MonitorOperationalThresholds struct {
	QueuePressure     MonitorQueueThresholds       `json:"queue_pressure"`
	WorkerUtilization MonitorUtilizationThresholds `json:"worker_utilization"`
	LiveAfterSeconds  uint64                       `json:"live_after_seconds"`
	StaleAfterSeconds uint64                       `json:"stale_after_seconds"`
	Source            string                       `json:"source"`
}

type MonitorDependencyHealth struct {
	Status                 string    `json:"status"` // "available" | "unavailable" | "degraded"
	Availability           *bool     `json:"availability"`
	LatencyMs              *float64  `json:"latency_ms"`
	PoolUtilizationPercent *float64  `json:"pool_utilization_percent"`
	Source                 string    `json:"source"`
	Limitation             *string   `json:"limitation"`
	ObservedAt             time.Time `json:"observed_at"`
}

type MonitorDependencyHealthSet struct {
	Postgres      MonitorDependencyHealth `json:"postgres"`
	DatabasePool  MonitorDependencyHealth `json:"database_pool"`
	OutboxSweeper MonitorDependencyHealth `json:"outbox_sweeper"`
	WorkerProcess MonitorDependencyHealth `json:"worker_process"`
	CPU           MonitorDependencyHealth `json:"cpu"`
	Memory        MonitorDependencyHealth `json:"memory"`
	Disk          MonitorDependencyHealth `json:"disk"`
}

type MonitorSourceHealth struct {
	Status    string  `json:"status"`
	ErrorCode *string `json:"error_code"`
}

type MonitorQuality struct {
	DataQuality      string              `json:"data_quality"`
	Freshness        string              `json:"freshness"`
	SnapshotSequence string              `json:"snapshot_sequence"`
	UnknownFields    []string            `json:"unknown_fields"`
	Queue            MonitorSourceHealth `json:"queue"`
	DurableDB        MonitorSourceHealth `json:"durable_db"`
	WorkerHeartbeats MonitorSourceHealth `json:"worker_heartbeats"`
}

type MonitorReliability struct {
	SuccessRate         MonitorMetric `json:"success_rate"`
	FailureRate         MonitorMetric `json:"failure_rate"`
	ConsecutiveFailures MonitorMetric `json:"consecutive_failures"`
}

type MonitorOldestJob struct {
	JobID     uuid.UUID  `json:"job_id"`
	TaskType  string     `json:"task_type"`
	QueuedAt  *time.Time `json:"queued_at"`
	StartedAt *time.Time `json:"started_at"`
}

type MonitorTaskTypeReliability struct {
	TaskType   string `json:"task_type"`
	Queued     uint64 `json:"queued"`
	Processing uint64 `json:"processing"`
	Failed     uint64 `json:"failed"`
	Completed  uint64 `json:"completed"`
}

type MonitorOperationalSnapshot struct {
	Outbox              MonitorOutboxTelemetry       `json:"outbox"`
	PendingTasks        *uint64                      `json:"pending_tasks"`
	PendingHigh         *uint64                      `json:"pending_high"`
	PendingNormal       *uint64                      `json:"pending_normal"`
	PendingLow          *uint64                      `json:"pending_low"`
	TotalWorkers        *uint64                      `json:"total_workers"`
	ActiveWorkers       *uint64                      `json:"active_workers"`
	IdleWorkers         *uint64                      `json:"idle_workers"`
	CompletedToday      *uint64                      `json:"completed_today"`
	FailedToday         *uint64                      `json:"failed_today"`
	ObservedAt          time.Time                    `json:"observed_at"`
	SnapshotAgeSeconds  uint64                       `json:"snapshot_age_seconds"`
	Workers             []WorkerHeartbeat            `json:"workers"`
	RecentJobs          []MonitorJob                 `json:"recent_jobs"`
	JobTypeStats        []JobTypeStats               `json:"job_type_stats"`
	DurableJobs         MonitorDurableJobsSection    `json:"durable_jobs"`
	QueueHealth         MonitorQueueHealth           `json:"queue_health"`
	Reliability         *MonitorReliability          `json:"reliability,omitempty"`
	OldestQueuedJob     *MonitorOldestJob            `json:"oldest_queued_job,omitempty"`
	OldestRunningJob    *MonitorOldestJob            `json:"oldest_running_job,omitempty"`
	TaskTypeReliability []MonitorTaskTypeReliability `json:"task_type_reliability,omitempty"`
	Thresholds          MonitorOperationalThresholds `json:"thresholds"`
	Dependencies        MonitorDependencyHealthSet   `json:"dependencies"`
	Quality             MonitorQuality               `json:"quality"`
}

type MonitorJobsResponse struct {
	Jobs        []MonitorJob              `json:"jobs"`
	NextCursor  *int64                    `json:"next_cursor"`
	DurableJobs MonitorDurableJobsSection `json:"durable_jobs"`
	Quality     MonitorQuality            `json:"quality"`
}

type MonitorCorrelationsResponse struct {
	Jobs            []MonitorInfraJobRecord `json:"jobs"`
	EventsTruncated bool                    `json:"events_truncated"`
}

type JobProgressStatus struct {
	TotalBatches     uint32  `json:"total_batches"`
	CompletedBatches uint32  `json:"completed_batches"`
	FailedBatches    uint32  `json:"failed_batches"`
	Percentage       float32 `json:"percentage"`
}

type GenericJobStatusResponse struct {
	JobID       uuid.UUID         `json:"job_id"`
	Status      string            `json:"status"`
	Progress    JobProgressStatus `json:"progress"`
	Error       *string           `json:"error"`
	CreatedAt   any               `json:"created_at"`
	CompletedAt any               `json:"completed_at"`
}

type ListDurableJobsParams struct {
	JobID    *uuid.UUID
	State    *string
	TaskType *string
	Search   *string
	Cursor   *string
	Limit    int
}

type MonitorOutboxJobType struct {
	TaskType   string `json:"task_type"`
	Pending    uint64 `json:"pending"`
	Processing uint64 `json:"processing"`
	Failed     uint64 `json:"failed"`
	DeadLetter uint64 `json:"dead_letter"`
	Completed  uint64 `json:"completed"`
}

// MonitorOutboxTelemetry summarizes PostgreSQL outbox_jobs backlog and dead-letter health.
type MonitorOutboxTelemetry struct {
	Status              string                 `json:"status"`
	Source              string                 `json:"source"`
	ErrorCode           *string                `json:"error_code"`
	Truncated           bool                   `json:"truncated"`
	TaskTypeReliability []MonitorOutboxJobType `json:"task_types"`
	OldestQueuedJob     *MonitorOldestJob      `json:"oldest_queued_job"`
}

// MonitorOutboxRepository optionally provides durable outbox queue telemetry.
type MonitorOutboxRepository interface {
	GetOutboxTelemetry(ctx context.Context) (MonitorOutboxTelemetry, error)
}

// MonitorJobRepository reads durable job state and trace correlations.
type MonitorJobRepository interface {
	ListDurableJobs(ctx context.Context, params ListDurableJobsParams) ([]MonitorInfraJobRecord, *string, error)
	ListCorrelations(ctx context.Context, requestID *uuid.UUID, traceID *string, limit int) ([]MonitorInfraJobRecord, bool, error)
	GetDurableJob(ctx context.Context, jobID uuid.UUID) (*MonitorInfraJobRecord, error)
}

// MonitorRepository composes the segregated monitor sub-domain interfaces.
type MonitorRepository interface {
	MonitorAlertRepository
	MonitorJobRepository
	AuditLogRepository
}

type MonitorHandler struct {
	Repo       MonitorRepository
	Authorizer Authorizer
	JWTSecret  string
}

func (h *MonitorHandler) requireInfraMonitor(r *http.Request) (uuid.UUID, *apperror.AppError) {
	userID, ok := httpinfra.UserIDFromContext(r.Context())
	if !ok {
		return uuid.Nil, apperror.Unauthorized(apperror.KeyUnauthorized)
	}
	if h.Authorizer == nil || !h.Authorizer.HasPermission(r.Context(), userID, string(auth.PermissionInfraMonitor)) {
		return uuid.Nil, apperror.Forbidden(apperror.KeyForbidden)
	}
	return userID, nil
}

func (h *MonitorHandler) requireMember(r *http.Request) (uuid.UUID, *apperror.AppError) {
	userID, ok := httpinfra.UserIDFromContext(r.Context())
	if !ok {
		return uuid.Nil, apperror.Unauthorized(apperror.KeyUnauthorized)
	}
	if h.Authorizer == nil {
		return uuid.Nil, apperror.Forbidden(apperror.KeyForbidden)
	}
	isMember, err := h.Authorizer.IsMember(r.Context(), userID)
	if err != nil || !isMember {
		return uuid.Nil, apperror.Forbidden(apperror.KeyForbidden)
	}
	return userID, nil
}

func sanitizeSummary(val string) string {
	val = strings.Join(strings.Fields(val), " ")
	parts := strings.Split(val, " ")
	for i, p := range parts {
		if strings.Contains(p, "@") {
			parts[i] = "[REDACTED]"
		} else {
			digits := 0
			for _, r := range p {
				if r >= '0' && r <= '9' {
					digits++
				}
			}
			if digits >= 8 {
				parts[i] = "[REDACTED]"
			}
		}
	}
	res := strings.Join(parts, " ")
	if len([]rune(res)) > 500 {
		return string([]rune(res)[:500])
	}
	return res
}

type MonitorQueueSnapshot struct {
	PendingHigh    uint64
	PendingNormal  uint64
	PendingLow     uint64
	CompletedToday uint64
	FailedToday    uint64
	Workers        []WorkerHeartbeat
	RecentJobs     []MonitorJob
}

type MonitorQueueRepository interface {
	GetQueueSnapshot(context.Context, time.Time) (MonitorQueueSnapshot, error)
}

type queueOperationalData struct {
	available      bool
	pendingHigh    uint64
	pendingNormal  uint64
	pendingLow     uint64
	completedToday uint64
	failedToday    uint64
	workers        []WorkerHeartbeat
	recentJobs     []MonitorJob
}

func parseMonitorLimit(raw string, def, maxVal int) int {
	if raw == "" {
		return def
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return def
	}
	if parsed > maxVal {
		return maxVal
	}
	return parsed
}

func optionalTrimmedParam(raw string) *string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	return &s
}

func optionalRFC3339Param(raw string) *time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil
	}
	return &t
}

func buildMonitorQueueHealth(high, normal, low, total uint64, window MonitorMetricWindow, observedAt time.Time) MonitorQueueHealth {
	metric := func(val uint64, formula string) MonitorMetric {
		f := float64(val)
		return MonitorMetric{
			Value:      &f,
			Unit:       "jobs",
			Formula:    formula,
			TimeWindow: window,
			ObservedAt: observedAt,
			Source:     "postgres.outbox_jobs",
		}
	}
	return MonitorQueueHealth{
		DepthHigh:   metric(high, "queue_depth_high"),
		DepthNormal: metric(normal, "queue_depth_normal"),
		DepthLow:    metric(low, "queue_depth_low"),
		DepthTotal:  metric(total, "depth_high + depth_normal + depth_low"),
	}
}

func buildMonitorReliability(completedToday, failedToday uint64, window MonitorMetricWindow, observedAt time.Time) *MonitorReliability {
	var successRateVal, failureRateVal float64
	total := float64(completedToday + failedToday)
	if total > 0 {
		successRateVal = float64(completedToday) / total
		failureRateVal = float64(failedToday) / total
	}
	result := &MonitorReliability{
		SuccessRate: MonitorMetric{
			Value:      &successRateVal,
			Unit:       "ratio",
			Formula:    "completed / (completed + failed)",
			TimeWindow: window,
			ObservedAt: observedAt,
			Source:     "postgres.outbox_jobs",
		},
		FailureRate: MonitorMetric{
			Value:      &failureRateVal,
			Unit:       "ratio",
			Formula:    "failed / (completed + failed)",
			TimeWindow: window,
			ObservedAt: observedAt,
			Source:     "postgres.outbox_jobs",
		},
		ConsecutiveFailures: MonitorMetric{
			Value:      nil,
			Unit:       "jobs",
			Unknown:    &MonitorMetricUnknown{Code: "NOT_MEASURED", Reason: "consecutive failures are not measured"},
			Formula:    "consecutive_failures",
			TimeWindow: window,
			ObservedAt: observedAt,
			Source:     "postgres.outbox_jobs",
		},
	}
	if total == 0 {
		unknown := &MonitorMetricUnknown{Code: "NO_OBSERVATIONS", Reason: "no completed or failed jobs in window"}
		result.SuccessRate.Value = nil
		result.SuccessRate.Unknown = unknown
		result.FailureRate.Value = nil
		result.FailureRate.Unknown = unknown
	}
	return result
}

type MonitorPostgresHealthRepository interface{ PingMonitorPostgres(context.Context) error }

func buildMonitorDependencies(observedAt time.Time) MonitorDependencyHealthSet {
	unmeasured := func(source string) MonitorDependencyHealth {
		return MonitorDependencyHealth{
			Status:     "unavailable",
			Source:     source,
			Limitation: new("not measured"),
			ObservedAt: observedAt,
		}
	}
	return MonitorDependencyHealthSet{
		Postgres:      unmeasured("postgres.select_1"),
		DatabasePool:  unmeasured("postgres.pool"),
		OutboxSweeper: unmeasured("outbox.sweeper"),
		WorkerProcess: unmeasured("worker.heartbeat"),
		CPU:           unmeasured("host.cpu"),
		Memory:        unmeasured("host.memory"),
		Disk:          unmeasured("host.disk"),
	}
}

func countWorkerStates(workers []WorkerHeartbeat) (active, idle uint64) {
	for _, w := range workers {
		if w.Liveness != "live" {
			continue
		}
		if strings.EqualFold(w.Status, "PROCESSING") {
			active++
		} else if strings.EqualFold(w.Status, "IDLE") {
			idle++
		}
	}
	return active, idle
}

func defaultMonitorThresholds() MonitorOperationalThresholds {
	return MonitorOperationalThresholds{
		QueuePressure: MonitorQueueThresholds{
			MediumAt:   100,
			HighAt:     500,
			CriticalAt: 1000,
			Source:     "backend_default",
		},
		WorkerUtilization: MonitorUtilizationThresholds{
			ScaleDownBelowPercent: 20,
			WarningAtPercent:      70,
			CriticalAtPercent:     90,
			Source:                "backend_default",
		},
		LiveAfterSeconds:  15,
		StaleAfterSeconds: 60,
		Source:            "backend_default",
	}
}

func buildMonitorQuality(queueStatus string, outboxMeasured bool) MonitorQuality {
	unknownFields := make([]string, 0, 4)
	if !outboxMeasured {
		unknownFields = append(unknownFields, "dependencies.outbox_sweeper")
	}
	unknownFields = append(unknownFields, "dependencies.cpu", "dependencies.memory", "dependencies.disk")
	return MonitorQuality{
		DataQuality:      "partial",
		Freshness:        "fresh",
		SnapshotSequence: uuid.NewString(),
		UnknownFields:    unknownFields,
		Queue:            MonitorSourceHealth{Status: queueStatus},
		DurableDB:        MonitorSourceHealth{Status: "available"},
		WorkerHeartbeats: MonitorSourceHealth{Status: "available"},
	}
}

func (h *MonitorHandler) fetchOutboxTelemetry(ctx context.Context) MonitorOutboxTelemetry {
	unavailable := MonitorOutboxTelemetry{Status: "unavailable", Source: "postgres.outbox_jobs", TaskTypeReliability: []MonitorOutboxJobType{}}
	outboxRepo, ok := h.Repo.(MonitorOutboxRepository)
	if !ok {
		return unavailable
	}
	telemetry, err := outboxRepo.GetOutboxTelemetry(ctx)
	if err != nil {
		code := "OUTBOX_TELEMETRY_UNAVAILABLE"
		unavailable.ErrorCode = &code
		return unavailable
	}
	telemetry.Status = "available"
	telemetry.Source = "postgres.outbox_jobs"
	return telemetry
}

func (h *MonitorHandler) fetchDurableJobsSection(ctx context.Context, params ListDurableJobsParams) MonitorDurableJobsSection {
	section := MonitorDurableJobsSection{
		Status: "available",
		Jobs:   make([]MonitorInfraJobRecord, 0),
		Limit:  params.Limit,
	}
	if h.Repo == nil {
		section.Status = "unavailable"
		code := "DURABLE_JOBS_UNAVAILABLE"
		section.ErrorCode = &code
		return section
	}
	dj, nextTok, err := h.Repo.ListDurableJobs(ctx, params)
	if err != nil {
		section.Status = "degraded"
		errCode := "DURABLE_JOBS_UNAVAILABLE"
		section.ErrorCode = &errCode
		return section
	}
	section.Jobs = dj
	section.NextCursorToken = nextTok
	return section
}

func (h *MonitorHandler) buildOperationalSnapshot(ctx context.Context) (MonitorOperationalSnapshot, error) {
	observedAt := time.Now().UTC()
	queueData := queueOperationalData{workers: []WorkerHeartbeat{}, recentJobs: []MonitorJob{}}
	if repo, ok := h.Repo.(MonitorQueueRepository); ok {
		if data, err := repo.GetQueueSnapshot(ctx, observedAt); err == nil {
			queueData.available = true
			queueData.pendingHigh, queueData.pendingNormal, queueData.pendingLow = data.PendingHigh, data.PendingNormal, data.PendingLow
			queueData.completedToday, queueData.failedToday = data.CompletedToday, data.FailedToday
			queueData.workers, queueData.recentJobs = data.Workers, data.RecentJobs
		}
	}

	activeWorkers, idleWorkers := countWorkerStates(queueData.workers)
	totalWorkers := activeWorkers + idleWorkers
	pendingHigh, pendingNormal, pendingLow := queueData.pendingHigh, queueData.pendingNormal, queueData.pendingLow
	completedToday, failedToday := queueData.completedToday, queueData.failedToday
	pendingTasks := pendingHigh + pendingNormal + pendingLow

	durableJobs := h.fetchDurableJobsSection(ctx, ListDurableJobsParams{Limit: 10})
	outboxTelemetry := h.fetchOutboxTelemetry(ctx)
	startOfDay := time.Date(observedAt.Year(), observedAt.Month(), observedAt.Day(), 0, 0, 0, 0, time.UTC)
	window := MonitorMetricWindow{Start: startOfDay, End: observedAt, DurationSeconds: int64(observedAt.Sub(startOfDay).Seconds())}
	queueStatus := "unavailable"
	if queueData.available {
		queueStatus = "available"
	}
	dependencies := buildMonitorDependencies(observedAt)
	if repo, ok := h.Repo.(MonitorPostgresHealthRepository); ok {
		started := time.Now()
		err := repo.PingMonitorPostgres(ctx)
		available := err == nil
		dependencies.Postgres.Availability = &available
		if available {
			latency := float64(time.Since(started).Microseconds()) / 1000
			dependencies.Postgres.Status = "available"
			dependencies.Postgres.Limitation = nil
			dependencies.Postgres.LatencyMs = &latency
		}
	}

	snapshot := MonitorOperationalSnapshot{
		Outbox:             outboxTelemetry,
		PendingTasks:       &pendingTasks,
		PendingHigh:        &pendingHigh,
		PendingNormal:      &pendingNormal,
		PendingLow:         &pendingLow,
		TotalWorkers:       &totalWorkers,
		ActiveWorkers:      &activeWorkers,
		IdleWorkers:        &idleWorkers,
		CompletedToday:     &completedToday,
		FailedToday:        &failedToday,
		ObservedAt:         observedAt,
		SnapshotAgeSeconds: 0,
		Workers:            queueData.workers,
		RecentJobs:         queueData.recentJobs,
		JobTypeStats:       make([]JobTypeStats, 0),
		DurableJobs:        durableJobs,
		QueueHealth:        buildMonitorQueueHealth(pendingHigh, pendingNormal, pendingLow, pendingTasks, window, observedAt),
		Reliability:        buildMonitorReliability(completedToday, failedToday, window, observedAt),
		Thresholds:         defaultMonitorThresholds(),
		Dependencies:       dependencies,
		Quality:            buildMonitorQuality(queueStatus, false),
	}
	if !queueData.available {
		snapshot.PendingTasks, snapshot.PendingHigh, snapshot.PendingNormal, snapshot.PendingLow = nil, nil, nil, nil
		snapshot.TotalWorkers, snapshot.ActiveWorkers, snapshot.IdleWorkers = nil, nil, nil
		snapshot.CompletedToday, snapshot.FailedToday, snapshot.Reliability = nil, nil, nil
		snapshot.QueueHealth.DepthHigh.Value, snapshot.QueueHealth.DepthNormal.Value = nil, nil
		snapshot.QueueHealth.DepthLow.Value, snapshot.QueueHealth.DepthTotal.Value = nil, nil
		snapshot.Quality.WorkerHeartbeats.Status = "unavailable"
	}
	snapshot.Quality.DurableDB.Status = durableJobs.Status
	if !queueData.available {
		code := "QUEUE_SNAPSHOT_UNAVAILABLE"
		snapshot.Quality.Queue.ErrorCode = &code
		snapshot.Quality.WorkerHeartbeats.ErrorCode = &code
		snapshot.Quality.DataQuality = "degraded"
		snapshot.Quality.UnknownFields = append(snapshot.Quality.UnknownFields, "queue_health", "worker_heartbeats", "recent_jobs")
	}
	if durableJobs.Status != "available" {
		snapshot.Quality.DataQuality = "degraded"
		snapshot.Quality.DurableDB.ErrorCode = durableJobs.ErrorCode
		snapshot.Quality.UnknownFields = append(snapshot.Quality.UnknownFields, "durable_jobs")
	}
	return snapshot, nil
}

// 1. GET /api/v1/monitor/overview
func (h *MonitorHandler) GetOverview(w http.ResponseWriter, r *http.Request) {
	if _, appErr := h.requireInfraMonitor(r); appErr != nil {
		apperror.WriteError(w, r, appErr)
		return
	}
	snapshot, err := h.buildOperationalSnapshot(r.Context())
	if err != nil {
		apperror.WriteError(w, r, apperror.Internal(err))
		return
	}
	apperror.WriteJSON(w, http.StatusOK, snapshot)
}

// 4. GET /api/v1/monitor/stream
func (h *MonitorHandler) Stream(w http.ResponseWriter, r *http.Request) {
	if _, appErr := h.requireInfraMonitor(r); appErr != nil {
		apperror.WriteError(w, r, appErr)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	sendEvent := func() {
		snapshot, err := h.buildOperationalSnapshot(r.Context())
		if err != nil {
			_, _ = fmt.Fprint(w, "event: monitor-error\ndata: {\"code\":\"MONITOR_UNAVAILABLE\",\"message\":\"Monitoring data is temporarily unavailable\",\"retryable\":true}\n\n")
			flusher.Flush()
			return
		}
		data, err := json.Marshal(snapshot)
		if err != nil {
			_, _ = fmt.Fprint(w, "event: monitor-error\ndata: {\"code\":\"MONITOR_UNAVAILABLE\",\"message\":\"Monitoring data is temporarily unavailable\",\"retryable\":true}\n\n")
			flusher.Flush()
			return
		}
		_, _ = fmt.Fprintf(w, "event: monitor-update\ndata: %s\n\n", string(data))
		flusher.Flush()
	}

	sendEvent()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			sendEvent()
		}
	}
}
