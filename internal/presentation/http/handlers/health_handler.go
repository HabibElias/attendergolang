package handlers

import (
	"time"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type HealthHandler struct {
	db *gorm.DB
}

func NewHealthHandler(db *gorm.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) HealthCheck(c *fiber.Ctx) error {
	service := "attender-api"
	if config.CFG != nil && config.CFG.App.Service != "" {
		service = config.CFG.App.Service
	}
	dbOK := true
	if h.db != nil {
		sqlDB, err := h.db.DB()
		if err != nil || sqlDB.Ping() != nil {
			dbOK = false
		}
	}
	if !dbOK {
		return response.ErrorWithCode(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Database unavailable")
	}
	return response.OK(c, fiber.Map{
		"status":    "healthy",
		"service":   service,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
