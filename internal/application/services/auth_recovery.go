package services

import (
	"context"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/reqctx"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/google/uuid"
)

const genericRecoveryMessage = "If an account exists for that email, we've sent instructions to it."

func (s *AuthService) issueToken(ctx context.Context, userID uuid.UUID, purpose string, ttl time.Duration) (string, error) {
	_ = s.Security.InvalidateTokens(ctx, userID, purpose)
	raw, err := security.RandomToken(32)
	if err != nil {
		return "", err
	}
	t := &entities.VerificationToken{UserID: userID, Purpose: purpose, TokenHash: utils.HashToken(raw), ExpiresAt: time.Now().Add(ttl)}
	return raw, s.Security.CreateToken(ctx, t)
}

func (s *AuthService) sendVerification(ctx context.Context, user *entities.User) error {
	raw, err := s.issueToken(ctx, user.ID, entities.TokenPurposeEmailVerify, 24*time.Hour)
	if err != nil {
		return err
	}
	return s.Mailer.Send(security.Mail{To: user.Email, Subject: "Verify your Attender email",
		Body: "Confirm your email to activate your account (link valid 24 hours):\n" + s.cfg.FrontendURL + "/verify-email?token=" + raw})
}

// VerifyEmail activates an account from a single-use emailed token.
func (s *AuthService) VerifyEmail(ctx context.Context, req dto.TokenRequest) (*dto.MessageResponse, error) {
	t, err := s.Security.FindUsableToken(ctx, entities.TokenPurposeEmailVerify, utils.HashToken(req.Token), time.Now())
	if err != nil {
		return nil, err
	}
	if err := s.Security.ConsumeToken(ctx, t.ID); err != nil {
		return nil, err
	}
	now := time.Now()
	if err := s.Users.UpdateFields(ctx, t.UserID, map[string]interface{}{"email_verified_at": &now}); err != nil {
		return nil, err
	}
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.email_verified", Outcome: OutcomeOK, ActorID: t.UserID})
	return &dto.MessageResponse{Message: "Email verified. You can sign in now."}, nil
}

// ResendVerification always answers generically.
func (s *AuthService) ResendVerification(ctx context.Context, req dto.EmailRequest) (*dto.MessageResponse, error) {
	if user, err := s.Users.GetByEmail(ctx, normalizeEmail(req.Email)); err == nil && user.EmailVerifiedAt == nil && !user.Disabled {
		if err := s.sendVerification(ctx, user); err != nil {
			return nil, err
		}
	}
	return &dto.MessageResponse{Message: genericRecoveryMessage}, nil
}

// ForgotPassword emails a 30-minute reset link; response never reveals existence.
func (s *AuthService) ForgotPassword(ctx context.Context, req dto.EmailRequest) (*dto.MessageResponse, error) {
	if !s.Captcha.Verify(ctx, req.CaptchaToken, reqctx.Resolve(ctx).IP) {
		return nil, domain_errors.ErrCaptchaFailed
	}
	email := normalizeEmail(req.Email)
	user, err := s.Users.GetByEmail(ctx, email)
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.password_reset_requested", Outcome: OutcomeOK, ActorEmail: email})
	if err != nil || user.Disabled {
		return &dto.MessageResponse{Message: genericRecoveryMessage}, nil
	}
	raw, err := s.issueToken(ctx, user.ID, entities.TokenPurposePasswordReset, 30*time.Minute)
	if err != nil {
		return nil, err
	}
	_ = s.Mailer.Send(security.Mail{To: user.Email, Subject: "Reset your Attender password",
		Body: "Use this link within 30 minutes to choose a new password:\n" + s.cfg.FrontendURL + "/reset-password?token=" + raw +
			"\nIf you didn't request this, ignore this email. Your password stays unchanged."})
	return &dto.MessageResponse{Message: genericRecoveryMessage}, nil
}

// ResetPassword requires the emailed token and, when enabled, an MFA code.
func (s *AuthService) ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) (*dto.MessageResponse, error) {
	t, err := s.Security.FindUsableToken(ctx, entities.TokenPurposePasswordReset, utils.HashToken(req.Token), time.Now())
	if err != nil {
		return nil, err
	}
	user, err := s.Users.GetByID(ctx, t.UserID)
	if err != nil {
		return nil, domain_errors.ErrInvalidToken
	}
	if user.MFAEnabled {
		if _, ok := s.verifyFactor(ctx, user, req.MFACode); !ok {
			return nil, s.registerFailure(ctx, user, "bad_mfa")
		}
	}
	if err := s.checkPolicy(ctx, "password", req.Password, user.FullName, user.Email); err != nil {
		return nil, err
	}
	if err := s.Security.ConsumeToken(ctx, t.ID); err != nil {
		return nil, err
	}
	if err := s.setPassword(ctx, user, req.Password, true); err != nil {
		return nil, err
	}
	_ = s.Sessions.RevokeAllByUserID(ctx, user.ID, "password_reset")
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.password_reset", Outcome: OutcomeOK, ActorID: user.ID, ActorEmail: user.Email})
	return &dto.MessageResponse{Message: "Password updated. Sign in with your new password."}, nil
}

// ChangePassword re-verifies the current password and signs out other devices.
func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) (*dto.MessageResponse, error) {
	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !s.Hasher.CheckPasswordHash(req.CurrentPassword, user.PasswordHash) {
		s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.password_change", Outcome: OutcomeNo, ActorID: userID, ActorEmail: user.Email})
		return nil, &utils.ValidationError{Errors: []utils.FieldError{{Field: "currentPassword", Message: "Current password is incorrect."}}}
	}
	if s.Hasher.CheckPasswordHash(req.NewPassword, user.PasswordHash) {
		return nil, &utils.ValidationError{Errors: []utils.FieldError{{Field: "newPassword", Message: "Choose a password you haven't used for this account."}}}
	}
	if err := s.checkPolicy(ctx, "newPassword", req.NewPassword, user.FullName, user.Email); err != nil {
		return nil, err
	}
	if err := s.setPassword(ctx, user, req.NewPassword, false); err != nil {
		return nil, err
	}
	_ = s.Sessions.RevokeOthers(ctx, userID, s.currentFamily(ctx), "password_change")
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.password_change", Outcome: OutcomeOK, ActorID: userID, ActorEmail: user.Email})
	return &dto.MessageResponse{Message: "Password changed. Other devices were signed out."}, nil
}

func (s *AuthService) setPassword(ctx context.Context, user *entities.User, password string, unlock bool) error {
	hash, err := s.Hasher.HashPassword(password)
	if err != nil {
		return err
	}
	now := time.Now()
	fields := map[string]interface{}{"password_hash": hash, "password_changed_at": &now}
	if unlock {
		fields["failed_login_count"], fields["locked_until"] = 0, nil
	}
	if err := s.Users.UpdateFields(ctx, user.ID, fields); err != nil {
		return err
	}
	return s.Mailer.Send(security.Mail{To: user.Email, Subject: "Your Attender password was changed",
		Body: "Your password was just changed. If this wasn't you, reset it immediately at " + s.cfg.FrontendURL + "/forgot-password"})
}
