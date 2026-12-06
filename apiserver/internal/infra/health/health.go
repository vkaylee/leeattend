package health

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
)

type Status string

const (
	StatusHealthy   Status = "healthy"
	StatusUnhealthy Status = "unhealthy"
)

type Response struct {
	Status        Status            `json:"status"`
	Version       string            `json:"version"`
	UptimeSeconds int64             `json:"uptime_seconds"`
	Checks        map[string]string `json:"checks,omitempty"`
}

type Database interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

type Handler struct {
	version   string
	startTime time.Time
	db        Database
	isLive    atomic.Bool
}

func NewHandler(version string, db Database) *Handler {
	h := &Handler{version: version, startTime: time.Now().UTC(), db: db}
	h.isLive.Store(true)
	return h
}

func (h *Handler) SetLive(live bool) { h.isLive.Store(live) }

// Liveness does not depend on database availability.
func (h *Handler) Liveness(w http.ResponseWriter, _ *http.Request) {
	status, code := StatusHealthy, http.StatusOK
	if !h.isLive.Load() {
		status, code = StatusUnhealthy, http.StatusServiceUnavailable
	}
	writeJSON(w, code, Response{Status: status, Version: h.version, UptimeSeconds: h.uptime()})
}

// Readiness checks the required PostgreSQL dependency, failing closed if absent.
func (h *Handler) Readiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	checks := map[string]string{"database": "error"}
	status, code := StatusUnhealthy, http.StatusServiceUnavailable
	if h.db != nil {
		var one int
		if err := h.db.QueryRow(ctx, "SELECT 1").Scan(&one); err == nil && one == 1 {
			checks["database"] = "ok"
			status, code = StatusHealthy, http.StatusOK
		}
	}
	writeJSON(w, code, Response{Status: status, Version: h.version, UptimeSeconds: h.uptime(), Checks: checks})
}

func (h *Handler) uptime() int64 {
	seconds := int64(time.Since(h.startTime).Seconds())
	if seconds < 0 {
		return 0
	}
	return seconds
}

func writeJSON(w http.ResponseWriter, status int, value Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
