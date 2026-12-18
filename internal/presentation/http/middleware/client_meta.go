package middleware

import (
	"github.com/HabibElias/attendergolang/internal/application/reqctx"
	"github.com/gofiber/fiber/v2"
)

// ClientMetaMiddleware records client IP and user agent for auditing. Behind
// the trusted Next.js BFF, the forwarded values are used instead.
func ClientMetaMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ua := c.Get(fiber.HeaderUserAgent)
		if c.IsProxyTrusted() {
			if fwd := c.Get("X-Forwarded-User-Agent"); fwd != "" {
				ua = fwd
			}
		}
		c.Locals(reqctx.KeyClientIP, c.IP())
		c.Locals(reqctx.KeyUserAgent, ua)
		return c.Next()
	}
}
