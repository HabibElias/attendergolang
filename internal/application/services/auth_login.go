package services

import (
	"context"
	"errors"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/reqctx"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
)

func (s *AuthService) loginFailed(ctx context.Context, email, reason string, user *entities.User) {
	ev := AuditEvent{Category: CatAuth, Action: "auth.login", Outcome: OutcomeNo, ActorEmail: email,
		Details: map[string]interface{}{"reason": reason}}
	if user != nil {
		ev.ActorID = user.ID
	}
	s.Audit.Record(ctx, ev)
}

// Login verifies the first factor and either issues tokens or an MFA challenge.
func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	email := normalizeEmail(req.Email)
	user, err := s.Users.GetByEmail(ctx, email)
	if err != nil {
		if !errors.Is(err, domain_errors.ErrUserNotFound) {
			return nil, err
		}
		s.Hasher.CheckPasswordHash(req.Password, s.dummyHash) // equalize timing
		s.loginFailed(ctx, email, "unknown_account", nil)
		return nil, domain_errors.ErrInvalidCredentials
	}
	if user.IsLocked(time.Now()) {
		s.loginFailed(ctx, email, "locked", user)
		return nil, domain_errors.ErrAccountLocked
	}
	if !s.Hasher.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, s.registerFailure(ctx, user, "bad_password")
	}
	if err := s.checkAccountUsable(ctx, user); err != nil {
		return nil, err
	}
	if user.MFAEnabled {
		token, err := s.Tokens.GenerateMFAChallenge(user.ID, s.cfg.Hardening.MFATokenSeconds)
		if err != nil {
			return nil, err
		}
		s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.mfa_challenge", Outcome: OutcomeOK, ActorID: user.ID, ActorEmail: user.Email})
		return &dto.AuthResponse{MFARequired: true, MFAToken: token}, nil
	}
	return s.completeLogin(ctx, user, "password")
}

func (s *AuthService) checkAccountUsable(ctx context.Context, user *entities.User) error {
	if user.Disabled {
		s.loginFailed(ctx, user.Email, "disabled", user)
		return domain_errors.ErrAccountDisabled
	}
	if user.EmailVerifiedAt == nil {
		s.loginFailed(ctx, user.Email, "email_unverified", user)
		return domain_errors.ErrEmailNotVerified
	}
	return nil
}

// registerFailure counts a failed factor and locks the account at the threshold.
func (s *AuthService) registerFailure(ctx context.Context, user *entities.User, reason string) error {
	count := user.FailedLoginCount + 1
	fields := map[string]interface{}{"failed_login_count": count}
	locked := count >= s.cfg.Hardening.LockoutThreshold
	if locked {
		until := time.Now().Add(time.Duration(s.cfg.Hardening.LockoutMinutes) * time.Minute)
		fields["locked_until"], fields["failed_login_count"] = &until, 0
	}
	_ = s.Users.UpdateFields(ctx, user.ID, fields)
	s.loginFailed(ctx, user.Email, reason, user)
	if locked {
		s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.lockout", Outcome: OutcomeDn, ActorID: user.ID, ActorEmail: user.Email,
			Details: map[string]interface{}{"minutes": s.cfg.Hardening.LockoutMinutes}})
		return domain_errors.ErrAccountLocked
	}
	if reason == "bad_mfa" {
		return domain_errors.ErrInvalidMFACode
	}
	return domain_errors.ErrInvalidCredentials
}

func (s *AuthService) completeLogin(ctx context.Context, user *entities.User, method string) (*dto.AuthResponse, error) {
	now := time.Now()
	ip := reqctx.Resolve(ctx).IP
	_ = s.Users.UpdateFields(ctx, user.ID, map[string]interface{}{
		"failed_login_count": 0, "locked_until": nil, "last_login_at": &now, "last_login_ip": ip,
	})
	resp, err := s.issueAuthSession(ctx, user, nil)
	if err != nil {
		return nil, err
	}
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.login", Outcome: OutcomeOK, ActorID: user.ID, ActorEmail: user.Email,
		Details: map[string]interface{}{"method": method}})
	return resp, nil
}

// VerifyMFALogin exchanges an MFA challenge plus a TOTP/backup code for tokens.
func (s *AuthService) VerifyMFALogin(ctx context.Context, req dto.MFAVerifyRequest) (*dto.AuthResponse, error) {
	claims, err := s.Tokens.DecodeToken(req.MFAToken)
	if err != nil || claims.TokenType != valueobjects.TokenTypeMFAChallenge {
		return nil, domain_errors.ErrUnauthorized
	}
	user, err := s.Users.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, domain_errors.ErrUnauthorized
	}
	if user.IsLocked(time.Now()) {
		return nil, domain_errors.ErrAccountLocked
	}
	if err := s.checkAccountUsable(ctx, user); err != nil {
		return nil, err
	}
	method, ok := s.verifyFactor(ctx, user, req.Code)
	if !ok {
		return nil, s.registerFailure(ctx, user, "bad_mfa")
	}
	return s.completeLogin(ctx, user, method)
}
