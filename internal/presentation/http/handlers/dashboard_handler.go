package handlers

import (
	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

type DashboardHandler struct {
	dashboardService *services.DashboardService
}

func NewDashboardHandler(dashboardService *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

func (h *DashboardHandler) GetDashboard(c *fiber.Ctx) error {
	userID, role, ok := authContext(c)
	if !ok {
		return nil
	}
	res, err := h.dashboardService.GetDashboard(c.Context(), userID, role)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, res)
}

func (h *DashboardHandler) ListCalendar(c *fiber.Ctx) error {
	userID, role, ok := authContext(c)
	if !ok {
		return nil
	}
	events, err := h.dashboardService.ListCalendarEvents(c.Context(), userID, role)
	if err != nil {
		return response.HandleDomainError(c, err)
	}
	return response.OK(c, events)
}
