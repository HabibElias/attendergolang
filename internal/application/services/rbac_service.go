package services

import (
	"context"
	"sort"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/google/uuid"
)

// RequestRoleChange opens an approval request. Non-admins may only request
// changes for themselves; nobody can approve their own request.
func (s *AdminService) RequestRoleChange(ctx context.Context, requesterID uuid.UUID, in dto.RoleChangeRequestInput) (*dto.RoleRequestDTO, error) {
	requester, err := s.users.GetByID(ctx, requesterID)
	if err != nil {
		return nil, err
	}
	targetID := requesterID
	if in.TargetUserID != nil && *in.TargetUserID != uuid.Nil {
		targetID = *in.TargetUserID
	}
	if targetID != requesterID && requester.Role != valueobjects.RoleAdmin {
		return nil, domain_errors.ErrForbidden
	}
	target, err := s.users.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if !valueobjects.IsAssignableRole(in.ToRole) || target.Role == in.ToRole {
		return nil, &utils.ValidationError{Errors: []utils.FieldError{{Field: "toRole", Message: "Choose a role different from the current one."}}}
	}
	if pending, _ := s.gov.HasPendingRoleRequest(ctx, targetID); pending {
		return nil, domain_errors.ErrConflict
	}
	req := &entities.RoleChangeRequest{TargetUserID: targetID, RequestedBy: requesterID, FromRole: target.Role,
		ToRole: in.ToRole, Reason: in.Reason, Status: entities.RoleRequestPending}
	if err := s.gov.CreateRoleRequest(ctx, req); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, AuditEvent{Category: CatAuthz, Action: "rbac.role_change_requested", Outcome: OutcomeOK, ActorID: requesterID,
		ActorEmail: requester.Email, Resource: roleResource(target, in.ToRole), Details: map[string]interface{}{"reason": in.Reason}})
	req.Target, req.Requester = target, requester
	return toRoleRequestDTO(*req), nil
}

func roleResource(target *entities.User, to string) string {
	from := target.Role
	if from == "" {
		from = "none"
	}
	return "user:" + target.Email + " " + from + "->" + to
}

// ReviewRoleRequest enforces separation of duties before applying a change.
func (s *AdminService) ReviewRoleRequest(ctx context.Context, reviewerID, requestID uuid.UUID, in dto.RoleReviewInput) (*dto.RoleRequestDTO, error) {
	req, err := s.gov.GetRoleRequest(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if req.Status != entities.RoleRequestPending {
		return nil, domain_errors.ErrConflict
	}
	if reviewerID == req.RequestedBy || reviewerID == req.TargetUserID {
		s.audit.Record(ctx, AuditEvent{Category: CatAuthz, Action: "authz.denied", Outcome: OutcomeDn, ActorID: reviewerID,
			Resource: "role_request:" + requestID.String(), Details: map[string]interface{}{"rule": "separation_of_duties"}})
		return nil, domain_errors.ErrSeparationOfDuties
	}
	now := time.Now()
	req.ReviewedBy, req.ReviewedAt, req.ReviewNote = &reviewerID, &now, in.Note
	req.Status = entities.RoleRequestRejected
	if in.Decision == "approve" {
		req.Status = entities.RoleRequestApproved
		if err := s.applyRole(ctx, req.TargetUserID, req.ToRole); err != nil {
			return nil, err
		}
	}
	if err := s.gov.UpdateRoleRequest(ctx, req); err != nil {
		return nil, err
	}
	action := "rbac.role_change_" + req.Status
	s.audit.Record(ctx, AuditEvent{Category: CatAuthz, Action: action, Outcome: OutcomeOK, ActorID: reviewerID,
		Resource: roleResource(req.Target, req.ToRole), Details: map[string]interface{}{"note": in.Note, "requestId": requestID.String()}})
	return toRoleRequestDTO(*req), nil
}

func (s *AdminService) applyRole(ctx context.Context, userID uuid.UUID, role string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	fields := map[string]interface{}{"role": role, "profile_complete": true}
	if user.Code == "" {
		if code, err := utils.GenerateInstitutionCode(role); err == nil {
			fields["code"] = code
		}
	}
	if err := s.users.UpdateFields(ctx, userID, fields); err != nil {
		return err
	}
	// Force re-authentication so the new privileges apply cleanly.
	return s.sessions.RevokeAllByUserID(ctx, userID, "role_changed")
}

func (s *AdminService) ListRoleRequests(ctx context.Context, status string) ([]dto.RoleRequestDTO, error) {
	return s.listRoleRequests(ctx, status, nil)
}

func (s *AdminService) MyRoleRequests(ctx context.Context, userID uuid.UUID) ([]dto.RoleRequestDTO, error) {
	return s.listRoleRequests(ctx, "", &userID)
}

func (s *AdminService) listRoleRequests(ctx context.Context, status string, userID *uuid.UUID) ([]dto.RoleRequestDTO, error) {
	rows, err := s.gov.ListRoleRequests(ctx, status, userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.RoleRequestDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, *toRoleRequestDTO(r))
	}
	return out, nil
}

func toRoleRequestDTO(r entities.RoleChangeRequest) *dto.RoleRequestDTO {
	d := &dto.RoleRequestDTO{ID: r.ID, TargetID: r.TargetUserID, FromRole: r.FromRole, ToRole: r.ToRole, Reason: r.Reason,
		Status: r.Status, ReviewNote: r.ReviewNote, ReviewedAt: r.ReviewedAt, CreatedAt: r.CreatedAt}
	if r.Target != nil {
		d.TargetEmail, d.TargetName = r.Target.Email, r.Target.FullName
	}
	if r.Requester != nil {
		d.RequestedBy = r.Requester.Email
	}
	return d
}

var roleDescriptions = map[string]string{
	valueobjects.RoleStudent: "Joins classes, checks in to sessions, submits excuse requests.",
	valueobjects.RoleTeacher: "Manages own classes, rosters, live sessions, and reviews student requests.",
	valueobjects.RoleAdmin:   "Security administration: users, role approvals, audit, alerts, backups. No classroom data access.",
}

// RoleMatrix exposes the least-privilege permission table for review.
func (s *AdminService) RoleMatrix() []dto.RoleMatrixEntry {
	roles := make([]string, 0, len(config.RolePermissions))
	for r := range config.RolePermissions {
		roles = append(roles, r)
	}
	sort.Strings(roles)
	out := make([]dto.RoleMatrixEntry, 0, len(roles))
	for _, r := range roles {
		perms := make([]string, 0, len(config.RolePermissions[r]))
		for _, p := range config.RolePermissions[r] {
			perms = append(perms, p.Method+" "+p.API)
		}
		out = append(out, dto.RoleMatrixEntry{Role: r, Description: roleDescriptions[r], Permissions: perms})
	}
	return out
}
