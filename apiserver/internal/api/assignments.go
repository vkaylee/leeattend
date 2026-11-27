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
	httpinfra "github.com/vkaylee/leeattend/apiserver/internal/infra/http"
)

type AssignmentStatus string

const (
	AssignmentStatusActive    AssignmentStatus = "active"
	AssignmentStatusCompleted AssignmentStatus = "completed"
	AssignmentStatusCancelled AssignmentStatus = "cancelled"
)

func (s AssignmentStatus) valid() bool {
	return s == AssignmentStatusActive || s == AssignmentStatusCompleted || s == AssignmentStatusCancelled
}

type EmployeeAssignment struct {
	ID             uuid.UUID        `json:"id"`
	HomeLocationID uuid.UUID        `json:"home_location_id"`
	HostLocationID uuid.UUID        `json:"host_location_id"`
	StartDate      string           `json:"start_date"`
	EndDate        *string          `json:"end_date"`
	Reason         *string          `json:"reason"`
	Status         AssignmentStatus `json:"status"`
	CreatedAt      string           `json:"created_at"`
	UpdatedAt      string           `json:"updated_at"`
	EmploymentID   uuid.UUID        `json:"employment_id"`
}

type EmployeeAssignmentWithEmployee struct {
	EmployeeAssignment
	EmployeeID       uuid.UUID `json:"employee_id"`
	EmployeeName     string    `json:"employee_name"`
	EmployeeCode     string    `json:"employee_code"`
	HomeLocationName string    `json:"home_location_name"`
	HostLocationName string    `json:"host_location_name"`
}

type CreateEmployeeAssignmentRequest struct {
	HostLocationID uuid.UUID `json:"host_location_id"`
	StartDate      string    `json:"start_date"`
	EndDate        *string   `json:"end_date"`
	Reason         *string   `json:"reason"`
}

// UpdateEmployeeAssignmentRequest preserves omitted nullable fields and clears them on explicit null.
type UpdateEmployeeAssignmentRequest struct {
	EndDate        **string          `json:"end_date"`
	Status         *AssignmentStatus `json:"status"`
	Reason         **string          `json:"reason"`
	EndDatePresent bool              `json:"-"`
	ReasonPresent  bool              `json:"-"`
}

func (r *UpdateEmployeeAssignmentRequest) UnmarshalJSON(data []byte) error {
	type plain UpdateEmployeeAssignmentRequest
	var value plain
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for key := range fields {
		if key != "end_date" && key != "status" && key != "reason" {
			return fmt.Errorf("json: unknown field %q", key)
		}
	}
	*r = UpdateEmployeeAssignmentRequest(value)
	_, r.EndDatePresent = fields["end_date"]
	_, r.ReasonPresent = fields["reason"]
	return nil
}

type AssignmentRuleConditions struct {
	DepartmentID      *uuid.UUID `json:"department_id"`
	EmployeeIDNumbers []string   `json:"employee_id_numbers"`
	Tags              []string   `json:"tags"`
	LocationID        *uuid.UUID `json:"location_id"`
	EmployerID        *uuid.UUID `json:"employer_id"`
}

type AssignmentRuleFilter struct {
	ScopeTier    string
	EmploymentID *uuid.UUID
}

type AssignmentRule struct {
	ID            uuid.UUID                `json:"id"`
	VersionID     uuid.UUID                `json:"version_id"`
	VersionNumber int                      `json:"version_number"`
	ScopeTier     string                   `json:"scope_tier"`
	SelectorType  string                   `json:"selector_type"`
	EmploymentID  *uuid.UUID               `json:"employment_id"`
	ActionType    string                   `json:"action_type"`
	TemplateIDs   []uuid.UUID              `json:"template_ids"`
	PatternID     *uuid.UUID               `json:"pattern_id"`
	AnchorDate    *string                  `json:"anchor_date"`
	Name          string                   `json:"name"`
	Priority      int                      `json:"priority"`
	Conditions    AssignmentRuleConditions `json:"conditions"`
	IsActive      bool                     `json:"is_active"`
	Reason        *string                  `json:"reason,omitempty"`
	CreatedAt     string                   `json:"created_at"`
	UpdatedAt     string                   `json:"updated_at"`
	StartDate     *string                  `json:"start_date"`
	EndDate       *string                  `json:"end_date"`
}

