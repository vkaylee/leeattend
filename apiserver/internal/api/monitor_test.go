package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/apperror"
	"github.com/vkaylee/leeattend/apiserver/internal/auth"
	httpinfra "github.com/vkaylee/leeattend/apiserver/internal/infra/http"
)

type mockMonitorRepo struct {
	listAlertsErr error
	getAlertErr   error
	mutateErr     error
	getJobErr     error
	alerts        map[uuid.UUID]MonitorAlertResponse
	alertEvents   map[uuid.UUID][]MonitorAlertEventResponse
	durableJobs   []MonitorInfraJobRecord
	auditLogs     []AuditLogRecord
	acknowledged  map[uuid.UUID]bool
}

func newMockMonitorRepo() *mockMonitorRepo {
	return &mockMonitorRepo{
		alerts:       make(map[uuid.UUID]MonitorAlertResponse),
		alertEvents:  make(map[uuid.UUID][]MonitorAlertEventResponse),
		durableJobs:  make([]MonitorInfraJobRecord, 0),
		auditLogs:    make([]AuditLogRecord, 0),
		acknowledged: make(map[uuid.UUID]bool),
	}
}

func (m *mockMonitorRepo) ListAlerts(_ context.Context, status, severity *string, limit int, _ *string) ([]MonitorAlertResponse, int64, *string, error) {
	if m.listAlertsErr != nil {
		return nil, 0, nil, m.listAlertsErr
	}
	result := make([]MonitorAlertResponse, 0)
	for _, a := range m.alerts {
		if status != nil && *status != "" && !strings.EqualFold(a.Status, *status) {
			continue
		}
		if severity != nil && *severity != "" && !strings.EqualFold(a.Severity, *severity) {
			continue
		}
		result = append(result, a)
		if len(result) >= limit {
			break
		}
	}
	return result, int64(len(result)), nil, nil
}

func (m *mockMonitorRepo) GetAlert(_ context.Context, alertID uuid.UUID) (*MonitorAlertResponse, []MonitorAlertEventResponse, error) {
	if m.getAlertErr != nil {
		return nil, nil, m.getAlertErr
	}
	a, ok := m.alerts[alertID]
	if !ok {
		return nil, nil, ErrMonitorNotFound
	}
	events := m.alertEvents[alertID]
	return &a, events, nil
}

func (m *mockMonitorRepo) MutateAlert(_ context.Context, alertID uuid.UUID, action string, reason string, _ uuid.UUID) (*MonitorAlertResponse, error) {
	if m.mutateErr != nil {
		return nil, m.mutateErr
	}
	a, ok := m.alerts[alertID]
	if !ok {
		return nil, ErrMonitorNotFound
	}
	switch action {
	case "acknowledge":
		if a.Status == "active" && m.acknowledged[alertID] {
			return &a, nil
		}
		if a.Status != "active" {
			return nil, ErrMonitorConflict
		}
		m.acknowledged[alertID] = true
		ev := MonitorAlertEventResponse{
			ID:         uuid.New(),
			EventType:  "acknowledged",
			Severity:   a.Severity,
			Summary:    reason,
			OccurredAt: time.Now().UTC(),
		}
		m.alertEvents[alertID] = append(m.alertEvents[alertID], ev)
		return &a, nil
	case "resolve":
		if a.Status == "resolved" {
			return &a, nil
		}
		if a.Status != "active" {
			return nil, ErrMonitorConflict
		}
		now := time.Now().UTC()
		a.Status = "resolved"
		a.ResolvedAt = &now
		m.alerts[alertID] = a
		ev := MonitorAlertEventResponse{
			ID:         uuid.New(),
			EventType:  "resolved",
			Severity:   a.Severity,
			Summary:    reason,
			OccurredAt: now,
		}
		m.alertEvents[alertID] = append(m.alertEvents[alertID], ev)
		return &a, nil
	default:
		return nil, fmt.Errorf("unknown action: %s", action)
	}
}

