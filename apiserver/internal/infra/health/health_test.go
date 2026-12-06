package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"
)

type healthRow struct{ err error }

func (r healthRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	*(dest[0].(*int)) = 1
	return nil
}

type healthDB struct {
	err      error
	deadline bool
}

func (db *healthDB) QueryRow(ctx context.Context, _ string, _ ...any) pgx.Row {
	_, db.deadline = ctx.Deadline()
	return healthRow{err: db.err}
}

func TestHealthReadinessDatabase(t *testing.T) {
	for _, dependencyError := range []error{nil, errors.New("database unavailable")} {
		db := &healthDB{err: dependencyError}
		recorder := httptest.NewRecorder()
		NewHandler("test", db).Readiness(recorder, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
		want := http.StatusOK
		if dependencyError != nil {
			want = http.StatusServiceUnavailable
		}
		if recorder.Code != want || !db.deadline {
			t.Fatalf("readiness status=%d want=%d deadline=%v", recorder.Code, want, db.deadline)
		}
	}
}

func TestHealthLiveness(t *testing.T) {
	h := NewHandler("1.0.0", nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()

	h.Liveness(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var res Response
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode json: %v", err)
	}

	if res.Status != StatusHealthy {
		t.Errorf("expected healthy, got %s", res.Status)
	}
	if res.Version != "1.0.0" {
		t.Errorf("expected 1.0.0, got %s", res.Version)
	}
}

func TestHealthReadiness_MissingDatabaseFailsClosed(t *testing.T) {
	h := NewHandler("1.0.0", nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health/ready", nil)
	rec := httptest.NewRecorder()

	h.Readiness(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}

	var res Response
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode json: %v", err)
	}

	if res.Status != StatusUnhealthy || res.Checks["database"] != "error" {
		t.Errorf("missing database reported ready: %+v", res)
	}
	if len(res.Checks) != 1 {
		t.Fatalf("expected database dependency only, got %+v", res.Checks)
	}
}

func TestHealthLiveness_ShuttingDown(t *testing.T) {
	h := NewHandler("1.0.0", nil)
	h.SetLive(false)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()

	h.Liveness(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 during shutdown, got %d", rec.Code)
	}
}
