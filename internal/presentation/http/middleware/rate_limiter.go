package middleware

import (
	"time"

	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func RateLimitMiddleware(maxReqs int, window time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        maxReqs,
		Expiration: window,
		LimitReached: func(c *fiber.Ctx) error {
			return response.ErrorWithCode(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "Too many requests; try again shortly.")
		},
	})
}
