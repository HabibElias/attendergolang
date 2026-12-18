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

const jwtIssuer = "attender-api"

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
	return &JWTUtils{secret: secret, accessExpiries: accessExpiries, refreshExpiries: refreshExpiries}
}

func InitJWT(cfg *config.Config) {
	jwtOnce.Do(func() {
		JWT = NewJWTUtils(cfg.Security.Secret, cfg.Security.AccessExpiries, cfg.Security.RefreshExpiries)
	})
}

// GenerateAccessToken issues a short-lived token bound to a refresh session.
func (j *JWTUtils) GenerateAccessToken(userID uuid.UUID, role string, sessionID uuid.UUID) (string, error) {
	return j.generateToken(userID, role, sessionID, j.accessExpiries, valueobjects.TokenTypeAccess)
}

// GenerateRefreshToken issues a rotating refresh token bound to a session row.
func (j *JWTUtils) GenerateRefreshToken(userID uuid.UUID, role string, sessionID uuid.UUID) (string, error) {
	return j.generateToken(userID, role, sessionID, j.refreshExpiries, valueobjects.TokenTypeRefresh)
}

// GenerateMFAChallenge issues a token proving the first factor succeeded.
func (j *JWTUtils) GenerateMFAChallenge(userID uuid.UUID, ttlSeconds int) (string, error) {
	return j.generateToken(userID, "", uuid.Nil, ttlSeconds, valueobjects.TokenTypeMFAChallenge)
}

func (j *JWTUtils) generateToken(userID uuid.UUID, role string, sessionID uuid.UUID, expirySeconds int, tokenType int8) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"iss":        jwtIssuer,
		"jti":        uuid.NewString(),
		"user_id":    userID.String(),
		"sid":        sessionID.String(),
		"role":       role,
		"token_type": tokenType,
		"exp":        now.Add(time.Duration(expirySeconds) * time.Second).Unix(),
		"iat":        now.Unix(),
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
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(jwtIssuer), jwt.WithExpirationRequired())
	if err != nil {
		return out, fmt.Errorf("invalid token: %w", err)
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return out, fmt.Errorf("invalid token claims")
	}
	return decodeClaims(claims)
}

func decodeClaims(claims jwt.MapClaims) (valueobjects.DecodedToken, error) {
	var out valueobjects.DecodedToken
	if exp, ok := claims["exp"].(float64); ok {
		out.ExpiresAt = int64(exp)
	}
	userIDStr, _ := claims["user_id"].(string)
	parsedID, err := uuid.Parse(userIDStr)
	if err != nil {
		return out, fmt.Errorf("invalid user_id claim")
	}
	out.UserID = parsedID
	if sid, ok := claims["sid"].(string); ok {
		out.SessionID, _ = uuid.Parse(sid)
	}
	out.Role, _ = claims["role"].(string)
	tokenType, ok := claims["token_type"].(float64)
	if !ok {
		return out, fmt.Errorf("missing token_type claim")
	}
	out.TokenType = int8(tokenType)
	return out, nil
}
