package middleware

import (
	"time"

	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// RateLimitMiddleware limits requests per client IP within a window.
func RateLimitMiddleware(maxReqs int, window time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        maxReqs,
		Expiration: window,
		LimitReached: func(c *fiber.Ctx) error {
			return response.ErrorWithCode(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "Too many requests; try again shortly.")
		},
	})
}

// UserRateLimitMiddleware limits authenticated API usage per user.
func UserRateLimitMiddleware(maxReqs int, window time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        maxReqs,
		Expiration: window,
		KeyGenerator: func(c *fiber.Ctx) string {
			if id, ok := c.Locals("user_id").(interface{ String() string }); ok {
				return "u:" + id.String()
			}
			return "ip:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return response.ErrorWithCode(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "Too many requests; try again shortly.")
		},
	})
}