func (m *mockMonitorRepo) ListDurableJobs(_ context.Context, params ListDurableJobsParams) ([]MonitorInfraJobRecord, *string, error) {
	result := make([]MonitorInfraJobRecord, 0)
	for _, j := range m.durableJobs {
		if params.JobID != nil && j.JobID != *params.JobID {
			continue
		}
		if params.State != nil && !strings.EqualFold(j.State, *params.State) {
			continue
		}
		if params.TaskType != nil && !strings.EqualFold(j.TaskType, *params.TaskType) {
			continue
		}
		if params.Search != nil && !(strings.Contains(j.TaskType, *params.Search) || (j.ErrorCode != nil && strings.Contains(*j.ErrorCode, *params.Search))) {
			continue
		}
		result = append(result, j)
		if params.Limit > 0 && len(result) >= params.Limit {
			break
		}
	}
	return result, nil, nil
}

func (m *mockMonitorRepo) ListCorrelations(_ context.Context, requestID *uuid.UUID, traceID *string, limit int) ([]MonitorInfraJobRecord, bool, error) {
	result := make([]MonitorInfraJobRecord, 0)
	for _, j := range m.durableJobs {
		if requestID != nil && j.RequestID != nil && *j.RequestID == *requestID {
			result = append(result, j)
		} else if traceID != nil && j.TraceID != nil && *j.TraceID == *traceID {
			result = append(result, j)
		}
		if limit > 0 && len(result) >= limit {
			break
		}
	}
	return result, false, nil
}

func (m *mockMonitorRepo) GetDurableJob(_ context.Context, jobID uuid.UUID) (*MonitorInfraJobRecord, error) {
	if m.getJobErr != nil {
		return nil, m.getJobErr
	}
	for _, j := range m.durableJobs {
		if j.JobID == jobID {
			return &j, nil
		}
	}
	return nil, ErrMonitorNotFound
}

func (m *mockMonitorRepo) ListAuditLogs(_ context.Context, limit, offset int, action *string, _, _ *time.Time) ([]AuditLogRecord, int64, error) {
	filtered := make([]AuditLogRecord, 0)
	for _, l := range m.auditLogs {
		if action != nil && !strings.EqualFold(l.Action, *action) {
			continue
		}
		filtered = append(filtered, l)
	}
	total := int64(len(filtered))
	if offset >= len(filtered) {
		return make([]AuditLogRecord, 0), total, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end], total, nil
}

type mockMonitorAuthz struct {
	members     map[uuid.UUID]bool
	permissions map[string]bool
	infraUsers  map[uuid.UUID]bool
}

func (a *mockMonitorAuthz) IsMember(_ context.Context, userID uuid.UUID) (bool, error) {
	return a.members[userID], nil
}

func (a *mockMonitorAuthz) HasPermission(_ context.Context, userID uuid.UUID, permission string) bool {
	if permission == string(auth.PermissionInfraMonitor) {
		return a.infraUsers[userID]
	}
	return a.permissions[userID.String()+":"+permission]
}

func (a *mockMonitorAuthz) HasScopedPermission(ctx context.Context, userID uuid.UUID, permission string, _ *uuid.UUID) bool {
	return a.HasPermission(ctx, userID, permission)
}

func (a *mockMonitorAuthz) EffectivePermissions(context.Context, uuid.UUID) ([]string, []string, error) {
	return nil, nil, nil
}

