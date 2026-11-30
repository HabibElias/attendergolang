package security

import (
	"fmt"
	"sync"
	"time"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTUtils struct {
	secret          string
	accessExpiries  int
	refreshExpiries int
}

var (
	JWT     *JWTUtils
	jwtOnce sync.Once
)

func NewJWTUtils(secret string, accessExpiries, refreshExpiries int) *JWTUtils {
	return &JWTUtils{
		secret:          secret,
		accessExpiries:  accessExpiries,
		refreshExpiries: refreshExpiries,
	}
}

func InitJWT(cfg *config.Config) {
	jwtOnce.Do(func() {
		JWT = NewJWTUtils(
			cfg.Security.Secret,
			cfg.Security.AccessExpiries,
			cfg.Security.RefreshExpiries,
		)
	})
}

func (j *JWTUtils) GenerateAccessToken(userID uuid.UUID, role string) (string, error) {
	return j.generateToken(userID, role, j.accessExpiries, valueobjects.TokenTypeAccess)
}

func (j *JWTUtils) GenerateRefreshToken(userID uuid.UUID, role string) (string, error) {
	return j.generateToken(userID, role, j.refreshExpiries, valueobjects.TokenTypeRefresh)
}

func (j *JWTUtils) generateToken(userID uuid.UUID, role string, expirySeconds int, tokenType int8) (string, error) {
	claims := jwt.MapClaims{
		"user_id":    userID.String(),
		"role":       role,
		"token_type": tokenType,
		"exp":        time.Now().Add(time.Duration(expirySeconds) * time.Second).Unix(),
		"iat":        time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.secret))
}

func (j *JWTUtils) DecodeToken(tokenString string) (valueobjects.DecodedToken, error) {
	var out valueobjects.DecodedToken
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(j.secret), nil
	})
	if err != nil {
		return out, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return out, fmt.Errorf("invalid token claims")
	}

	expFloat, ok := claims["exp"].(float64)
	if !ok || time.Now().Unix() > int64(expFloat) {
		return out, fmt.Errorf("token expired")
	}
	out.ExpiresAt = int64(expFloat)

	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		return out, fmt.Errorf("missing user_id claim")
	}
	parsedID, err := uuid.Parse(userIDStr)
	if err != nil {
		return out, fmt.Errorf("invalid user_id claim: %w", err)
	}
	out.UserID = parsedID

	if role, ok := claims["role"].(string); ok {
		out.Role = role
	}

	tokenTypeFloat, ok := claims["token_type"].(float64)
	if !ok {
		return out, fmt.Errorf("missing token_type claim")
	}
	out.TokenType = int8(tokenTypeFloat)

	return out, nil
}
