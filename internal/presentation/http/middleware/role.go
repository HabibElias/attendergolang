package middleware

import (
	"strings"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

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

func RoleAuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, _ := c.Locals("role").(string)
		if role == "" {
			return response.Forbidden(c, "Complete onboarding to select an institutional role first.")
		}

		permissions := config.RolePermissions[role]
		requestPath := strings.TrimPrefix(c.Path(), "/api/v1")
		if requestPath == "" {
			requestPath = "/"
		}
		method := c.Method()

		for _, perm := range permissions {
			if pathMatch(perm.API, requestPath) && perm.Method == method {
				return c.Next()
			}
		}

		return response.Forbidden(c, "Access denied for current role.")
	}
}
