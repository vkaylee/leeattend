package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	httpinfra "github.com/vkaylee/leeattend/apiserver/internal/infra/http"
)

type mockWorkSegmentRepository struct{}

func (m *mockWorkSegmentRepository) ListSegments(_ context.Context, _ WorkSegmentFilter, _, _ int) (WorkSegmentListResponse, error) {
	return WorkSegmentListResponse{Segments: []WorkSegment{}, TotalCount: 0}, nil
}

func (m *mockWorkSegmentRepository) GetSegment(_ context.Context, segmentID uuid.UUID) (WorkSegment, error) {
	return WorkSegment{ID: segmentID}, nil
}

func TestWorkSegmentHandlerListRequiresPermission(t *testing.T) {
	handler := WorkSegmentHandler{Repository: &mockWorkSegmentRepository{}, Authorizer: mockAttendanceAuthorizer{allowed: false}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/work-segments", nil)
	req = req.WithContext(httpinfra.WithUserIDForTest(req.Context(), uuid.New()))
	rec := httptest.NewRecorder()
	handler.List(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}
