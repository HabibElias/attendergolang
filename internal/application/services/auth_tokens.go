package services

import (
	"context"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/reqctx"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/google/uuid"
)

// Refresh rotates a refresh token. Replaying a rotated token outside the short
// grace window is treated as theft: the whole family is revoked and alerted.
func (s *AuthService) Refresh(ctx context.Context, req dto.RefreshTokenRequest) (*dto.AuthResponse, error) {
	claims, err := s.Tokens.DecodeToken(req.RefreshToken)
	if err != nil || claims.TokenType != valueobjects.TokenTypeRefresh {
		return nil, domain_errors.ErrUnauthorized
	}
	sess, err := s.Sessions.FindByTokenHash(ctx, utils.HashToken(req.RefreshToken))
	if err != nil || sess.UserID != claims.UserID {
		return nil, domain_errors.ErrUnauthorized
	}
	if !sess.Active {
		return s.handleInactiveRefresh(ctx, sess)
	}
	if err := s.checkTimeouts(ctx, sess); err != nil {
		return nil, err
	}
	user, err := s.Users.GetByID(ctx, sess.UserID)
	if err != nil || user.Disabled {
		_ = s.Sessions.RevokeFamily(ctx, sess.FamilyID, "account_disabled")
		return nil, domain_errors.ErrUnauthorized
	}
	_ = s.Sessions.Revoke(ctx, sess.ID, "rotated")
	return s.issueAuthSession(ctx, user, sess)
}

func (s *AuthService) handleInactiveRefresh(ctx context.Context, sess *entities.Session) (*dto.AuthResponse, error) {
	benign := sess.RevokedReason == "rotated" && sess.TerminatedAt != nil && time.Since(*sess.TerminatedAt) < rotationGrace
	if benign {
		// Parallel requests raced on the same token: issue a sibling in the family.
		if user, err := s.Users.GetByID(ctx, sess.UserID); err == nil && !user.Disabled {
			return s.issueAuthSession(ctx, user, sess)
		}
		return nil, domain_errors.ErrUnauthorized
	}
	if sess.RevokedReason == "rotated" {
		_ = s.Sessions.RevokeFamily(ctx, sess.FamilyID, "reuse_detected")
		s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.refresh_reuse", Outcome: OutcomeDn, ActorID: sess.UserID,
			Details: map[string]interface{}{"familyId": sess.FamilyID.String()}})
	}
	return nil, domain_errors.ErrUnauthorized
}

func (s *AuthService) checkTimeouts(ctx context.Context, sess *entities.Session) error {
	now := time.Now()
	idle := time.Duration(s.cfg.Hardening.IdleTimeoutMinutes) * time.Minute
	reason := ""
	switch {
	case now.After(sess.AbsoluteExpiresAt) || now.After(sess.ExpiresAt):
		reason = "absolute_timeout"
	case idle > 0 && now.Sub(sess.LastUsedAt) > idle:
		reason = "idle_timeout"
	}
	if reason == "" {
		return nil
	}
	_ = s.Sessions.RevokeFamily(ctx, sess.FamilyID, reason)
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.session_expired", Outcome: OutcomeNo, ActorID: sess.UserID,
		Details: map[string]interface{}{"reason": reason}})
	return domain_errors.ErrUnauthorized
}

// ValidateAccessSession is used by the JWT middleware on every request.
func (s *AuthService) ValidateAccessSession(ctx context.Context, sessionID uuid.UUID) error {
	if sessionID == uuid.Nil {
		return domain_errors.ErrUnauthorized
	}
	sess, err := s.Sessions.FindByID(ctx, sessionID)
	if err != nil {
		return domain_errors.ErrUnauthorized
	}
	if !sess.Active && sess.RevokedReason != "rotated" {
		return domain_errors.ErrUnauthorized
	}
	if sess.Active {
		if err := s.checkTimeouts(ctx, sess); err != nil {
			return err
		}
		if time.Since(sess.LastUsedAt) > time.Minute {
			_ = s.Sessions.Touch(ctx, sess.ID)
		}
	}
	return nil
}

func (s *AuthService) currentFamily(ctx context.Context) uuid.UUID {
	sid := reqctx.Resolve(ctx).SessionID
	if sid == uuid.Nil {
		return uuid.Nil
	}
	if sess, err := s.Sessions.FindByID(ctx, sid); err == nil {
		return sess.FamilyID
	}
	return uuid.Nil
}

// Logout revokes the current session family (this device).
func (s *AuthService) Logout(ctx context.Context, userID uuid.UUID) error {
	family := s.currentFamily(ctx)
	var err error
	if family == uuid.Nil {
		err = s.Sessions.RevokeAllByUserID(ctx, userID, "logout")
	} else {
		err = s.Sessions.RevokeFamily(ctx, family, "logout")
	}
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.logout", Outcome: OutcomeOK, ActorID: userID})
	return err
}

// LogoutAll revokes every session of the user.
func (s *AuthService) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	err := s.Sessions.RevokeAllByUserID(ctx, userID, "logout_all")
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.logout_all", Outcome: OutcomeOK, ActorID: userID})
	return err
}

// ListSessions returns the user's active sessions, flagging the current one.
func (s *AuthService) ListSessions(ctx context.Context, userID uuid.UUID) ([]dto.SessionDTO, error) {
	rows, err := s.Sessions.FindActiveByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	current := s.currentFamily(ctx)
	out := make([]dto.SessionDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.SessionDTO{ID: r.ID, IP: r.IP, UserAgent: r.UserAgent, CreatedAt: r.CreatedAt,
			LastUsed: r.LastUsedAt, ExpiresAt: r.AbsoluteExpiresAt, Current: r.FamilyID == current})
	}
	return out, nil
}

// RevokeSession ends one of the caller's own sessions.
func (s *AuthService) RevokeSession(ctx context.Context, userID, sessionID uuid.UUID) error {
	sess, err := s.Sessions.FindByID(ctx, sessionID)
	if err != nil || sess.UserID != userID {
		return domain_errors.ErrNotFound
	}
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.session_revoked", Outcome: OutcomeOK, ActorID: userID, Resource: "session:" + sessionID.String()})
	return s.Sessions.RevokeFamily(ctx, sess.FamilyID, "user_revoked")
}