func (a *mockMonitorAuthz) GetUsersWithPermission(context.Context, string) ([]uuid.UUID, error) {
	return nil, nil
}
func (a *mockMonitorAuthz) GetManagedDepartmentIDs(context.Context, uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (a *mockMonitorAuthz) IsGlobalManager(context.Context, uuid.UUID) bool {
	return false
}

func setReqContext(r *http.Request, userID uuid.UUID) *http.Request {
	return r.WithContext(httpinfra.WithUserIDForTest(r.Context(), userID))
}

func setInfraReqContext(r *http.Request, userID uuid.UUID) *http.Request {
	return setReqContext(r, userID)
}

func monitorInfraAuthz(users ...uuid.UUID) *mockMonitorAuthz {
	infraUsers := make(map[uuid.UUID]bool, len(users))
	for _, userID := range users {
		infraUsers[userID] = true
	}
	return &mockMonitorAuthz{members: make(map[uuid.UUID]bool), permissions: make(map[string]bool), infraUsers: infraUsers}
}

func TestMonitorHandlersMapRepositoryFailures(t *testing.T) {
	admin := uuid.New()
	handler := MonitorHandler{Repo: &mockMonitorRepo{listAlertsErr: errors.New("monitor unavailable")}, Authorizer: monitorInfraAuthz(admin)}
	req := setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/alerts", nil), admin)
	rec := httptest.NewRecorder()
	handler.ListAlerts(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "monitor unavailable") {
		t.Fatal("response leaked repository error")
	}
}

func TestMonitorOverview_Auth(t *testing.T) {
	userNormal := uuid.New()
	userAdmin := uuid.New()
	userSupport := uuid.New()
	userUnifiedAdmin := uuid.New()
	authz := monitorInfraAuthz(userAdmin, userSupport, userUnifiedAdmin)
	handler := MonitorHandler{Authorizer: authz}

	// 1. Missing user context -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/monitor/overview", nil)
	w := httptest.NewRecorder()
	handler.GetOverview(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}

	// 2. Regular user -> 403
	req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/overview", nil), userNormal)
	w = httptest.NewRecorder()
	handler.GetOverview(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}

	for _, userID := range []uuid.UUID{userAdmin, userSupport, userUnifiedAdmin} {
		req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/overview", nil), userID)
		w = httptest.NewRecorder()
		handler.GetOverview(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 for authorized user, got %d", w.Code)
		}
	}
}

func TestMonitorReliabilityNoObservationsIsUnknown(t *testing.T) {
	now := time.Now()
	r := buildMonitorReliability(0, 0, MonitorMetricWindow{}, now)
	if r.SuccessRate.Value != nil || r.FailureRate.Value != nil || r.SuccessRate.Unknown == nil || r.FailureRate.Unknown == nil {
		t.Fatal("empty observation window must not report success")
	}
}

func TestMonitorOverview_BuildOperationalSnapshot(t *testing.T) {
	handler := MonitorHandler{}
	snapshot, err := handler.buildOperationalSnapshot(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snapshot.Reliability != nil || snapshot.QueueHealth.DepthTotal.Value != nil {
		t.Fatal("unavailable queue must not report measured metrics")
	}
	if snapshot.Quality.DataQuality != "degraded" || snapshot.Quality.Queue.ErrorCode == nil {
		t.Fatal("unavailable queue requires explicit degraded quality and error code")
	}
}

type mockMonitorOutboxRepo struct {
	*mockMonitorRepo
	telemetry MonitorOutboxTelemetry
	err       error
}

func (m *mockMonitorOutboxRepo) GetOutboxTelemetry(_ context.Context) (MonitorOutboxTelemetry, error) {
	if m.err != nil {
		return MonitorOutboxTelemetry{}, m.err
	}
	return m.telemetry, nil
}

func TestMonitorOverview_QueueUnavailableIsNotZero(t *testing.T) {
	oldestQueuedAt := time.Date(2026, 11, 20, 8, 0, 0, 0, time.UTC)
	oldestJobID := uuid.New()
	repo := &mockMonitorOutboxRepo{
		mockMonitorRepo: newMockMonitorRepo(),
		telemetry: MonitorOutboxTelemetry{
			TaskTypeReliability: []MonitorOutboxJobType{
				{TaskType: "ScheduleOfficeCoverageRefresh", Pending: 4, Processing: 1, DeadLetter: 2, Completed: 10},
			},
			OldestQueuedJob: &MonitorOldestJob{JobID: oldestJobID, TaskType: "ScheduleOfficeCoverageRefresh", QueuedAt: &oldestQueuedAt},
		},
	}
	handler := MonitorHandler{Repo: repo}
	snapshot, err := handler.buildOperationalSnapshot(context.Background())
	if err != nil {
		t.Fatalf("buildOperationalSnapshot: %v", err)
	}
	if snapshot.PendingTasks != nil || snapshot.Quality.Queue.Status != "unavailable" {
		t.Fatalf("unavailable queue reported as measured: %+v", snapshot.Quality)
	}
	assertIsolatedOutboxTelemetry(t, snapshot, oldestJobID)
	if snapshot.Dependencies.OutboxSweeper.Status != "unavailable" {
		t.Fatalf("backlog does not establish sweeper health: %+v", snapshot.Dependencies.OutboxSweeper)
	}
}

func assertIsolatedOutboxTelemetry(t *testing.T, snapshot MonitorOperationalSnapshot, oldestJobID uuid.UUID) {
	t.Helper()
	if snapshot.Outbox.Status != "available" || snapshot.Outbox.Source != "postgres.outbox_jobs" || len(snapshot.Outbox.TaskTypeReliability) != 1 || snapshot.Outbox.TaskTypeReliability[0].DeadLetter != 2 {
		t.Fatalf("unexpected outbox telemetry: %+v", snapshot.Outbox)
	}
	if len(snapshot.JobTypeStats) != 0 || snapshot.OldestQueuedJob != nil || snapshot.Outbox.OldestQueuedJob == nil || snapshot.Outbox.OldestQueuedJob.JobID != oldestJobID {
		t.Fatalf("outbox data mixed with other queues: %+v", snapshot)
	}
}

func TestMonitorOverview_OutboxUnavailable(t *testing.T) {
	repo := &mockMonitorOutboxRepo{mockMonitorRepo: newMockMonitorRepo(), err: errors.New("db timeout")}
	handler := MonitorHandler{Repo: repo}
	errSnap, err := handler.buildOperationalSnapshot(context.Background())
	if err != nil {
		t.Fatalf("buildOperationalSnapshot on error: %v", err)
	}
	if errSnap.Outbox.Status != "unavailable" || errSnap.Outbox.ErrorCode == nil || *errSnap.Outbox.ErrorCode != "OUTBOX_TELEMETRY_UNAVAILABLE" {
		t.Fatalf("expected explicit outbox error: %+v", errSnap.Outbox)
	}
	if errSnap.Dependencies.OutboxSweeper.Status != "unavailable" {
		t.Fatalf("expected unavailable outbox health on error, got %+v", errSnap.Dependencies.OutboxSweeper)
	}
}

func TestMonitorJobs_Validation(t *testing.T) {
	admin := uuid.New()
	handler := MonitorHandler{Authorizer: monitorInfraAuthz(admin)}

	// Invalid status
	req := setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/jobs?status=bogus", nil), admin)
	w := httptest.NewRecorder()
	handler.GetMonitorJobs(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad status, got %d", w.Code)
	}

	// Overlong search (>64)
	req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/jobs?search="+strings.Repeat("a", 65), nil), admin)
	w = httptest.NewRecorder()
	handler.GetMonitorJobs(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for overlong search, got %d", w.Code)
	}

	// Invalid state
	req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/jobs?state=nonexistent", nil), admin)
	w = httptest.NewRecorder()
	handler.GetMonitorJobs(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad state, got %d", w.Code)
	}

	// Valid request
	req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/jobs?status=pending&state=queued", nil), admin)
	w = httptest.NewRecorder()
	handler.GetMonitorJobs(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestMonitorCorrelations_Validation(t *testing.T) {
	admin := uuid.New()
	handler := MonitorHandler{Authorizer: monitorInfraAuthz(admin)}

	// Both empty -> 400
	req := setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/correlations", nil), admin)
	w := httptest.NewRecorder()
	handler.GetMonitorCorrelations(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when both empty, got %d", w.Code)
	}

	// Both provided -> 400
	req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/correlations?request_id="+uuid.NewString()+"&trace_id=trace-1", nil), admin)
	w = httptest.NewRecorder()
	handler.GetMonitorCorrelations(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when both provided, got %d", w.Code)
	}

	// Invalid UUID request_id -> 400
	req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/correlations?request_id=not-a-uuid", nil), admin)
	w = httptest.NewRecorder()
	handler.GetMonitorCorrelations(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad uuid, got %d", w.Code)
	}

	// Invalid trace_id chars -> 400
	req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/correlations?trace_id=trace%20with%20spaces", nil), admin)
	w = httptest.NewRecorder()
	handler.GetMonitorCorrelations(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad trace_id chars, got %d", w.Code)
	}

	// Valid trace_id -> 200
	req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/correlations?trace_id=valid-trace_123.abc", nil), admin)
	w = httptest.NewRecorder()
	handler.GetMonitorCorrelations(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid trace_id, got %d", w.Code)
	}
}

func TestMonitorStream_SSE(t *testing.T) {
	admin := uuid.New()
	handler := MonitorHandler{Authorizer: monitorInfraAuthz(admin)}

	ctx, cancel := context.WithCancel(context.Background())
	req := setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/stream", nil).WithContext(ctx), admin)
	w := httptest.NewRecorder()

	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	handler.Stream(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "event: monitor-update") {
		t.Fatalf("expected event: monitor-update in body, got: %s", body)
	}
}

func TestMonitorAlerts_CRUD_And_Permissions(t *testing.T) {
	repo := newMockMonitorRepo()
	admin := uuid.New()
	regular := uuid.New()
	authz := monitorInfraAuthz(admin)
	handler := MonitorHandler{Repo: repo, Authorizer: authz}

	alertID := uuid.New()
	now := time.Now().UTC()
	repo.alerts[alertID] = MonitorAlertResponse{
		ID:              alertID,
		AlertType:       "queue_pressure",
		Severity:        "critical",
		Status:          "active",
		Title:           "Queue pressure critical",
		Summary:         "Queue high depth exceeded 1000",
		Source:          "worker.queue",
		FirstSeenAt:     now,
		LastSeenAt:      now,
		OccurrenceCount: 1,
	}

	req := setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/alerts", nil), admin)
	w := httptest.NewRecorder()
	handler.ListAlerts(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/alerts/"+alertID.String(), nil), admin)
	req.SetPathValue("alert_id", alertID.String())
	w = httptest.NewRecorder()
	handler.GetAlert(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// 3. Regular user -> 403
	ackBody := `{"reason":"Investigating incident"}`
	req = setInfraReqContext(httptest.NewRequest(http.MethodPost, "/api/v1/monitor/alerts/"+alertID.String()+"/acknowledge", strings.NewReader(ackBody)), regular)
	req.SetPathValue("alert_id", alertID.String())
	w = httptest.NewRecorder()
	handler.AcknowledgeAlert(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for regular user acknowledge, got %d", w.Code)
	}

	// 4. Acknowledge with PlatformAdmin -> 200 OK
	req = setInfraReqContext(httptest.NewRequest(http.MethodPost, "/api/v1/monitor/alerts/"+alertID.String()+"/acknowledge", strings.NewReader(ackBody)), admin)
	req.SetPathValue("alert_id", alertID.String())
	w = httptest.NewRecorder()
	handler.AcknowledgeAlert(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for Admin acknowledge, got %d", w.Code)
	}

	// 5. Idempotent acknowledge -> 200 OK
	req = setInfraReqContext(httptest.NewRequest(http.MethodPost, "/api/v1/monitor/alerts/"+alertID.String()+"/acknowledge", strings.NewReader(ackBody)), admin)
	req.SetPathValue("alert_id", alertID.String())
	w = httptest.NewRecorder()
	handler.AcknowledgeAlert(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for idempotent acknowledge, got %d", w.Code)
	}

	// 6. Regular user -> 403
	resBody := `{"reason":"Issue resolved"}`
	req = setInfraReqContext(httptest.NewRequest(http.MethodPost, "/api/v1/monitor/alerts/"+alertID.String()+"/resolve", strings.NewReader(resBody)), regular)
	req.SetPathValue("alert_id", alertID.String())
	w = httptest.NewRecorder()
	handler.ResolveAlert(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for regular user resolve, got %d", w.Code)
	}

	// 7. Resolve with PlatformAdmin -> 200 OK
	req = setInfraReqContext(httptest.NewRequest(http.MethodPost, "/api/v1/monitor/alerts/"+alertID.String()+"/resolve", strings.NewReader(resBody)), admin)
	req.SetPathValue("alert_id", alertID.String())
	w = httptest.NewRecorder()
	handler.ResolveAlert(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for Admin resolve, got %d", w.Code)
	}

	// 8. Subsequent acknowledge on resolved alert -> 409 Conflict!
	req = setInfraReqContext(httptest.NewRequest(http.MethodPost, "/api/v1/monitor/alerts/"+alertID.String()+"/acknowledge", strings.NewReader(ackBody)), admin)
	req.SetPathValue("alert_id", alertID.String())
	w = httptest.NewRecorder()
	handler.AcknowledgeAlert(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for acknowledge on resolved alert, got %d", w.Code)
	}
}

func TestAuditLogs(t *testing.T) {
	userNoPerm := uuid.New()
	userWithPerm := uuid.New()

	authz := &mockMonitorAuthz{
		members: map[uuid.UUID]bool{
			userNoPerm:   true,
			userWithPerm: true,
		},
		permissions: map[string]bool{
			userWithPerm.String() + ":" + string(auth.PermissionAuditLogsRead): true,
		},
		infraUsers: map[uuid.UUID]bool{},
	}
	repo := newMockMonitorRepo()
	repo.auditLogs = append(repo.auditLogs, AuditLogRecord{
		ID:        uuid.New(),
		Action:    "member.invite",
		CreatedAt: time.Now().UTC(),
	})

	handler := MonitorHandler{
		Repo:       repo,
		Authorizer: authz,
	}

	// 1. User without permission -> 403
	req := setReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/audit-logs", nil), userNoPerm)
	w := httptest.NewRecorder()
	handler.GetAuditLogs(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}

	// 2. User with permission -> 200
	req = setReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/audit-logs", nil), userWithPerm)
	w = httptest.NewRecorder()
	handler.GetAuditLogs(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp PaginatedAuditLogs
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Total != 1 || len(resp.Data) != 1 {
		t.Fatalf("expected 1 audit log record, got %d", resp.Total)
	}
}

func TestJobStatus(t *testing.T) {
	user := uuid.New()
	nonMember := uuid.New()

	authz := &mockMonitorAuthz{
		members:     map[uuid.UUID]bool{user: true},
		permissions: map[string]bool{},
		infraUsers:  map[uuid.UUID]bool{},
	}

	handler := MonitorHandler{
		Authorizer: authz,
	}

	// Non-member -> 403
	req := setReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/jobs/"+uuid.NewString(), nil), nonMember)
	req.SetPathValue("job_id", uuid.NewString())
	w := httptest.NewRecorder()
	handler.GetJobStatus(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-member, got %d", w.Code)
	}
}
func TestDurableMonitorJob(t *testing.T) {
	user := uuid.New()
	jobID := uuid.New()

	authz := &mockMonitorAuthz{
		members: map[uuid.UUID]bool{user: true},
	}
	repo := newMockMonitorRepo()
	repo.durableJobs = append(repo.durableJobs, MonitorInfraJobRecord{
		JobID:     jobID,
		TaskType:  "payroll_calc",
		Priority:  "high",
		State:     "completed",
		CreatedAt: time.Now().UTC(),
	})

	handler := MonitorHandler{
		Repo:       repo,
		Authorizer: authz,
	}

	// 1. Not found -> 404
	req := setReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/jobs/"+uuid.NewString(), nil), user)
	req.SetPathValue("job_id", uuid.NewString())
	w := httptest.NewRecorder()
	handler.GetMonitorJob(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}

	// 2. Found -> 200
	req = setReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/jobs/"+jobID.String(), nil), user)
	req.SetPathValue("job_id", jobID.String())
	w = httptest.NewRecorder()
	handler.GetMonitorJob(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func assertMonitorWireError(t *testing.T, w *httptest.ResponseRecorder, wantStatus int, wantCode apperror.ErrorCode, wantKey string) {
	t.Helper()
	if w.Code != wantStatus {
		t.Fatalf("status = %d, want %d", w.Code, wantStatus)
	}
	var env apperror.WireErrorEnvelope
	if err := json.NewDecoder(w.Body).Decode(&env); err != nil {
		t.Fatalf("decode wire error: %v", err)
	}
	if env.Error.Code != wantCode || env.Error.Message != apperror.Translate("en", wantKey) {
		t.Fatalf("envelope = %+v, want %s %s", env, wantCode, wantKey)
	}
	if wantStatus == http.StatusInternalServerError && strings.Contains(env.Error.Message, "secret") {
		t.Fatalf("500 response leaked internal error: %q", env.Error.Message)
	}
}

func TestMonitorGetAlertErrorContract(t *testing.T) {
	admin := uuid.New()
	authz := monitorInfraAuthz(admin)
	id := uuid.NewString()

	repo := newMockMonitorRepo()
	handler := MonitorHandler{Repo: repo, Authorizer: authz}
	req := setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/alerts/"+id+"?lang=en", nil), admin)
	req.SetPathValue("alert_id", id)
	w := httptest.NewRecorder()
	handler.GetAlert(w, req)
	assertMonitorWireError(t, w, http.StatusNotFound, apperror.CodeNotFound, apperror.KeyNotFound)

	repo.getAlertErr = errors.New("secret sql detail")
	req = setInfraReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/alerts/"+id+"?lang=en", nil), admin)
	req.SetPathValue("alert_id", id)
	w = httptest.NewRecorder()
	handler.GetAlert(w, req)
	assertMonitorWireError(t, w, http.StatusInternalServerError, apperror.CodeInternalError, apperror.KeyInternal)
}

func TestMonitorGetJobErrorContract(t *testing.T) {
	admin := uuid.New()
	authz := monitorInfraAuthz(admin)
	authz.members = map[uuid.UUID]bool{admin: true}
	id := uuid.NewString()

	repo := newMockMonitorRepo()
	handler := MonitorHandler{Repo: repo, Authorizer: authz}
	req := setReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/jobs/"+id+"?lang=en", nil), admin)
	req.SetPathValue("job_id", id)
	w := httptest.NewRecorder()
	handler.GetMonitorJob(w, req)
	assertMonitorWireError(t, w, http.StatusNotFound, apperror.CodeNotFound, apperror.KeyJobNotFound)

	repo.getJobErr = errors.New("secret pg detail")
	req = setReqContext(httptest.NewRequest(http.MethodGet, "/api/v1/monitor/jobs/"+id+"?lang=en", nil), admin)
	req.SetPathValue("job_id", id)
	w = httptest.NewRecorder()
	handler.GetMonitorJob(w, req)
	assertMonitorWireError(t, w, http.StatusInternalServerError, apperror.CodeInternalError, apperror.KeyInternal)
}

func TestMonitorMutateAlertErrorContract(t *testing.T) {
	admin := uuid.New()
	authz := monitorInfraAuthz(admin)
	id := uuid.NewString()
	repo := newMockMonitorRepo()
	handler := MonitorHandler{Repo: repo, Authorizer: authz}

	call := func(action string, body string) *httptest.ResponseRecorder {
		req := setInfraReqContext(httptest.NewRequest(http.MethodPost, "/api/v1/monitor/alerts/"+id+"/"+action+"?lang=en", strings.NewReader(body)), admin)
		req.SetPathValue("alert_id", id)
		w := httptest.NewRecorder()
		if action == "acknowledge" {
			handler.AcknowledgeAlert(w, req)
		} else {
			handler.ResolveAlert(w, req)
		}
		return w
	}

	assertMonitorWireError(t, call("acknowledge", `{"reason":"check"}`), http.StatusNotFound, apperror.CodeNotFound, apperror.KeyNotFound)

	repo.mutateErr = ErrMonitorConflict
	assertMonitorWireError(t, call("resolve", `{"reason":"done"}`), http.StatusConflict, apperror.CodeConflict, apperror.KeyConflict)

	repo.mutateErr = errors.New("secret db failure")
	assertMonitorWireError(t, call("resolve", `{"reason":"done"}`), http.StatusInternalServerError, apperror.CodeInternalError, apperror.KeyInternal)
}
