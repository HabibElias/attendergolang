package middleware

import (
	"context"
	"strings"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

// DenialRecorder audits authorization failures.
type DenialRecorder func(ctx context.Context, resource, reason string)

func pathMatch(pattern, path string) bool {
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(path, "/"), "/")
	if len(patternParts) != len(pathParts) {
		return false
	}
	for i := range patternParts {
		if strings.HasPrefix(patternParts[i], ":") {
			continue
		}
		if patternParts[i] != pathParts[i] {
			return false
		}
	}
	return true
}

func allowed(role, method, path string) bool {
	for _, perm := range config.RolePermissions[role] {
		if perm.Method == method && pathMatch(perm.API, path) {
			return true
		}
	}
	return false
}

// RoleAuthMiddleware enforces the least-privilege permission table (deny by default).
func RoleAuthMiddleware(record DenialRecorder) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, _ := c.Locals("role").(string)
		if role == "" {
			return response.Forbidden(c, "Complete onboarding to select an institutional role first.")
		}
		requestPath := strings.TrimPrefix(c.Path(), "/api/v1")
		if requestPath == "" {
			requestPath = "/"
		}
		if allowed(role, c.Method(), requestPath) {
			return c.Next()
		}
		if record != nil {
			record(c.Context(), c.Method()+" "+requestPath, "role "+role+" lacks permission")
		}
		return response.Forbidden(c, "Access denied for current role.")
	}
}

// AdminMFAMiddleware blocks admin APIs until the admin has enrolled MFA.
func AdminMFAMiddleware(required bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, _ := c.Locals("role").(string)
		mfa, _ := c.Locals("mfa_enabled").(bool)
		if required && role == valueobjects.RoleAdmin && !mfa {
			return response.ErrorWithCode(c, fiber.StatusForbidden, "MFA_REQUIRED", "Enroll an authenticator app before using admin tools.")
		}
		return c.Next()
	}
}
