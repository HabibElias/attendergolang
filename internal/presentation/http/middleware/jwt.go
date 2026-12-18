package middleware

import (
	"context"
	"strings"

	"github.com/HabibElias/attendergolang/internal/application/reqctx"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// SessionValidator confirms the access token's session is still live.
type SessionValidator interface {
	ValidateAccessSession(ctx context.Context, sessionID uuid.UUID) error
}

// JWTMiddleware authenticates Bearer tokens only (no cookie fallback, so the
// API is not exposed to CSRF) and rejects tokens of revoked or idle sessions.
func JWTMiddleware(userRepo repositories.UserRepository, tokens *security.JWTUtils, sessions SessionValidator) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := ExtractBearerToken(c)
		if raw == "" {
			return response.Unauthorized(c, "Missing access token.")
		}
		claims, err := tokens.DecodeToken(raw)
		if err != nil || claims.TokenType != valueobjects.TokenTypeAccess {
			return response.Unauthorized(c, "Invalid or expired token.")
		}
		if err := sessions.ValidateAccessSession(c.Context(), claims.SessionID); err != nil {
			return response.Unauthorized(c, "Session ended. Please sign in again.")
		}
		user, err := userRepo.GetByID(c.Context(), claims.UserID)
		if err != nil || user.Disabled {
			return response.Unauthorized(c, "Authenticated account is not available.")
		}
		c.Locals(reqctx.KeyUserID, user.ID)
		c.Locals(reqctx.KeyRole, user.Role)
		c.Locals(reqctx.KeySessionID, claims.SessionID)
		c.Locals(reqctx.KeyActorEmail, user.Email)
		c.Locals("mfa_enabled", user.MFAEnabled)
		return c.Next()
	}
}

func ExtractBearerToken(c *fiber.Ctx) string {
	parts := strings.SplitN(c.Get("Authorization"), " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
		return strings.TrimSpace(parts[1])
	}
	return ""
}
