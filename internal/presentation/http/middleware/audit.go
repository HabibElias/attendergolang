package middleware

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// RequestAuditor records one HTTP-level audit entry.
type RequestAuditor func(ctx context.Context, category, action, outcome, resource string, details map[string]interface{})

var sensitiveReads = []string{"/attendance/sessions/", "/admin/", "/classes/students"}

func isSensitiveRead(path string) bool {
	for _, p := range sensitiveReads {
		if strings.Contains(path, p) {
			return true
		}
	}
	return false
}

// AuditMiddleware logs data changes and access to sensitive resources.
func AuditMiddleware(record RequestAuditor) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		method, path := c.Method(), strings.TrimPrefix(c.Path(), "/api/v1")
		mutating := method != fiber.MethodGet && method != fiber.MethodHead && method != fiber.MethodOptions
		if !mutating && !isSensitiveRead(path) {
			return err
		}
		status := c.Response().StatusCode()
		outcome := "success"
		if status == fiber.StatusForbidden || status == fiber.StatusUnauthorized {
			outcome = "denied"
		} else if status >= 400 {
			outcome = "failure"
		}
		category, action := "data", "data.change"
		if strings.HasPrefix(path, "/admin/") {
			category, action = "admin", "admin.request"
		} else if !mutating {
			action = "data.read_sensitive"
		}
		record(c.Context(), category, action, outcome, method+" "+path, map[string]interface{}{"status": status})
		return err
	}
}