type AssignmentRuleVersion struct {
	ID            uuid.UUID                `json:"id"`
	RuleID        uuid.UUID                `json:"rule_id"`
	VersionNumber int                      `json:"version_number"`
	EffectiveFrom string                   `json:"effective_from"`
	EffectiveTo   *string                  `json:"effective_to"`
	Priority      int                      `json:"priority"`
	SelectorType  string                   `json:"selector_type"`
	EmploymentID  *uuid.UUID               `json:"employment_id"`
	Conditions    AssignmentRuleConditions `json:"conditions"`
	ActionType    string                   `json:"action_type"`
	TemplateIDs   []uuid.UUID              `json:"template_ids"`
	PatternID     *uuid.UUID               `json:"pattern_id"`
	AnchorDate    *string                  `json:"anchor_date"`
	Status        string                   `json:"status"`
	CreatedBy     *uuid.UUID               `json:"created_by"`
	Reason        *string                  `json:"reason,omitempty"`
	CreatedAt     string                   `json:"created_at"`
}

type CreateAssignmentRuleRequest struct {
	ScopeTier    string                   `json:"scope_tier"`
	EmploymentID *uuid.UUID               `json:"employment_id"`
	ActionType   string                   `json:"action_type"`
	TemplateIDs  []uuid.UUID              `json:"template_ids"`
	PatternID    *uuid.UUID               `json:"pattern_id"`
	AnchorDate   *string                  `json:"anchor_date"`
	Name         string                   `json:"name"`
	Priority     int                      `json:"priority"`
	Conditions   AssignmentRuleConditions `json:"conditions"`
	StartDate    *string                  `json:"start_date"`
	EndDate      *string                  `json:"end_date"`
	Reason       *string                  `json:"reason"`
}

type UpdateAssignmentRuleRequest struct {
	EmploymentID         **uuid.UUID               `json:"employment_id"`
	ActionType           *string                   `json:"action_type"`
	TemplateIDs          []uuid.UUID               `json:"template_ids"`
	PatternID            **uuid.UUID               `json:"pattern_id"`
	AnchorDate           **string                  `json:"anchor_date"`
	Name                 *string                   `json:"name"`
	Priority             *int                      `json:"priority"`
	Conditions           *AssignmentRuleConditions `json:"conditions"`
	IsActive             *bool                     `json:"is_active"`
	MaxConcurrentWorkers *int                      `json:"max_concurrent_workers"`
	StartDate            **string                  `json:"start_date"`
	EndDate              **string                  `json:"end_date"`
	Reason               **string                  `json:"reason"`
	EmploymentIDPresent  bool                      `json:"-"`
	TemplateIDsPresent   bool                      `json:"-"`
	PatternIDPresent     bool                      `json:"-"`
	AnchorDatePresent    bool                      `json:"-"`
	StartDatePresent     bool                      `json:"-"`
	EndDatePresent       bool                      `json:"-"`
	ReasonPresent        bool                      `json:"-"`
}

func (r *UpdateAssignmentRuleRequest) UnmarshalJSON(data []byte) error {
	type plain UpdateAssignmentRuleRequest
	var value plain
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	allowed := map[string]bool{
		"employment_id":          true,
		"action_type":            true,
		"template_ids":           true,
		"pattern_id":             true,
		"anchor_date":            true,
		"name":                   true,
		"priority":               true,
		"conditions":             true,
		"is_active":              true,
		"max_concurrent_workers": true,
		"start_date":             true,
		"end_date":               true,
		"reason":                 true,
	}
	for key := range fields {
		if !allowed[key] {
			return fmt.Errorf("json: unknown field %q", key)
		}
	}
	*r = UpdateAssignmentRuleRequest(value)
	_, r.EmploymentIDPresent = fields["employment_id"]
	_, r.TemplateIDsPresent = fields["template_ids"]
	_, r.PatternIDPresent = fields["pattern_id"]
	_, r.AnchorDatePresent = fields["anchor_date"]
	_, r.StartDatePresent = fields["start_date"]
	_, r.EndDatePresent = fields["end_date"]
	_, r.ReasonPresent = fields["reason"]
	return nil
}

type AssignmentHistory struct {
	ID             uuid.UUID `json:"id"`
	EmployeeID     uuid.UUID `json:"employee_id"`
	EmployeeName   string    `json:"employee_name"`
	AssignmentType string    `json:"assignment_type"`
	ShiftName      *string   `json:"shift_name"`
	DateRange      string    `json:"date_range"`
	CreatedAt      string    `json:"created_at"`
}

