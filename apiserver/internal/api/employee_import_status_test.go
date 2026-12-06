package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/vkaylee/leeattend/apiserver/internal/auth"
	httpinfra "github.com/vkaylee/leeattend/apiserver/internal/infra/http"
)

type importStatusFixture struct {
	mockImportRepo
	owner  uuid.UUID
	job    uuid.UUID
	status string
	calls  int
}

func (f *importStatusFixture) GetEmployeeImportStatus(_ context.Context, job, actor uuid.UUID) (string, int, error) {
	f.calls++
	if job != f.job || actor != f.owner {
		return "", 0, ErrNotFound
	}
	return f.status, 3, nil
}

func TestImportStatusAuthorizationAndCommittedResult(t *testing.T) {
	owner, other, job := uuid.New(), uuid.New(), uuid.New()
	for _, tc := range []struct {
		name       string
		actor      uuid.UUID
		permission bool
		status     string
		want       int
		result     bool
	}{
		{"denied", owner, false, "completed", http.StatusForbidden, false},
		{"other requester", other, true, "completed", http.StatusNotFound, false},
		{"pending", owner, true, "pending", http.StatusOK, false},
		{"processing", owner, true, "processing", http.StatusOK, false},
		{"completed", owner, true, "completed", http.StatusOK, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &importStatusFixture{owner: owner, job: job, status: tc.status}
			h := EmployeeImportHandler{Repository: repo, Authorizer: employeeSliceAuthorizer{perms: map[string]bool{string(auth.PermissionEmployeesUpload): tc.permission}}}
			req := httptest.NewRequest(http.MethodGet, "/api/v1/employee-import-jobs/"+job.String(), nil)
			req.SetPathValue("job_id", job.String())
			req = req.WithContext(httpinfra.WithUserIDForTest(req.Context(), tc.actor))
			w := httptest.NewRecorder()
			h.GetImportJobStatus(w, req)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d", w.Code, tc.want)
			}
			if !tc.permission && repo.calls != 0 {
				t.Fatal("unauthorized request reached repository")
			}
			if w.Code == http.StatusOK {
				assertImportStatusResult(t, w.Body.Bytes(), tc.result)
			}
		})
	}
}

func TestImportStatusRejectsInvalidUUID(t *testing.T) {
	repo := &importStatusFixture{}
	h := EmployeeImportHandler{Repository: repo, Authorizer: employeeSliceAuthorizer{perms: map[string]bool{string(auth.PermissionEmployeesUpload): true}}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/employee-import-jobs/invalid", nil)
	req.SetPathValue("job_id", "invalid")
	req = req.WithContext(httpinfra.WithUserIDForTest(req.Context(), uuid.New()))
	w := httptest.NewRecorder()
	h.GetImportJobStatus(w, req)
	if w.Code != http.StatusBadRequest || repo.calls != 0 {
		t.Fatalf("status=%d repository calls=%d", w.Code, repo.calls)
	}
}

func assertImportStatusResult(t *testing.T, body []byte, completed bool) {
	t.Helper()
	var response struct {
		Result *struct {
			SuccessCount int `json:"success_count"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatal(err)
	}
	if completed {
		if response.Result == nil || response.Result.SuccessCount != 3 {
			t.Fatal("completed count unavailable")
		}
	} else if response.Result != nil {
		t.Fatal("uncommitted count exposed")
	}
}
