package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
	httpinfra "github.com/vkaylee/leeattend/apiserver/internal/infra/http"
)

func TestShiftPreviewPermissionsAndValidation(t *testing.T) {
	userID := uuid.New()
	valid := `{"intervals":[{"start_time":"08:00:00","end_time":"17:00:00"}]}`
	tests := []struct {
		name       string
		permission string
		body       string
		identity   bool
		want       int
	}{
		{"create", "shifts:create", valid, true, http.StatusOK},
		{"update only", "shifts:update", valid, true, http.StatusOK},
		{"other permission", "shifts:read", valid, true, http.StatusForbidden},
		{"missing identity", "shifts:create", valid, false, http.StatusForbidden},
		{"empty", "shifts:create", `{"intervals":[]}`, true, http.StatusBadRequest},
		{"bad clock", "shifts:create", `{"intervals":[{"start_time":"bad","end_time":"17:00:00"}]}`, true, http.StatusBadRequest},
		{"missing offset", "shifts:create", `{"intervals":[{"start_time":"22:00:00","end_time":"06:00:00"}]}`, true, http.StatusBadRequest},
		{"negative offset", "shifts:create", `{"intervals":[{"start_time":"08:00:00","end_time":"17:00:00","start_day_offset":-1}]}`, true, http.StatusUnprocessableEntity},
		{"huge offset", "shifts:create", `{"intervals":[{"start_time":"08:00:00","end_time":"17:00:00","end_day_offset":9223372036854775807,"break_start":"12:00:00","break_end":"13:00:00"}]}`, true, http.StatusUnprocessableEntity},
		{"bad break", "shifts:create", `{"intervals":[{"start_time":"08:00:00","end_time":"17:00:00","break_start":"12:00:00"}]}`, true, http.StatusBadRequest},
		{"oversized body", "shifts:create", `{"intervals":[],"padding":"` + strings.Repeat("x", 1<<20) + `"}`, true, http.StatusBadRequest},
		{"100 intervals", "shifts:create", `{"intervals":[` + strings.Repeat(`{"start_time":"08:00:00","end_time":"17:00:00"},`, 99) + `{"start_time":"08:00:00","end_time":"17:00:00"}]}`, true, http.StatusOK},
		{"too many intervals", "shifts:create", `{"intervals":[` + strings.Repeat(`{"start_time":"08:00:00","end_time":"17:00:00"},`, 100) + `{"start_time":"08:00:00","end_time":"17:00:00"}]}`, true, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := ShiftHandler{Authorizer: testAuthorizer{permissions: map[string]bool{userID.String() + ":" + tt.permission: true}}}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/shifts/preview", strings.NewReader(tt.body))
			if tt.identity {
				req = req.WithContext(httpinfra.WithUserIDForTest(req.Context(), userID))
			}
			rec := httptest.NewRecorder()
			handler.Preview(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestShiftPreviewCalculations(t *testing.T) {
	tests := []struct{ name, body, want string }{
		{"fixed duration", `{"intervals":[{"start_time":"08:00:00","end_time":"17:00:00","break_duration_minutes":30}]}`, `{"expected_punches":2,"total_duration_minutes":540,"total_break_minutes":30,"total_work_minutes":510,"intervals":[{"duration_minutes":540,"break_minutes":30,"work_minutes":510,"expected_punches":2,"break_label":"scheduled"}]}`},
		{"overnight fixed window", `{"intervals":[{"start_time":"22:00:00","end_time":"06:00:00","end_day_offset":1,"break_start":"01:00:00","break_end":"01:45:00","break_duration_minutes":10}]}`, `{"expected_punches":2,"total_duration_minutes":480,"total_break_minutes":45,"total_work_minutes":435,"intervals":[{"duration_minutes":480,"break_minutes":45,"work_minutes":435,"expected_punches":2,"break_label":"scheduled"}]}`},
		{"split and required", `{"intervals":[{"start_time":"08:00:00","end_time":"12:00:00"},{"start_time":"13:00:00","end_time":"17:00:00","break_punch_mode":"required"}]}`, `{"expected_punches":6,"total_duration_minutes":480,"total_break_minutes":null,"total_work_minutes":null,"intervals":[{"duration_minutes":240,"break_minutes":0,"work_minutes":240,"expected_punches":2,"break_label":"scheduled"},{"duration_minutes":240,"break_minutes":null,"work_minutes":null,"expected_punches":4,"break_label":"actual"}]}`},
		{"required window", `{"intervals":[{"start_time":"08:00:00","end_time":"17:00:00","break_punch_mode":"required","break_start":"12:00:00","break_end":"13:00:00"}]}`, `{"expected_punches":4,"total_duration_minutes":540,"total_break_minutes":null,"total_work_minutes":null,"intervals":[{"duration_minutes":540,"break_minutes":null,"work_minutes":null,"expected_punches":4,"break_label":"actual"}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := ShiftHandler{Authorizer: mockAttendanceAuthorizer{allowed: true}}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/shifts/preview", strings.NewReader(tt.body))
			req = req.WithContext(httpinfra.WithUserIDForTest(req.Context(), uuid.New()))
			rec := httptest.NewRecorder()
			handler.Preview(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
			}
			var got, want any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tt.want), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %s; want %s", rec.Body.String(), tt.want)
			}
		})
	}
}