type PaginatedAssignmentHistory struct {
	Data      []AssignmentHistory `json:"data"`
	Total     int64               `json:"total"`
	Page      int                 `json:"page"`
	Limit     int                 `json:"limit"`
	Truncated *bool               `json:"truncated"`
}

var (
	ErrEmployeeAssignmentNotFound = errors.New("employee assignment: not found")
	ErrHomeHostLocationSame       = errors.New("employee assignment: home and host locations are the same")
	ErrAssignmentRuleNotFound     = errors.New("assignment rule: not found")
	ErrAssignmentRuleValidation   = errors.New("assignment rule: validation failed")
)

type ActiveEmployment struct {
	ID                uuid.UUID
	PrimaryLocationID *uuid.UUID
}

type EmployeeAssignmentRepository interface {
	ListAssignments(context.Context) ([]EmployeeAssignmentWithEmployee, error)
	ListEmployeeAssignments(context.Context, uuid.UUID) ([]EmployeeAssignment, error)
	GetEmployeeAssignment(context.Context, uuid.UUID, uuid.UUID) (EmployeeAssignment, error)
	GetActiveEmployment(context.Context, uuid.UUID, string) (ActiveEmployment, error)
	CreateEmployeeAssignment(context.Context, uuid.UUID, uuid.UUID, CreateEmployeeAssignmentRequest) (EmployeeAssignment, error)
	UpdateEmployeeAssignment(context.Context, uuid.UUID, uuid.UUID, UpdateEmployeeAssignmentRequest) (EmployeeAssignment, error)
	DeleteEmployeeAssignment(context.Context, uuid.UUID, uuid.UUID) error
}

type AssignmentRuleRepository interface {
	ListAssignmentRules(context.Context, AssignmentRuleFilter) ([]AssignmentRule, error)
	ListAssignmentRuleVersions(context.Context, uuid.UUID) ([]AssignmentRuleVersion, error)
	CreateAssignmentRule(context.Context, uuid.UUID, CreateAssignmentRuleRequest) (AssignmentRule, error)
	UpdateAssignmentRule(context.Context, uuid.UUID, uuid.UUID, UpdateAssignmentRuleRequest) (AssignmentRule, error)
	DeleteAssignmentRule(context.Context, uuid.UUID) error
}

type AssignmentHistoryRepository interface {
	ListAssignmentHistory(context.Context, int, int) ([]AssignmentHistory, int64, error)
}

type AssignmentHandler struct {
	Assignments EmployeeAssignmentRepository
	Rules       AssignmentRuleRepository
	History     AssignmentHistoryRepository
	Employees   EmployeeRepository
	Authorizer  Authorizer
}

func (h *AssignmentHandler) member(w http.ResponseWriter, r *http.Request) bool {
	userID, ok := httpinfra.UserIDFromContext(r.Context())
	if !ok {
		apperror.WriteError(w, r, apperror.Unauthorized(apperror.KeyAuthenticationRequired))
		return false
	}
	if h.Authorizer == nil {
		apperror.WriteError(w, r, apperror.Forbidden(apperror.KeyNotOrganizationMember))
		return false
	}
	member, err := h.Authorizer.IsMember(r.Context(), userID)
	if err != nil {
		apperror.WriteError(w, r, apperror.Internal(err))
		return false
	}
	if !member {
		apperror.WriteError(w, r, apperror.Forbidden(apperror.KeyNotOrganizationMember))
		return false
	}
	return true
}

func (h *AssignmentHandler) permission(w http.ResponseWriter, r *http.Request, permission string) bool {
	userID, ok := httpinfra.UserIDFromContext(r.Context())
	if !ok {
		apperror.WriteError(w, r, apperror.Unauthorized(apperror.KeyAuthenticationRequired))
		return false
	}
	if h.Authorizer == nil || !h.Authorizer.HasPermission(r.Context(), userID, permission) {
		apperror.WriteError(w, r, apperror.Forbidden(apperror.KeyForbidden))
		return false
	}
	return true
}

func assignmentIDs(r *http.Request, names ...string) ([]uuid.UUID, bool) {
	ids := make([]uuid.UUID, len(names))
	for i, name := range names {
		var ok bool
		ids[i], ok = pathUUID(r, name)
		if !ok {
			return nil, false
		}
	}
	return ids, true
}

