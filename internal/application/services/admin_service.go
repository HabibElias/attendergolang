package services

import (
	"context"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/google/uuid"
)

// AdminService implements RBAC administration, user controls, and alerts.
type AdminService struct {
	users    repositories.UserRepository
	sessions repositories.SessionTokenRepository
	gov      repositories.GovernanceRepository
	audit    *AuditService
}

func NewAdminService(users repositories.UserRepository, sessions repositories.SessionTokenRepository, gov repositories.GovernanceRepository, audit *AuditService) *AdminService {
	return &AdminService{users: users, sessions: sessions, gov: gov, audit: audit}
}

func toAdminUser(u entities.User) dto.AdminUserDTO {
	return dto.AdminUserDTO{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: u.Role, Disabled: u.Disabled,
		Locked: u.IsLocked(time.Now()), MFAEnabled: u.MFAEnabled, EmailVerified: u.EmailVerifiedAt != nil,
		LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt}
}

func (s *AdminService) ListUsers(ctx context.Context, f repositories.UserFilter) ([]dto.AdminUserDTO, error) {
	rows, err := s.users.List(ctx, f)
	if err != nil {
		return nil, err
	}
	out := make([]dto.AdminUserDTO, 0, len(rows))
	for _, u := range rows {
		out = append(out, toAdminUser(u))
	}
	return out, nil
}

// UnlockUser clears a brute-force lockout (documented unlock procedure).
func (s *AdminService) UnlockUser(ctx context.Context, adminID, userID uuid.UUID) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := s.users.UpdateFields(ctx, userID, map[string]interface{}{"locked_until": nil, "failed_login_count": 0}); err != nil {
		return err
	}
	s.audit.Record(ctx, AuditEvent{Category: CatAdmin, Action: "admin.user_unlocked", Outcome: OutcomeOK, ActorID: adminID, Resource: "user:" + user.Email})
	return nil
}

// SetUserDisabled revokes or restores all access for an account.
func (s *AdminService) SetUserDisabled(ctx context.Context, adminID, userID uuid.UUID, in dto.DisableUserInput) error {
	if adminID == userID {
		return domain_errors.ErrSeparationOfDuties
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := s.users.UpdateFields(ctx, userID, map[string]interface{}{"disabled": in.Disabled}); err != nil {
		return err
	}
	action := "admin.user_enabled"
	if in.Disabled {
		action = "admin.user_disabled"
		_ = s.sessions.RevokeAllByUserID(ctx, userID, "access_revoked")
	}
	s.audit.Record(ctx, AuditEvent{Category: CatAdmin, Action: action, Outcome: OutcomeOK, ActorID: adminID,
		Resource: "user:" + user.Email, Details: map[string]interface{}{"reason": in.Reason}})
	return nil
}

const staleAfterDays = 90

// AccessReviewReport lists privileged accounts without recent sign-ins.
func (s *AdminService) AccessReviewReport(ctx context.Context) (*dto.AccessReviewReport, error) {
	stale, err := s.users.ListStalePrivileged(ctx, []string{valueobjects.RoleTeacher, valueobjects.RoleAdmin}, time.Now().AddDate(0, 0, -staleAfterDays))
	if err != nil {
		return nil, err
	}
	pending, err := s.gov.ListRoleRequests(ctx, entities.RoleRequestPending, nil)
	if err != nil {
		return nil, err
	}
	report := &dto.AccessReviewReport{StaleAfterDays: staleAfterDays, PendingRequests: len(pending), StaleUsers: []dto.AdminUserDTO{}}
	for _, u := range stale {
		report.StaleUsers = append(report.StaleUsers, toAdminUser(u))
	}
	report.NextReviewDue = time.Now()
	if last, _ := s.gov.LatestAccessReview(ctx); last != nil {
		report.LastReviewAt = &last.CreatedAt
		report.NextReviewDue = last.CreatedAt.AddDate(0, 3, 0) // quarterly
	}
	report.Overdue = !time.Now().Before(report.NextReviewDue)
	return report, nil
}

// CompleteAccessReview records the quarterly review and revokes stale access.
func (s *AdminService) CompleteAccessReview(ctx context.Context, adminID uuid.UUID, in dto.AccessReviewInput) (*entities.AccessReview, error) {
	report, err := s.AccessReviewReport(ctx)
	if err != nil {
		return nil, err
	}
	revoked := 0
	for _, id := range in.RevokeUserIDs {
		if id == adminID {
			continue
		}
		if err := s.SetUserDisabled(ctx, adminID, id, dto.DisableUserInput{Disabled: true, Reason: "Quarterly access review"}); err == nil {
			revoked++
		}
	}
	review := &entities.AccessReview{ReviewerID: adminID, Notes: in.Notes, StaleCount: len(report.StaleUsers), RevokedCount: revoked}
	if err := s.gov.CreateAccessReview(ctx, review); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, AuditEvent{Category: CatAdmin, Action: "admin.access_review_completed", Outcome: OutcomeOK, ActorID: adminID,
		Details: map[string]interface{}{"stale": review.StaleCount, "revoked": revoked}})
	return review, nil
}

func (s *AdminService) ListAlerts(ctx context.Context, status string) ([]entities.SecurityAlert, error) {
	return s.gov.ListAlerts(ctx, status, 100)
}

func (s *AdminService) AckAlert(ctx context.Context, adminID, alertID uuid.UUID) error {
	if err := s.gov.AckAlert(ctx, alertID, adminID); err != nil {
		return err
	}
	s.audit.Record(ctx, AuditEvent{Category: CatAdmin, Action: "alert.acknowledged", Outcome: OutcomeOK, ActorID: adminID, Resource: "alert:" + alertID.String()})
	return nil
}
