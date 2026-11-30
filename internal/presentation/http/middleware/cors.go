package middleware

import (
	"strings"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func CORSMiddleware() fiber.Handler {
	raw := "http://localhost:3000"
	if config.CFG != nil && config.CFG.App.FrontendURL != "" {
		raw = config.CFG.App.FrontendURL
	}

	parts := strings.Split(raw, ",")
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
	}

	return cors.New(cors.Config{
		AllowOrigins:     strings.Join(parts, ","),
		AllowHeaders:     "Authorization, Content-Type, X-Request-ID",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		AllowCredentials: true,
	})
}