func validAssignmentDate(value string) bool {
	_, err := time.Parse("2006-01-02", value)
	return err == nil
}

func validUpdateEmployeeAssignmentRequest(req UpdateEmployeeAssignmentRequest, err error) bool {
	return err == nil && validUpdateEmployeeAssignmentFields(req) && validAssignmentReason(req)
}

func validAssignmentRuleActionType(actionType string) bool {
	return actionType == "fixed_shift" || actionType == "pattern" || actionType == "explicit_off"
}

func validAssignmentRuleTemplateIDs(ids []uuid.UUID) bool {
	if len(ids) == 0 {
		return false
	}
	for _, id := range ids {
		if id == uuid.Nil {
			return false
		}
	}
	return true
}

func normalizeCreateAssignmentRuleRequest(req *CreateAssignmentRuleRequest) bool {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return false
	}
	if req.ScopeTier == "" {
		if req.EmploymentID != nil {
			req.ScopeTier = "personal"
		} else {
			req.ScopeTier = "group"
		}
	}
	switch req.ScopeTier {
	case "personal":
		if req.EmploymentID == nil || *req.EmploymentID == uuid.Nil {
			return false
		}
	case "group":
		if req.EmploymentID != nil {
			return false
		}
	default:
		return false
	}
	if req.ActionType == "" {
		switch {
		case req.PatternID != nil && *req.PatternID != uuid.Nil:
			req.ActionType = "pattern"
		case len(req.TemplateIDs) > 0:
			req.ActionType = "fixed_shift"
		default:
			return false
		}
	}
	switch req.ActionType {
	case "pattern":
		if req.PatternID == nil || *req.PatternID == uuid.Nil || len(req.TemplateIDs) > 0 {
			return false
		}
	case "fixed_shift":
		if req.PatternID != nil || !validAssignmentRuleTemplateIDs(req.TemplateIDs) {
			return false
		}
	case "explicit_off":
		if req.PatternID != nil || len(req.TemplateIDs) > 0 {
			return false
		}
	default:
		return false
	}
	if req.StartDate != nil && *req.StartDate != "" && !validAssignmentDate(*req.StartDate) {
		return false
	}
	if req.EndDate != nil && *req.EndDate != "" && !validAssignmentDate(*req.EndDate) {
		return false
	}
	if req.AnchorDate != nil && *req.AnchorDate != "" && !validAssignmentDate(*req.AnchorDate) {
		return false
	}
	if req.StartDate != nil && *req.StartDate != "" && req.EndDate != nil && *req.EndDate != "" && *req.EndDate < *req.StartDate {
		return false
	}
	return true
}

func validUpdateAssignmentRuleRequest(req UpdateAssignmentRuleRequest, err error) bool {
	if err != nil || !validAssignmentRuleDates(req) {
		return false
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		return false
	}
	if req.ActionType != nil && !validAssignmentRuleActionType(*req.ActionType) {
		return false
	}
	if req.AnchorDatePresent && req.AnchorDate != nil && *req.AnchorDate != nil && **req.AnchorDate != "" && !validAssignmentDate(**req.AnchorDate) {
		return false
	}
	if req.TemplateIDsPresent {
		for _, id := range req.TemplateIDs {
			if id == uuid.Nil {
				return false
			}
		}
	}
	return true
}

func validAssignmentRuleDates(req UpdateAssignmentRuleRequest) bool {
	return (!req.StartDatePresent || req.StartDate == nil || *req.StartDate == nil || **req.StartDate == "" || validAssignmentDate(**req.StartDate)) &&
		(!req.EndDatePresent || req.EndDate == nil || *req.EndDate == nil || **req.EndDate == "" || validAssignmentDate(**req.EndDate))
}

func validUpdateEmployeeAssignmentFields(req UpdateEmployeeAssignmentRequest) bool {
	return (req.Status == nil || req.Status.valid()) && (!req.EndDatePresent || req.EndDate == nil || *req.EndDate == nil || validAssignmentDate(**req.EndDate))
}

func validAssignmentReason(req UpdateEmployeeAssignmentRequest) bool {
	return !req.ReasonPresent || req.Reason == nil || *req.Reason == nil || len(**req.Reason) <= 1<<20
}

func validCreateEmployeeAssignmentRequest(req CreateEmployeeAssignmentRequest) bool {
	return req.HostLocationID != uuid.Nil && validAssignmentDate(req.StartDate) && (req.EndDate == nil || validAssignmentDate(*req.EndDate))
}

