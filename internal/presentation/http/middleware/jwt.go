package middleware

import (
	"strings"

	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

func JWTMiddleware(userRepo repositories.UserRepository, tokens *security.JWTUtils) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := ExtractBearerToken(c)
		if raw == "" {
			raw = c.Cookies("access_token")
		}
		if raw == "" {
			return response.Unauthorized(c, "Missing access token.")
		}

		claims, err := tokens.DecodeToken(raw)
		if err != nil || claims.TokenType != valueobjects.TokenTypeAccess {
			return response.Unauthorized(c, "Invalid or expired token.")
		}

		user, err := userRepo.GetByID(c.Context(), claims.UserID)
		if err != nil {
			return response.Unauthorized(c, "Authenticated account no longer exists.")
		}

		c.Locals("user_id", user.ID)
		c.Locals("role", user.Role)
		return c.Next()
	}
}

func ExtractBearerToken(c *fiber.Ctx) string {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
		return strings.TrimSpace(parts[1])
	}
	return strings.TrimSpace(authHeader)
}
