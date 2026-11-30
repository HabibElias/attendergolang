package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/dto"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/google/uuid"
)

type PasswordHasher interface {
	HashPassword(password string) (string, error)
	CheckPasswordHash(password, hash string) bool
}

type TokenIssuer interface {
	GenerateAccessToken(userID uuid.UUID, role string) (string, error)
	GenerateRefreshToken(userID uuid.UUID, role string) (string, error)
	DecodeToken(tokenString string) (valueobjects.DecodedToken, error)
}

type AuthService struct {
	userRepo    repositories.UserRepository
	sessionRepo repositories.SessionTokenRepository
	hasher      PasswordHasher
	tokens      TokenIssuer
	refreshTTL  time.Duration
}

func NewAuthService(
	userRepo repositories.UserRepository,
	sessionRepo repositories.SessionTokenRepository,
	hasher PasswordHasher,
	tokens TokenIssuer,
	refreshExpirySeconds int,
) *AuthService {
	ttl := time.Duration(refreshExpirySeconds) * time.Second
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		hasher:      hasher,
		tokens:      tokens,
		refreshTTL:  ttl,
	}
}

func (s *AuthService) Signup(ctx context.Context, req dto.SignupRequest) (*dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	_, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil {
		return nil, domain_errors.ErrUserAlreadyExists
	}
	if !errors.Is(err, domain_errors.ErrUserNotFound) {
		return nil, err
	}

	hash, err := s.hasher.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &entities.User{
		ID:              uuid.New(),
		Email:           email,
		PasswordHash:    hash,
		FullName:        strings.TrimSpace(req.FullName),
		ProfileComplete: false,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return s.issueAuthSession(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain_errors.ErrUserNotFound) {
			return nil, domain_errors.ErrInvalidCredentials
		}
		return nil, err
	}

	if !s.hasher.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, domain_errors.ErrInvalidCredentials
	}

	return s.issueAuthSession(ctx, user)
}

func (s *AuthService) Refresh(ctx context.Context, req dto.RefreshTokenRequest) (*dto.AuthResponse, error) {
	claims, err := s.tokens.DecodeToken(req.RefreshToken)
	if err != nil || claims.TokenType != valueobjects.TokenTypeRefresh {
		return nil, domain_errors.ErrUnauthorized
	}

	sessions, err := s.sessionRepo.FindActiveByUserID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	tokenHash := utils.HashToken(req.RefreshToken)
	var matchedID uuid.UUID
	for _, sess := range sessions {
		if sess.RefreshTokenHash == tokenHash {
			matchedID = sess.ID
			break
		}
	}
	if matchedID == uuid.Nil {
		return nil, domain_errors.ErrUnauthorized
	}

	_ = s.sessionRepo.Revoke(ctx, matchedID)

	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, domain_errors.ErrUnauthorized
	}

	return s.issueAuthSession(ctx, user)
}

func (s *AuthService) Logout(ctx context.Context, userID uuid.UUID) error {
	return s.sessionRepo.RevokeAllByUserID(ctx, userID)
}

func (s *AuthService) issueAuthSession(ctx context.Context, user *entities.User) (*dto.AuthResponse, error) {
	accessToken, err := s.tokens.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.tokens.GenerateRefreshToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	sess := &entities.Session{
		ID:               uuid.New(),
		UserID:           user.ID,
		RefreshTokenHash: utils.HashToken(refreshToken),
		Active:           true,
		ExpiresAt:        time.Now().Add(s.refreshTTL),
	}
	if err := s.sessionRepo.Create(ctx, sess); err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: dto.AuthUserDTO{
			ID:              user.ID,
			Email:           user.Email,
			FullName:        user.FullName,
			Role:            user.Role,
			Department:      user.Department,
			Code:            user.Code,
			PhotoURL:        user.PhotoURL,
			ProfileComplete: user.ProfileComplete,
		},
	}, nil
}
