package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/application/reqctx"
	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/google/uuid"
)

type PasswordHasher interface {
	HashPassword(password string) (string, error)
	CheckPasswordHash(password, hash string) bool
}

type TokenIssuer interface {
	GenerateAccessToken(userID uuid.UUID, role string, sessionID uuid.UUID) (string, error)
	GenerateRefreshToken(userID uuid.UUID, role string, sessionID uuid.UUID) (string, error)
	GenerateMFAChallenge(userID uuid.UUID, ttlSeconds int) (string, error)
	DecodeToken(tokenString string) (valueobjects.DecodedToken, error)
}

// AuthDeps groups the collaborators of AuthService.
type AuthDeps struct {
	Users    repositories.UserRepository
	Sessions repositories.SessionTokenRepository
	Security repositories.SecurityRepository
	Hasher   PasswordHasher
	Tokens   TokenIssuer
	Policy   *security.PasswordPolicy
	Captcha  security.CaptchaVerifier
	Mailer   security.Mailer
	Cipher   *security.Cipher
	Audit    *AuditService
}

// AuthSettings are the tunable timeouts and URLs used by AuthService.
type AuthSettings struct {
	Hardening   config.Hardening
	RefreshTTL  time.Duration
	FrontendURL string
}

type AuthService struct {
	AuthDeps
	cfg       AuthSettings
	dummyHash string
}

const rotationGrace = 30 * time.Second

func NewAuthService(deps AuthDeps, cfg AuthSettings) *AuthService {
	if cfg.RefreshTTL <= 0 {
		cfg.RefreshTTL = 7 * 24 * time.Hour
	}
	if cfg.Hardening.LockoutThreshold <= 0 {
		cfg.Hardening = config.DefaultHardening("unused-secret-for-defaults-only-32b")
	}
	dummy, _ := deps.Hasher.HashPassword("timing-equalizer-not-a-real-password")
	return &AuthService{AuthDeps: deps, cfg: cfg, dummyHash: dummy}
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

const signupMessage = "If this email can be registered, a verification link has been sent. Verify it to activate your account."

// Signup creates an unverified account. Existing emails get the same response
// (and a notice by email) so the endpoint cannot be used to enumerate accounts.
func (s *AuthService) Signup(ctx context.Context, req dto.SignupRequest) (*dto.SignupResponse, error) {
	meta := reqctx.Resolve(ctx)
	if !s.Captcha.Verify(ctx, req.CaptchaToken, meta.IP) {
		s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.signup", Outcome: OutcomeNo, ActorEmail: normalizeEmail(req.Email), Details: map[string]interface{}{"reason": "captcha"}})
		return nil, domain_errors.ErrCaptchaFailed
	}
	email := normalizeEmail(req.Email)
	if err := s.checkPolicy(ctx, "password", req.Password, req.FullName, email); err != nil {
		return nil, err
	}
	resp := &dto.SignupResponse{VerificationRequired: true, Email: email, Message: signupMessage}
	existing, err := s.Users.GetByEmail(ctx, email)
	if err == nil {
		_ = s.Mailer.Send(security.Mail{To: existing.Email, Subject: "Attender sign-up attempt",
			Body: "Someone tried to create an account with this email. If it was you, sign in or reset your password at " + s.cfg.FrontendURL + "/forgot-password"})
		s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.signup", Outcome: OutcomeNo, ActorEmail: email, Details: map[string]interface{}{"reason": "exists"}})
		return resp, nil
	}
	if !errors.Is(err, domain_errors.ErrUserNotFound) {
		return nil, err
	}
	user, err := s.createUser(ctx, email, req)
	if err != nil {
		return nil, err
	}
	if err := s.sendVerification(ctx, user); err != nil {
		return nil, err
	}
	s.Audit.Record(ctx, AuditEvent{Category: CatAuth, Action: "auth.signup", Outcome: OutcomeOK, ActorID: user.ID, ActorEmail: email})
	return resp, nil
}

func (s *AuthService) createUser(ctx context.Context, email string, req dto.SignupRequest) (*entities.User, error) {
	hash, err := s.Hasher.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	user := &entities.User{ID: uuid.New(), Email: email, PasswordHash: hash, FullName: strings.TrimSpace(req.FullName)}
	user.PasswordChangedAt = &now
	return user, s.Users.Create(ctx, user)
}

// checkPolicy converts password-policy violations into field validation errors.
func (s *AuthService) checkPolicy(ctx context.Context, field, password string, personal ...string) error {
	violations := s.Policy.Validate(ctx, password, personal...)
	if len(violations) == 0 {
		return nil
	}
	errs := make([]utils.FieldError, 0, len(violations))
	for _, v := range violations {
		errs = append(errs, utils.FieldError{Field: field, Message: v.Message})
	}
	return &utils.ValidationError{Errors: errs}
}

func toAuthUser(u *entities.User) *dto.AuthUserDTO {
	return &dto.AuthUserDTO{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: u.Role,
		Department: u.Department, Code: u.Code, PhotoURL: u.PhotoURL,
		ProfileComplete: u.ProfileComplete, MFAEnabled: u.MFAEnabled}
}

// issueAuthSession creates a session row; family is reused when rotating.
func (s *AuthService) issueAuthSession(ctx context.Context, user *entities.User, family *entities.Session) (*dto.AuthResponse, error) {
	meta := reqctx.Resolve(ctx)
	now := time.Now()
	sess := &entities.Session{ID: uuid.New(), UserID: user.ID, Active: true, ExpiresAt: now.Add(s.cfg.RefreshTTL)}
	sess.FamilyID, sess.AbsoluteExpiresAt = uuid.New(), now.Add(time.Duration(s.cfg.Hardening.AbsoluteHours)*time.Hour)
	if family != nil {
		sess.FamilyID, sess.AbsoluteExpiresAt = family.FamilyID, family.AbsoluteExpiresAt
	}
	if sess.ExpiresAt.After(sess.AbsoluteExpiresAt) {
		sess.ExpiresAt = sess.AbsoluteExpiresAt
	}
	sess.LastUsedAt, sess.IP, sess.UserAgent = now, meta.IP, truncate(meta.UserAgent, 200)
	access, err := s.Tokens.GenerateAccessToken(user.ID, user.Role, sess.ID)
	if err != nil {
		return nil, err
	}
	refresh, err := s.Tokens.GenerateRefreshToken(user.ID, user.Role, sess.ID)
	if err != nil {
		return nil, err
	}
	sess.RefreshTokenHash = utils.HashToken(refresh)
	if err := s.Sessions.Create(ctx, sess); err != nil {
		return nil, err
	}
	resp := &dto.AuthResponse{AccessToken: access, RefreshToken: refresh, User: toAuthUser(user)}
	resp.MFASetupRequired = s.mfaSetupRequired(user)
	return resp, nil
}

func (s *AuthService) mfaSetupRequired(u *entities.User) bool {
	return u.Role == valueobjects.RoleAdmin && s.cfg.Hardening.AdminRequireMFA && !u.MFAEnabled
}