func (h *AssignmentHandler) validateEmployee(w http.ResponseWriter, r *http.Request, employeeID uuid.UUID) bool {
	if h.Employees == nil {
		return true
	}
	if _, err := h.Employees.GetEmployee(r.Context(), employeeID); err == nil {
		return true
	} else if errors.Is(err, ErrNotFound) {
		apperror.WriteError(w, r, apperror.NotFound(apperror.KeyEmployeeNotFound))
	} else {
		h.assignmentError(w, r, err)
	}
	return false
}

func (h *AssignmentHandler) assignmentError(w http.ResponseWriter, r *http.Request, err error) {
	if mapped := mapLifecycleGuardError(err); mapped != nil {
		apperror.WriteError(w, r, mapped)
		return
	}
	switch {
	case errors.Is(err, ErrEmployeeAssignmentNotFound):
		apperror.WriteError(w, r, apperror.NotFound("error.employee_assignment_not_found"))
	case errors.Is(err, ErrAssignmentRuleNotFound):
		apperror.WriteError(w, r, apperror.NotFound(apperror.KeyNotFound))
	case errors.Is(err, ErrAssignmentRuleValidation):
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
	case errors.Is(err, ErrNoActiveEmployment):
		apperror.WriteError(w, r, apperror.Validation("error.no_active_employment"))
	case errors.Is(err, ErrHomeHostLocationSame):
		apperror.WriteError(w, r, apperror.Validation("error.home_host_location_same"))
	case errors.Is(err, ErrConflict):
		apperror.WriteError(w, r, apperror.Conflict(apperror.KeyConflict))
	case errors.Is(err, ErrNotFound):
		apperror.WriteError(w, r, apperror.NotFound(apperror.KeyEmployeeNotFound))
	default:
		apperror.WriteError(w, r, apperror.Internal(err))
	}
}

func (h *AssignmentHandler) ListAssignments(w http.ResponseWriter, r *http.Request) {
	if !h.member(w, r) || !h.permission(w, r, "employees:read") {
		return
	}
	items, err := h.Assignments.ListAssignments(r.Context())
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, items)
}

func (h *AssignmentHandler) ListEmployeeAssignments(w http.ResponseWriter, r *http.Request) {
	ids, ok := assignmentIDs(r, "employee_id")
	if !ok || !h.member(w, r) {
		return
	}
	items, err := h.Assignments.ListEmployeeAssignments(r.Context(), ids[0])
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, items)
}

func (h *AssignmentHandler) GetEmployeeAssignment(w http.ResponseWriter, r *http.Request) {
	ids, ok := assignmentIDs(r, "employee_id", "assignment_id")
	if !ok || !h.member(w, r) {
		return
	}
	item, err := h.Assignments.GetEmployeeAssignment(r.Context(), ids[0], ids[1])
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, item)
}

func (h *AssignmentHandler) CreateEmployeeAssignment(w http.ResponseWriter, r *http.Request) {
	ids, ok := assignmentIDs(r, "employee_id")
	if !ok || !h.member(w, r) {
		return
	}
	req, err := DecodeJSON[CreateEmployeeAssignmentRequest](r, 1<<20)
	if err != nil || !validCreateEmployeeAssignmentRequest(req) {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	if !h.validateEmployee(w, r, ids[0]) {
		return
	}
	active, err := h.Assignments.GetActiveEmployment(r.Context(), ids[0], time.Now().UTC().Format("2006-01-02"))
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	if active.PrimaryLocationID == nil {
		apperror.WriteError(w, r, apperror.ValidationDetails("Employee active employment has no primary location assigned"))
		return
	}
	if *active.PrimaryLocationID == req.HostLocationID {
		h.assignmentError(w, r, ErrHomeHostLocationSame)
		return
	}
	item, err := h.Assignments.CreateEmployeeAssignment(r.Context(), active.ID, *active.PrimaryLocationID, req)
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, item)
}

func (h *AssignmentHandler) UpdateEmployeeAssignment(w http.ResponseWriter, r *http.Request) {
	ids, ok := assignmentIDs(r, "employee_id", "assignment_id")
	if !ok || !h.member(w, r) {
		return
	}
	req, err := DecodeJSON[UpdateEmployeeAssignmentRequest](r, 1<<20)
	if !validUpdateEmployeeAssignmentRequest(req, err) {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	item, err := h.Assignments.UpdateEmployeeAssignment(r.Context(), ids[0], ids[1], req)
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, item)
}

func (h *AssignmentHandler) DeleteEmployeeAssignment(w http.ResponseWriter, r *http.Request) {
	ids, ok := assignmentIDs(r, "employee_id", "assignment_id")
	if !ok || !h.member(w, r) {
		return
	}
	if err := h.Assignments.DeleteEmployeeAssignment(r.Context(), ids[0], ids[1]); err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, nil)
}

func (h *AssignmentHandler) ListAssignmentRules(w http.ResponseWriter, r *http.Request) {
	if !h.permission(w, r, "assignment_rules:manage") {
		return
	}
	filter := AssignmentRuleFilter{ScopeTier: strings.TrimSpace(r.URL.Query().Get("scope_tier"))}
	if filter.ScopeTier != "" && filter.ScopeTier != "personal" && filter.ScopeTier != "group" {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	if rawEmp := strings.TrimSpace(r.URL.Query().Get("employment_id")); rawEmp != "" {
		parsed, err := uuid.Parse(rawEmp)
		if err != nil {
			apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
			return
		}
		filter.EmploymentID = &parsed
	}
	items, err := h.Rules.ListAssignmentRules(r.Context(), filter)
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, items)
}

func (h *AssignmentHandler) ListAssignmentRuleVersions(w http.ResponseWriter, r *http.Request) {
	ids, ok := assignmentIDs(r, "rule_id")
	if !ok || !h.permission(w, r, "assignment_rules:manage") {
		return
	}
	items, err := h.Rules.ListAssignmentRuleVersions(r.Context(), ids[0])
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, items)
}

func (h *AssignmentHandler) CreateAssignmentRule(w http.ResponseWriter, r *http.Request) {
	if !h.permission(w, r, "assignment_rules:manage") {
		return
	}
	actorID, _ := httpinfra.UserIDFromContext(r.Context())
	req, err := DecodeJSON[CreateAssignmentRuleRequest](r, 1<<20)
	if err != nil || !normalizeCreateAssignmentRuleRequest(&req) {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	item, err := h.Rules.CreateAssignmentRule(r.Context(), actorID, req)
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusCreated, item)
}

func (h *AssignmentHandler) UpdateAssignmentRule(w http.ResponseWriter, r *http.Request) {
	ids, ok := assignmentIDs(r, "rule_id")
	if !ok || !h.permission(w, r, "assignment_rules:manage") {
		return
	}
	actorID, _ := httpinfra.UserIDFromContext(r.Context())
	req, err := DecodeJSON[UpdateAssignmentRuleRequest](r, 1<<20)
	if !validUpdateAssignmentRuleRequest(req, err) {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	item, err := h.Rules.UpdateAssignmentRule(r.Context(), ids[0], actorID, req)
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, item)
}

func (h *AssignmentHandler) DeleteAssignmentRule(w http.ResponseWriter, r *http.Request) {
	ids, ok := assignmentIDs(r, "rule_id")
	if !ok || !h.permission(w, r, "assignment_rules:manage") {
		return
	}
	if err := h.Rules.DeleteAssignmentRule(r.Context(), ids[0]); err != nil {
		h.assignmentError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AssignmentHandler) AssignmentHistory(w http.ResponseWriter, r *http.Request) {
	if !h.member(w, r) {
		return
	}
	page, limit, err := assignmentPagination(r)
	if err != nil {
		apperror.WriteError(w, r, apperror.Validation(apperror.KeyValidation))
		return
	}
	items, total, err := h.History.ListAssignmentHistory(r.Context(), page, limit)
	if err != nil {
		h.assignmentError(w, r, err)
		return
	}
	apperror.WriteJSON(w, http.StatusOK, PaginatedAssignmentHistory{Data: items, Total: total, Page: page, Limit: limit})
}

func assignmentPagination(r *http.Request) (int, int, error) {
	page, limit := 1, 50
	var err error
	if raw := r.URL.Query().Get("page"); raw != "" {
		page, err = strconv.Atoi(raw)
		if err != nil {
			return 0, 0, err
		}
		if page < 1 {
			page = 1
		}
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil {
			return 0, 0, err
		}
		if limit < 1 {
			limit = 1
		} else if limit > 3000 {
			limit = 3000
		}
	}
	return page, limit, nil
}
